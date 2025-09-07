package routes

import (
	"lms-go/internal/api/handlers"

	"github.com/gofiber/fiber/v2"
)

// AuthRoutes sets up the authentication routes.
func AuthRoutes(app *fiber.App) {
	api := app.Group("/api")

	auth := api.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)
}
