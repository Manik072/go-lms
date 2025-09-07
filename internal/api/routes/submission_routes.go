package routes

import (
	"lms-go/internal/api/handlers"
	"lms-go/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// SubmissionRoutes sets up the submission routes.
func SubmissionRoutes(app *fiber.App) {
	api := app.Group("/api", middleware.Auth)

	api.Post("/quizzes/:id/submit", handlers.SubmitQuiz)
}
