package routes

import (
	"lms-go/internal/api/handlers"
	"lms-go/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// EnrollmentRoutes sets up the enrollment routes.
func EnrollmentRoutes(app *fiber.App) {
	api := app.Group("/api", middleware.Auth)

	api.Post("/courses/:id/enroll", handlers.Enroll)
	api.Get("/my-courses", handlers.GetEnrolledCourses)
}
