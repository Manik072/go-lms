package routes

import (
	"lms-go/internal/api/handlers"
	"lms-go/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// CourseRoutes sets up the course routes.
func CourseRoutes(app *fiber.App) {
	api := app.Group("/api")

	course := api.Group("/courses")

	course.Get("/", handlers.GetCourses)
	course.Get("/:id", handlers.GetCourse)

	// Instructor routes
	instructor := course.Group("/", middleware.Auth, middleware.Role("instructor"))
	instructor.Post("/", handlers.CreateCourse)
	instructor.Put("/:id", handlers.UpdateCourse)
	instructor.Delete("/:id", handlers.DeleteCourse)
}
