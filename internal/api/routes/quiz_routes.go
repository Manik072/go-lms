package routes

import (
	"lms-go/internal/api/handlers"
	"lms-go/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// QuizRoutes sets up the quiz routes.
func QuizRoutes(app *fiber.App) {
	api := app.Group("/api")

	quiz := api.Group("/quizzes", middleware.Auth)

	quiz.Get("/:id", handlers.GetQuiz)

	// Instructor routes
	instructor := quiz.Group("/", middleware.Role("instructor"))
	instructor.Put("/:id", handlers.UpdateQuiz)
	instructor.Delete("/:id", handlers.DeleteQuiz)

	lesson := api.Group("/lessons/:lessonId/quizzes", middleware.Auth)

	lesson.Get("/", handlers.GetQuizzes)

	// Instructor routes
	lessonInstructor := lesson.Group("/", middleware.Role("instructor"))
	lessonInstructor.Post("/", handlers.CreateQuiz)
}
