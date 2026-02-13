package auth

import (
	"blueprint/internal/database"
	"blueprint/internal/user"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// AuthRequired ensures the request has a valid access token
func AuthRequired(c *fiber.Ctx) error {
	tokenString := c.Cookies("access_token")
	if tokenString == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing access token"})
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Ensure HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid access token"})
	}

	// attach user ID to context
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		c.Locals("user_id", uint(claims["user_id"].(float64)))
	} else {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token claims"})
	}

	return c.Next()
}

// RoleRequired ensures the user has one of the allowed roles
func RoleRequired(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userIDVal := c.Locals("user_id")
		if userIDVal == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not authenticated"})
		}

		userID := userIDVal.(uint)

		var u user.User
		if err := database.DB.First(&u, userID).Error; err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not found"})
		}

		// Load the role from DB if needed (assumes RoleID -> Role mapping)
		var roleName string
		if err := database.DB.Raw("SELECT name FROM roles WHERE id = ?", u.RoleID).Scan(&roleName).Error; err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "cannot load user role"})
		}

		// Check if role is allowed
		for _, r := range allowedRoles {
			if r == roleName {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "insufficient permissions"})
	}
}
