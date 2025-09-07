package handlers

import (
	"lms-go/internal/database"
	"lms-go/internal/models"

	"github.com/gofiber/fiber/v2"
)

// Enroll is the handler for enrolling a student in a course.
func Enroll(c *fiber.Ctx) error {
	var enrollment models.Enrollment

	courseID := c.Params("id")
	userID := c.Locals("userID").(uint)

	if err := database.DB.Where("id = ?", courseID).First(&models.Course{}).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Course not found"})
	}

	enrollment.CourseID = c.Locals("courseID").(uint)
	enrollment.UserID = userID

	if err := database.DB.Create(&enrollment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to enroll in course"})
	}

	return c.Status(fiber.StatusCreated).JSON(enrollment)
}

// GetEnrolledCourses is the handler for getting all courses a student is enrolled in.
func GetEnrolledCourses(c *fiber.Ctx) error {
	var enrollments []models.Enrollment

	userID := c.Locals("userID").(uint)

	if err := database.DB.Where("user_id = ?", userID).Find(&enrollments).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get enrolled courses"})
	}

	return c.JSON(enrollments)
}
