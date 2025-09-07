package routes

import (
	"lms-go/internal/api/handlers"
	"lms-go/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// ProgressRoutes sets up the progress routes.
func ProgressRoutes(app *fiber.App) {
	api := app.Group("/api", middleware.Auth)

	api.Post("/lessons/:id/complete", handlers.MarkLessonAsComplete)
}
