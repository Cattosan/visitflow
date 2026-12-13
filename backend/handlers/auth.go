package handlers

import (
	"database/sql"
	"net/http"
	"os"
	"time"

	"visitflow-project/database"
	"visitflow-project/middleware"
	"visitflow-project/models"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// user login function
func Login(c *gin.Context) {
	var loginReq models.LoginRequest
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		utils.LogBackendError.Printf("Invalid login request format: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		utils.LogBackendError.Printf("JWT_SECRET is not set")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server authentication misconfigured"})
		return
	}

	var user models.User
	query := `
        SELECT id, username, full_name, email, password_hash, role, is_active
        FROM users
        WHERE username = ? AND is_active = 1
    `

	err := database.SQLDB.QueryRow(query, loginReq.Username).Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.IsActive,
	)

	if err == sql.ErrNoRows {
		utils.LogBackendError.Printf("Login failed for username=%q: %v", loginReq.Username, err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	} else if err != nil {
		utils.LogBackendError.Printf("Error querying database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// check password (bcrypt hash comparison)
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginReq.Password)); err != nil {
		utils.LogBackendError.Printf("Login failed for username=%q: invalid password", loginReq.Username)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// generate JWT token
	now := time.Now().UTC()
	expiresAt := now.Add(24 * time.Hour)
	claims := &middleware.Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.Username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		utils.LogBackendError.Printf("Error generating token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}

	if err := storeUserSession(user.ID, tokenString, expiresAt); err != nil {
		utils.LogBackendError.Printf("Error storing user session: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create session"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: tokenString,
		User:  user,
	})
}

// user logout function
func Logout(c *gin.Context) {
	userID := c.GetInt("user_id")
	if userID == 0 {
		utils.LogBackendError.Printf("Logout attempted without authenticated user_id")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token data"})
		return
	}

	if _, err := database.SQLDB.Exec("DELETE FROM user_sessions WHERE user_id = ?", userID); err != nil {
		utils.LogBackendError.Printf("Logout failed to delete sessions for user_id=%d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not log out"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

// store user's session (SHA-256 hashed) on database with 24h expiry
func storeUserSession(userID int, token string, expiresAt time.Time) error {
	_, err := database.SQLDB.Exec(
		"INSERT INTO user_sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)",
		userID,
		middleware.HashToken(token),
		expiresAt,
	)
	return err
}

// get user's profile from database
func GetProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	username := c.GetString("username")
	role := c.GetString("role")

	// validate that we have the required info from JWT
	if userID == 0 || username == "" {
		utils.LogBackendError.Printf("Invalid token data on GetProfile")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token data"})
		return
	}

	var user models.User
	query := `
        SELECT id, username, full_name, email, role, is_active, recovery_email, dob, email_2fa_enabled, created_at
        FROM users
        WHERE id = ? AND username = ?
    `

	err := database.SQLDB.QueryRow(query, userID, username).Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Email,
		&user.Role,
		&user.IsActive,
		&user.RecoveryEmail,
		&user.DOB,
		&user.Email2FAEnabled,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		utils.LogBackendError.Printf("User not found on database for user_id=%d", userID)
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	} else if err != nil {
		utils.LogBackendError.Printf("GetProfile query failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch user profile"})
		return
	}

	// check if user is still active
	if !user.IsActive {
		utils.LogBackendError.Printf("GetProfile blocked disabled user_id=%d", userID)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account is disabled / banned"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
		"token_info": gin.H{
			"user_id":  userID,
			"username": username,
			"role":     role,
		},
		"message": "Profile retrieved successfully",
	})
}