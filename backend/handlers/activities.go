package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"visitflow-project/database"
	"visitflow-project/models"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
)

func isValidSegment(s string) bool {
	return s == "B2G" || s == "B2B"
}

func isValidStatus(s string) bool {
	return s == "NOT_VISITED" || s == "VISITED"
}

func isValidISODate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func newActivityID() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "act-" + time.Now().UTC().Format("20060102150405")
	}
	return "act-" + hex.EncodeToString(b[:])
}

// GetActivities lists visit plans with backend-enforced multi-filters and consistent summary counts.
func GetActivities(c *gin.Context) {
	segment := strings.TrimSpace(c.Query("segment"))
	status := strings.TrimSpace(c.Query("status"))
	from := strings.TrimSpace(c.Query("from"))
	to := strings.TrimSpace(c.Query("to"))
	search := strings.TrimSpace(c.Query("search"))
	sales := strings.TrimSpace(c.Query("sales"))

	if segment != "" && !isValidSegment(segment) {
		utils.LogBackendError.Printf("GetActivities rejected invalid segment=%q", segment)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid segment filter. Use B2G or B2B."})
		return
	}

	if status != "" && !isValidStatus(status) {
		utils.LogBackendError.Printf("GetActivities rejected invalid status=%q", status)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status filter. Use VISITED or NOT_VISITED."})
		return
	}

	if from != "" && !isValidISODate(from) {
		utils.LogBackendError.Printf("GetActivities rejected invalid from date=%q", from)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start date format. Use YYYY-MM-DD."})
		return
	}

	if to != "" && !isValidISODate(to) {
		utils.LogBackendError.Printf("GetActivities rejected invalid to date=%q", to)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end date format. Use YYYY-MM-DD."})
		return
	}

	if from != "" && to != "" && from > to {
		utils.LogBackendError.Printf("GetActivities rejected inverted date range from=%q to=%q", from, to)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Start date cannot be after end date."})
		return
	}

	role := strings.ToUpper(c.GetString("role"))
	userID := c.GetInt("user_id")

	var conditions []string
	var args []any

	// prevent URL tampering: SALES users are always scoped to their own assigned visits.
	if role != "ADMIN" {
		conditions = append(conditions, "sales_user_id = ?")
		args = append(args, userID)
	} else if sales != "" {
		conditions = append(conditions, "LOWER(sales_name) = LOWER(?)")
		args = append(args, sales)
	}

	if segment != "" {
		conditions = append(conditions, "segment = ?")
		args = append(args, segment)
	}

	if status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, status)
	}

	if from != "" {
		conditions = append(conditions, "visit_date >= ?")
		args = append(args, from)
	}

	if to != "" {
		conditions = append(conditions, "visit_date <= ?")
		args = append(args, to)
	}

	if search != "" {
		conditions = append(conditions, "LOWER(entity_name) LIKE '%' || LOWER(?) || '%'")
		args = append(args, search)
	}

	query := `
		SELECT id, entity_id, entity_name, entity_type, segment, region, visit_date, status, sales_name, created_at, updated_at
		FROM activities
	`

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY visit_date DESC, id DESC"

	rows, err := database.SQLDB.Query(query, args...)

	if err != nil {
		utils.LogBackendError.Printf("GetActivities query failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch visit plans."})
		return
	}
	defer rows.Close()

	activities := []models.Activity{}
	summary := models.ActivitySummary{}
	for rows.Next() {
		var a models.Activity
		if err := rows.Scan(
			&a.ID, &a.EntityID, &a.EntityName, &a.EntityType,
			&a.Segment, &a.Region, &a.VisitDate, &a.Status,
			&a.SalesName, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			utils.LogBackendError.Printf("GetActivities scan failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read visit plan data."})
			return
		}
		activities = append(activities, a)
		summary.Total++
		if a.Status == "VISITED" {
			summary.Visited++
		} else {
			summary.NotVisited++
		}
	}

	if err := rows.Err(); err != nil {
		utils.LogBackendError.Printf("GetActivities rows iteration failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to iterate visit plan records."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    activities,
		"summary": summary,
	})
}

