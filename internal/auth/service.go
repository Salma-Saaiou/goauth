package auth

import (
	"blueprint/internal/database"
	"blueprint/internal/roles"
	"blueprint/internal/user"
	"blueprint/internal/validators"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Register creates a new user with a default "user" role
func Register(name, email, password string) (*user.User, string, string, error) {
	// validations
	if !validators.IsValidName(name) {
		return nil, "", "", errors.New("invalid name")
	}
	if !validators.IsValidEmail(email) {
		return nil, "", "", errors.New("invalid email")
	}
	if !validators.IsValidPassword(password) {
		return nil, "", "", errors.New("invalid password")
	}

	// Check if email already exists
	if err := CheckDuplicatedUser(email); err != nil {
		return nil, "", "", err
	}
	// Fetch default role
	userRole := roles.GetRoleByName(roles.UserRole)

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", "", err
	}

	// Create user
	newUser := user.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		RoleID:   userRole.ID,
	}
	if err := database.DB.Create(&newUser).Error; err != nil {
		return nil, "", "", err
	}

	// Generate & store tokens
	accessToken, refreshToken, err := StoreTokensForUser(newUser.ID)
	if err != nil {
		return nil, "", "", err
	}

	return &newUser, accessToken, refreshToken, nil
}

// Login checks credentials and returns user with tokens
func Login(email, password string) (*user.User, string, string, error) {
	// Validations
	if !validators.IsValidEmail(email) {
		return nil, "", "", errors.New("invalid email")
	}
	if !validators.IsValidPassword(password) {
		return nil, "", "", errors.New("invalid password")
	}

	// Find user
	var existingUser user.User
	if err := database.DB.First(&existingUser, "email = ?", email).Error; err != nil {
		return nil, "", "", errors.New("user not found")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(password)); err != nil {
		return nil, "", "", errors.New("wrong password")
	}

	// Generate & store tokens
	accessToken, refreshToken, err := StoreTokensForUser(existingUser.ID)
	if err != nil {
		return nil, "", "", err
	}

	return &existingUser, accessToken, refreshToken, nil
}

// RefreshTokens validates the refresh token and returns new tokens
func RefreshTokens(providedToken string) (string, string, error) {
	// Decode JWT
	parsed, err := jwt.Parse(providedToken, func(t *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return "", "", errors.New("invalid refresh token")
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("invalid refresh token claims")
	}

	// Check type
	if claims["type"] != "refresh" {
		return "", "", errors.New("not a refresh token")
	}

	userID := uint(claims["user_id"].(float64))

	// Check expiration
	if float64(time.Now().Unix()) > claims["exp"].(float64) {
		return "", "", errors.New("refresh token expired")
	}

	// Hash provided token
	hashed := HashRefreshToken(providedToken)

	// Find token in DB
	var dbToken RefreshToken
	if err := database.DB.Where("token_hash = ? AND revoked = false", hashed).First(&dbToken).Error; err != nil {
		return "", "", errors.New("refresh token not found or revoked")
	}

	// Rotate refresh token
	newAccess, newRefresh, err := StoreTokensForUser(userID)
	if err != nil {
		return "", "", err
	}

	// Revoke the old token
	dbToken.Revoked = true
	database.DB.Save(&dbToken)

	return newAccess, newRefresh, nil

}

// Logout revokes the refresh token
func Logout(userID uint, refreshToken string) error {
	hashed := HashRefreshToken(refreshToken)

	return database.DB.Where("user_id = ? AND token_hash = ?", userID, hashed).
		Delete(&RefreshToken{}).Error
}
