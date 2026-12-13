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

	"visitflow-project/database"
	"visitflow-project/middleware"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func setupAuthTest(t *testing.T) *gin.Engine {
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
		recovery_email TEXT,
		dob TEXT,
		email_2fa_enabled INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE user_sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token_hash TEXT NOT NULL,
		expires_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("sales123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO users (id, username, full_name, email, password_hash, role, is_active, created_at, updated_at)
		VALUES
			(2, 'budi.sales', 'Budi Santoso', 'budi@visitflow.local', ?, 'SALES', 1, '2026-03-01T08:00:00Z', '2026-03-01T08:00:00Z'),
			(3, 'disabled.sales', 'Disabled User', 'disabled@visitflow.local', ?, 'SALES', 0, '2026-03-01T08:00:00Z', '2026-03-01T08:00:00Z')
	`, string(hash), string(hash))
	if err != nil {
		t.Fatalf("seed users: %v", err)
	}

	prevDB := database.SQLDB
	prevErrLog := utils.LogBackendError
	database.SQLDB = db
	utils.LogBackendError = log.New(io.Discard, "", 0)
	t.Cleanup(func() {
		database.SQLDB = prevDB
		utils.LogBackendError = prevErrLog
	})

	t.Setenv("JWT_SECRET", "test-secret-key")

	r := gin.New()
	r.POST("/api/auth/login", Login)
	r.POST("/api/auth/logout", middleware.AuthMiddleware(), Logout)
	r.GET("/api/v1/me", middleware.AuthMiddleware(), GetProfile)
	return r
}

func TestAuthLifecycle(t *testing.T) {
	r := setupAuthTest(t)

	// 1. Login
	body := bytes.NewBufferString(`{"username":"budi.sales","password":"sales123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200; body = %s", w.Code, w.Body.String())
	}

	var loginResp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal login: %v", err)
	}
	token, _ := loginResp["token"].(string)
	if token == "" {
		t.Fatalf("expected non-empty token")
	}
	userObj, _ := loginResp["user"].(map[string]any)
	if userObj["full_name"] != "Budi Santoso" {
		t.Fatalf("user.full_name = %v, want Budi Santoso", userObj["full_name"])
	}
	if _, hasPassword := userObj["password"]; hasPassword {
		t.Fatalf("password field must not be serialized in login response")
	}

	var sessionCount int
	if err := database.SQLDB.QueryRow("SELECT COUNT(*) FROM user_sessions WHERE user_id = 2").Scan(&sessionCount); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if sessionCount != 1 {
		t.Fatalf("session count = %d, want 1", sessionCount)
	}

	// 2. GetProfile with token
	req = httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("/api/v1/me status = %d, want 200; body = %s", w.Code, w.Body.String())
	}
	var meResp struct {
		User struct {
			FullName string `json:"full_name"`
		} `json:"user"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("unmarshal /me: %v", err)
	}
	if meResp.User.FullName != "Budi Santoso" {
		t.Fatalf("/me full_name = %q, want Budi Santoso", meResp.User.FullName)
	}

	// 3. Logout revokes session
	req = httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("logout status = %d, want 200; body = %s", w.Code, w.Body.String())
	}

	// 4. Reusing revoked token fails
	req = httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token status = %d, want 401; body = %s", w.Code, w.Body.String())
	}
}

func TestLoginRejectsInvalidCases(t *testing.T) {
	tests := []struct {
		name       string
		jwtSecret  string
		payload    string
		wantStatus int
	}{
		{
			name:       "wrong password",
			jwtSecret:  "test-secret-key",
			payload:    `{"username":"budi.sales","password":"wrong"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "disabled account",
			jwtSecret:  "test-secret-key",
			payload:    `{"username":"disabled.sales","password":"sales123"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing JWT_SECRET",
			jwtSecret:  "",
			payload:    `{"username":"budi.sales","password":"sales123"}`,
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := setupAuthTest(t)
			t.Setenv("JWT_SECRET", tc.jwtSecret)

			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", w.Code, tc.wantStatus, w.Body.String())
			}
		})
	}
}