package middleware

import (
	"lms-go/internal/auth"

	"github.com/gofiber/fiber/v2"
)

// Auth is a middleware that protects routes that require authentication.
func Auth(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing or malformed JWT"})
	}

	tokenString := authHeader[7:] // "Bearer "

	claims, err := auth.ValidateToken(tokenString)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired JWT"})
	}

	c.Locals("userID", claims.UserID)
	c.Locals("role", claims.Role)

	return c.Next()
}