// CreateActivities validates and creates a new visit plan linked to an existing master or history entity.
func CreateActivities(c *gin.Context) {
	var req models.CreateActivityRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogBackendError.Printf("CreateActivities invalid JSON payload: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload."})
		return
	}

	req.EntityID = strings.TrimSpace(req.EntityID)
	req.Segment = strings.TrimSpace(req.Segment)
	req.VisitDate = strings.TrimSpace(req.VisitDate)
	req.SalesName = strings.TrimSpace(req.SalesName)

	if req.EntityID == "" {
		utils.LogBackendError.Printf("CreateActivities rejected missing entityId")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Entity selection is required."})
		return
	}

	if !isValidSegment(req.Segment) {
		utils.LogBackendError.Printf("CreateActivities rejected invalid segment=%q", req.Segment)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Segment is required (B2G or B2B)."})
		return
	}

	if !isValidISODate(req.VisitDate) {
		utils.LogBackendError.Printf("CreateActivities rejected invalid visitDate=%q", req.VisitDate)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Visit date is required in YYYY-MM-DD format."})
		return
	}

	// Resolve entity from master data first, then visit history fallback
	var entity models.Entity
	err := database.SQLDB.QueryRow(
		"SELECT id, name, type, segment, region FROM entities WHERE id = ?",
		req.EntityID,
	).Scan(&entity.ID, &entity.Name, &entity.Type, &entity.Segment, &entity.Region)
	if err == sql.ErrNoRows {
		err = database.SQLDB.QueryRow(
			"SELECT entity_id, entity_name, entity_type, segment, region FROM activities WHERE entity_id = ? LIMIT 1",
			req.EntityID,
		).Scan(&entity.ID, &entity.Name, &entity.Type, &entity.Segment, &entity.Region)
	}
	if err == sql.ErrNoRows {
		utils.LogBackendError.Printf("CreateActivities entity not found entityId=%q", req.EntityID)
		c.JSON(http.StatusNotFound, gin.H{"error": "Selected entity was not found."})
		return
	} else if err != nil {
		utils.LogBackendError.Printf("CreateActivities entity lookup failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify entity."})
		return
	}

	if entity.Segment != req.Segment {
		utils.LogBackendError.Printf("CreateActivities segment mismatch entityId=%q got=%q want=%q", req.EntityID, req.Segment, entity.Segment)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Segment does not match the selected entity."})
		return
	}

	role := strings.ToUpper(c.GetString("role"))
	userID := c.GetInt("user_id")

	var salesUserID sql.NullInt64
	salesName := req.SalesName

	if role != "ADMIN" {
		// SALES users can only create visits assigned to themselves (prevents spoofing).
		var fullName string
		if err := database.SQLDB.QueryRow("SELECT full_name FROM users WHERE id = ?", userID).Scan(&fullName); err != nil {
			utils.LogBackendError.Printf("CreateActivities sales user lookup failed user_id=%d: %v", userID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve sales user profile."})
			return
		}
		salesName = fullName
		salesUserID = sql.NullInt64{Int64: int64(userID), Valid: true}
	} else {
		if salesName == "" {
			utils.LogBackendError.Printf("CreateActivities rejected missing salesName for admin")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Sales name is required."})
			return
		}
		var matchedID int64
		if err := database.SQLDB.QueryRow(
			"SELECT id FROM users WHERE LOWER(full_name) = LOWER(?) AND is_active = 1 LIMIT 1",
			salesName,
		).Scan(&matchedID); err == nil {
			salesUserID = sql.NullInt64{Int64: matchedID, Valid: true}
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	act := models.Activity{
		ID:         newActivityID(),
		EntityID:   entity.ID,
		EntityName: entity.Name,
		EntityType: entity.Type,
		Segment:    entity.Segment,
		Region:     entity.Region,
		VisitDate:  req.VisitDate,
		Status:     "NOT_VISITED",
		SalesName:  salesName,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	_, err = database.SQLDB.Exec(`
		INSERT INTO activities (id, entity_id, entity_name, entity_type, segment, region, visit_date, status, sales_name, sales_user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, act.ID, act.EntityID, act.EntityName, act.EntityType, act.Segment, act.Region,
		act.VisitDate, act.Status, act.SalesName, salesUserID, act.CreatedAt, act.UpdatedAt)
	if err != nil {
		utils.LogBackendError.Printf("CreateActivities insert failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save visit plan."})
		return
	}

	utils.LogBackendInfo.Printf("Created visit plan id=%s entity=%s sales=%q by user_id=%d", act.ID, act.EntityID, act.SalesName, userID)
	c.JSON(http.StatusCreated, gin.H{"data": act})
}

// UpdateActivities updates a visit's status (and optional salesName for ADMIN) with IDOR protection.
func UpdateActivities(c *gin.Context) {
	aid := strings.TrimSpace(c.Param("aid"))
	if aid == "" {
		utils.LogBackendError.Printf("UpdateActivities rejected empty aid")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid visit plan ID."})
		return
	}

	var req models.UpdateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogBackendError.Printf("UpdateActivities invalid JSON payload aid=%q: %v", aid, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload."})
		return
	}
	req.Status = strings.TrimSpace(req.Status)
	req.SalesName = strings.TrimSpace(req.SalesName)

	if !isValidStatus(req.Status) {
		utils.LogBackendError.Printf("UpdateActivities rejected invalid status=%q aid=%q", req.Status, aid)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status must be VISITED or NOT_VISITED."})
		return
	}

	role := strings.ToUpper(c.GetString("role"))
	userID := c.GetInt("user_id")
	now := time.Now().UTC().Format(time.RFC3339)

	var res sql.Result
	var err error
	if role != "ADMIN" {
		// Return 404 (not 403) if the visit belongs to another sales rep to prevent ID enumeration.
		res, err = database.SQLDB.Exec(
			"UPDATE activities SET status = ?, updated_at = ? WHERE id = ? AND sales_user_id = ?",
			req.Status, now, aid, userID,
		)
	} else if req.SalesName != "" {
		var salesUserID sql.NullInt64
		var matchedID int64
		if errLookup := database.SQLDB.QueryRow(
			"SELECT id FROM users WHERE LOWER(full_name) = LOWER(?) AND is_active = 1 LIMIT 1",
			req.SalesName,
		).Scan(&matchedID); errLookup == nil {
			salesUserID = sql.NullInt64{Int64: matchedID, Valid: true}
		}
		res, err = database.SQLDB.Exec(
			"UPDATE activities SET status = ?, sales_name = ?, sales_user_id = ?, updated_at = ? WHERE id = ?",
			req.Status, req.SalesName, salesUserID, now, aid,
		)
	} else {
		res, err = database.SQLDB.Exec(
			"UPDATE activities SET status = ?, updated_at = ? WHERE id = ?",
			req.Status, now, aid,
		)
	}

	if err != nil {
		utils.LogBackendError.Printf("UpdateActivities update failed for aid=%q: %v", aid, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update visit status."})
		return
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		utils.LogBackendError.Printf("UpdateActivities not found or unauthorized aid=%q user_id=%d role=%s", aid, userID, role)
		c.JSON(http.StatusNotFound, gin.H{"error": "Visit plan not found."})
		return
	}

	var updated models.Activity
	err = database.SQLDB.QueryRow(`
		SELECT id, entity_id, entity_name, entity_type, segment, region, visit_date, status, sales_name, created_at, updated_at
		FROM activities WHERE id = ?
	`, aid).Scan(
		&updated.ID, &updated.EntityID, &updated.EntityName, &updated.EntityType,
		&updated.Segment, &updated.Region, &updated.VisitDate, &updated.Status,
		&updated.SalesName, &updated.CreatedAt, &updated.UpdatedAt,
	)

	if err != nil {
		utils.LogBackendError.Printf("UpdateActivities fetch updated failed aid=%q: %v", aid, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Status saved, but failed to fetch updated record."})
		return
	}

	utils.LogBackendInfo.Printf("Updated visit plan id=%s status=%s by user_id=%d", aid, updated.Status, userID)
	c.JSON(http.StatusOK, gin.H{"data": updated})
}
