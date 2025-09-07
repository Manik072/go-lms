package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// Role is a middleware that checks if the user has the required role.
func Role(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := c.Locals("role").(string)

		if userRole != role {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
		}

		return c.Next()
	}
}
