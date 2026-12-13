package handlers

import (
	"net/http"
	"strings"

	"visitflow-project/database"
	"visitflow-project/models"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
)

func GetEntities(c *gin.Context) {
	segment := strings.TrimSpace(c.Query("segment"))
	search := strings.TrimSpace(c.Query("search"))

	if segment != "" && segment != "B2G" && segment != "B2B" {
		utils.LogBackendError.Printf("GetEntities rejected invalid segment=%q", segment)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid segment. Use B2G or B2B."})
		return
	}

	// Query master entities table first
	queryMaster := `
		SELECT id, name, type, segment, region
		FROM entities
		WHERE (? = '' OR segment = ?)
		  AND (? = '' OR LOWER(name) LIKE '%' || LOWER(?) || '%')
		ORDER BY name ASC, type ASC
	`

	entities, err := queryEntities(queryMaster, "master", segment, search)
	if err != nil {
		utils.LogBackendError.Printf("GetEntities master query failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entities"})
		return
	}

	// Fallback to visit history only when master data returns 0 matches
	if len(entities) == 0 {
		queryHistory := `
			SELECT DISTINCT entity_id, entity_name, entity_type, segment, region
			FROM activities
			WHERE (? = '' OR segment = ?)
			  AND (? = '' OR LOWER(entity_name) LIKE '%' || LOWER(?) || '%')
			ORDER BY entity_name ASC, entity_type ASC
		`

		entities, err = queryEntities(queryHistory, "history", segment, search)
		if err != nil {
			utils.LogBackendError.Printf("GetEntities history query failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entities"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": entities,
	})
}

func queryEntities(query, source, segment, search string) ([]models.Entity, error) {
	rows, err := database.SQLDB.Query(query, segment, segment, search, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entities := []models.Entity{}
	seen := make(map[string]struct{})
	for rows.Next() {
		var e models.Entity
		if err := rows.Scan(&e.ID, &e.Name, &e.Type, &e.Segment, &e.Region); err != nil {
			return nil, err
		}
		// Prevent duplicate options while preserving distinct types for similar names
		dedupKey := strings.ToLower(strings.TrimSpace(e.Name)) + "|" +
			strings.ToLower(strings.TrimSpace(e.Type)) + "|" + e.Segment
		if _, exists := seen[dedupKey]; exists {
			continue
		}
		seen[dedupKey] = struct{}{}
		e.Source = source
		entities = append(entities, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entities, nil
}
