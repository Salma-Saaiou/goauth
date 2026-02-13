package auth

import (
	"blueprint/internal/config"
	"blueprint/internal/database"
	"blueprint/internal/user"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// CheckDuplicatedUser checks if a user with the given email already exists
func CheckDuplicatedUser(email string) error {
	var existing user.User
	result := database.DB.First(&existing, "email = ?", email)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil // no duplicate found
		}
		return result.Error // some other DB error
	}

	return errors.New("email already exists") // duplicate found
}

// JWT secret
var cfg = config.LoadConfig()
var jwtSecret = []byte(cfg.JwtSecret)

// GenerateAccessToken creates a JWT for the given user
func GenerateAccessToken(userID uint, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(duration).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// CreateRefreshToken creates a new refresh token
func GenerateRefreshToken(userID uint, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(duration).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)

}

// HashRefreshToken safely hashes a refresh token bcrypt limitation
func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// StoreTokensForUser stores the access and refresh tokens for the given user
func StoreTokensForUser(userID uint) (accessToken string, refreshToken string, err error) {
	accessToken, err = GenerateAccessToken(userID, 15*time.Minute)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = GenerateRefreshToken(userID, 7*24*time.Hour)
	if err != nil {
		return "", "", err
	}
	hashedRefresh := HashRefreshToken(refreshToken)

	// Store in database
	dbToken := RefreshToken{
		UserID:    userID,
		TokenHash: hashedRefresh,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	if err := database.DB.Create(&dbToken).Error; err != nil {
		fmt.Println("Failed to store refresh token:", err)
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ExtractUserID reads a JWT refresh token and returns the user_id inside it.
func ExtractUserID(tokenString string) (uint, error) {
	// Parse and validate the token using the same signing key
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}

	// Extract the claims (payload) from the token
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid claims")
	}

	// user_id is stored as a float in JWT, convert it to uint
	idFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("no user_id")
	}

	return uint(idFloat), nil
}
