package routes

import (
	"lms-go/internal/api/handlers"
	"lms-go/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// LessonRoutes sets up the lesson routes.
func LessonRoutes(app *fiber.App) {
	api := app.Group("/api")

	lesson := api.Group("/lessons", middleware.Auth)

	lesson.Get("/:id", handlers.GetLesson)

	// Instructor routes
	instructor := lesson.Group("/", middleware.Role("instructor"))
	instructor.Put("/:id", handlers.UpdateLesson)
	instructor.Delete("/:id", handlers.DeleteLesson)

	course := api.Group("/courses/:courseId/lessons", middleware.Auth)

	course.Get("/", handlers.GetLessons)

	// Instructor routes
	courseInstructor := course.Group("/", middleware.Role("instructor"))
	courseInstructor.Post("/", handlers.CreateLesson)
}
