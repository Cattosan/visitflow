package utils

import (
	"errors"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

// Claims must perfectly match the one you used when generating the token
type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// ValidateToken parses and verifies a JWT string using your secret key
func ValidateToken(tokenString string) (*Claims, error) {
	// Grab the secret key from your .env file
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable is not set")
	}

	claims := &Claims{}

	// Parse the token and verify the signature
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	// Double check that it hasn't expired and the signature is valid
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
