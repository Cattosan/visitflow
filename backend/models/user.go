package models

import (
	"time"
)

type User struct {
	ID              int       `json:"id"`
	Username        string    `json:"username"`
	FullName        string    `json:"full_name"`
	Email           string    `json:"email"`
	Password        string    `json:"-"`
	Role            string    `json:"role"`
	IsActive        bool      `json:"is_active"`
	RecoveryEmail   *string   `json:"recovery_email"`
	DOB             *string   `json:"dob"`
	Email2FAEnabled bool      `json:"email_2fa_enabled"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}