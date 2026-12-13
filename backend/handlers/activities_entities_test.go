package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"visitflow-project/database"
	"visitflow-project/middleware"
	"visitflow-project/models"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "modernc.org/sqlite"
)

func setupAppTest(t *testing.T) (*gin.Engine, string, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		full_name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL,
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE user_sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token_hash TEXT NOT NULL,
		expires_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE entities (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		segment TEXT NOT NULL,
		region TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE activities (
		id TEXT PRIMARY KEY,
		entity_id TEXT NOT NULL,
		entity_name TEXT NOT NULL,
		entity_type TEXT NOT NULL,
		segment TEXT NOT NULL,
		region TEXT NOT NULL,
		visit_date TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'NOT_VISITED',
		sales_name TEXT NOT NULL,
		sales_user_id INTEGER,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("schema: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO users (id, username, full_name, email, password_hash, role, is_active) VALUES
			(1, 'admin', 'Admin VisitFlow', 'admin@local', 'x', 'ADMIN', 1),
			(2, 'budi.sales', 'Budi Santoso', 'budi@local', 'x', 'SALES', 1),
			(3, 'siti.sales', 'Siti Rahma', 'siti@local', 'x', 'SALES', 1);
		INSERT INTO entities (id, name, type, segment, region) VALUES
			('ent-001', 'Kantor Layanan Melati', 'Instansi', 'B2G', 'Bandung'),
			('ent-003', 'Kantor Layanan Melati', 'Klinik', 'B2G', 'Surabaya'),
			('ent-002', 'Toko Sinar Jaya', 'Perusahaan', 'B2B', 'Jakarta');
		INSERT INTO activities (id, entity_id, entity_name, entity_type, segment, region, visit_date, status, sales_name, sales_user_id) VALUES
			('act-001', 'ent-001', 'Kantor Layanan Melati', 'Instansi', 'B2G', 'Bandung', '2026-03-15', 'VISITED', 'Budi Santoso', 2),
			('act-002', 'ent-002', 'Toko Sinar Jaya', 'Perusahaan', 'B2B', 'Jakarta', '2026-03-18', 'NOT_VISITED', 'Siti Rahma', 3),
			('act-011', 'ent-hist-001', 'Dinas Perhubungan Cempaka', 'Instansi', 'B2G', 'Bandung', '2026-03-10', 'VISITED', 'Budi Santoso', 2),
			('act-012', 'ent-hist-001', 'Dinas Perhubungan Cempaka', 'Instansi', 'B2G', 'Bandung', '2026-03-31', 'NOT_VISITED', 'Siti Rahma', 3);
	`)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	prevDB := database.SQLDB
	prevErrLog := utils.LogBackendError
	prevInfoLog := utils.LogBackendInfo
	database.SQLDB = db
	utils.LogBackendError = log.New(io.Discard, "", 0)
	utils.LogBackendInfo = log.New(io.Discard, "", 0)
	t.Cleanup(func() {
		database.SQLDB = prevDB
		utils.LogBackendError = prevErrLog
		utils.LogBackendInfo = prevInfoLog
	})

	secret := "test-secret-key"
	t.Setenv("JWT_SECRET", secret)

	issueToken := func(uid int, username, role string) string {
		exp := time.Now().UTC().Add(time.Hour)
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, &middleware.Claims{
			UserID:   uid,
			Username: username,
			Role:     role,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(exp),
				Subject:   username,
			},
		})
		signed, err := tok.SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}
		if _, err := db.Exec("INSERT INTO user_sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)", uid, middleware.HashToken(signed), exp); err != nil {
			t.Fatalf("insert session: %v", err)
		}
		return signed
	}

	adminTok := issueToken(1, "admin", "ADMIN")
	budiTok := issueToken(2, "budi.sales", "SALES")

	r := gin.New()
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/sales", GetSales)
		api.GET("/entities", GetEntities)
		api.GET("/activities", GetActivities)
		api.POST("/activities/add", CreateActivities)
		api.PATCH("/activities/:aid", UpdateActivities)
	}
	return r, adminTok, budiTok
}

func TestProtectedEndpointsRejectUnauthenticated(t *testing.T) {
	r, _, _ := setupAppTest(t)
	for _, path := range []string{"/api/v1/activities", "/api/v1/entities", "/api/v1/sales"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s without token = %d, want 401", path, w.Code)
		}
	}
}

func TestActivitiesCombinedFiltersInclusiveDateAndSummary(t *testing.T) {
	r, adminTok, _ := setupAppTest(t)

	// Inclusive boundary: from=2026-03-10 to=2026-03-31, segment=B2G, search=cempaka
	req := httptest.NewRequest(http.MethodGet, "/api/v1/activities?segment=B2G&from=2026-03-10&to=2026-03-31&search=cempaka", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", w.Code, w.Body.String())
	}

	var resp struct {
		Data    []models.Activity      `json:"data"`
		Summary models.ActivitySummary `json:"summary"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Data) != 2 {
		t.Fatalf("len(data) = %d, want 2 (inclusive start and end dates)", len(resp.Data))
	}
	if resp.Summary.Total != 2 || resp.Summary.Visited != 1 || resp.Summary.NotVisited != 1 {
		t.Fatalf("summary = %+v, want {Total:2 Visited:1 NotVisited:1}", resp.Summary)
	}
}

func TestActivitiesRejectInvalidFilterParams(t *testing.T) {
	r, adminTok, _ := setupAppTest(t)
	cases := []string{
		"/api/v1/activities?segment=INVALID",
		"/api/v1/activities?status=DONE",
		"/api/v1/activities?from=2026-03-20&to=2026-03-10",
	}
	for _, url := range cases {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		req.Header.Set("Authorization", "Bearer "+adminTok)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400", url, w.Code)
		}
	}
}

func TestSalesIDORProtectionAndStatusUpdate(t *testing.T) {
	r, adminTok, budiTok := setupAppTest(t)

	// Sales user cannot tamper with ?sales=Siti Rahma to read Siti's visits
	req := httptest.NewRequest(http.MethodGet, "/api/v1/activities?sales=Siti+Rahma", nil)
	req.Header.Set("Authorization", "Bearer "+budiTok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var listResp struct {
		Data []models.Activity `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listResp)
	for _, a := range listResp.Data {
		if a.SalesName != "Budi Santoso" {
			t.Fatalf("SALES saw another rep's activity: %+v", a)
		}
	}

	// Sales user trying to PATCH Siti's act-002 must receive 404 (anti-enumeration)
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/activities/act-002", bytes.NewBufferString(`{"status":"VISITED"}`))
	req.Header.Set("Authorization", "Bearer "+budiTok)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("IDOR PATCH status = %d, want 404; body = %s", w.Code, w.Body.String())
	}

	// Admin can PATCH act-002 to VISITED
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/activities/act-002", bytes.NewBufferString(`{"status":"VISITED"}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("admin PATCH status = %d, want 200; body = %s", w.Code, w.Body.String())
	}
}

func TestCreateActivityAndHistoryFallbackEntity(t *testing.T) {
	r, _, budiTok := setupAppTest(t)

	// Missing fields -> 400
	req := httptest.NewRequest(http.MethodPost, "/api/v1/activities/add", bytes.NewBufferString(`{"segment":"B2G"}`))
	req.Header.Set("Authorization", "Bearer "+budiTok)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid create = %d, want 400", w.Code)
	}

	// Creating using history-only entity ent-hist-001 works & forces Budi's salesName even if body tries to spoof Siti
	req = httptest.NewRequest(http.MethodPost, "/api/v1/activities/add", bytes.NewBufferString(`{"entityId":"ent-hist-001","segment":"B2G","visitDate":"2026-12-20","salesName":"Siti Rahma"}`))
	req.Header.Set("Authorization", "Bearer "+budiTok)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body = %s", w.Code, w.Body.String())
	}
	var created struct {
		Data models.Activity `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	if created.Data.SalesName != "Budi Santoso" || created.Data.Status != "NOT_VISITED" {
		t.Fatalf("unexpected created activity: %+v", created.Data)
	}
}

func TestEntitiesMasterDisambiguationAndHistoryFallbackDedup(t *testing.T) {
	r, adminTok, _ := setupAppTest(t)

	// Master returns both Melati entries distinguished by Type (Instansi & Klinik)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/entities?segment=B2G&search=melati", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("master entities status = %d, want 200", w.Code)
	}
	var mResp struct {
		Data []models.Entity `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &mResp)
	if len(mResp.Data) != 2 || mResp.Data[0].Source != "master" {
		t.Fatalf("master melati = %+v, want 2 master entries", mResp.Data)
	}

	// History fallback: "cempaka" is not in master entities, appears twice in activities -> must return 1 deduplicated history item
	req = httptest.NewRequest(http.MethodGet, "/api/v1/entities?segment=B2G&search=cempaka", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("history entities status = %d, want 200", w.Code)
	}
	var hResp struct {
		Data []models.Entity `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &hResp)
	if len(hResp.Data) != 1 || hResp.Data[0].Source != "history" || hResp.Data[0].ID != "ent-hist-001" {
		t.Fatalf("history cempaka = %+v, want 1 deduplicated history item", hResp.Data)
	}
}
