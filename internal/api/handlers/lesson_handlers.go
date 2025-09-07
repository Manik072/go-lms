package handlers

import (
	"lms-go/internal/database"
	"lms-go/internal/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// CreateLesson is the handler for creating a new lesson.
func CreateLesson(c *fiber.Ctx) error {
	var lesson models.Lesson

	if err := c.BodyParser(&lesson); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	courseID := c.Params("courseId")

	if err := database.DB.Where("id = ?", courseID).First(&models.Course{}).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Course not found"})
	}

	parsedCourseID, err := strconv.ParseUint(courseID, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Course ID"})
	}
	lesson.CourseID = uint(parsedCourseID)

	if err := database.DB.Create(&lesson).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create lesson"})
	}

	return c.Status(fiber.StatusCreated).JSON(lesson)
}

// GetLessons is the handler for getting all lessons for a course.
func GetLessons(c *fiber.Ctx) error {
	var lessons []models.Lesson

	courseID := c.Params("courseId")

	if err := database.DB.Where("course_id = ?", courseID).Find(&lessons).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get lessons"})
	}

	return c.JSON(lessons)
}

// GetLesson is the handler for getting a single lesson.
func GetLesson(c *fiber.Ctx) error {
	var lesson models.Lesson

	id := c.Params("id")

	if err := database.DB.First(&lesson, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Lesson not found"})
	}

	return c.JSON(lesson)
}

// UpdateLesson is the handler for updating a lesson.
func UpdateLesson(c *fiber.Ctx) error {
	var lesson models.Lesson

	id := c.Params("id")

	if err := database.DB.First(&lesson, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Lesson not found"})
	}

	if err := c.BodyParser(&lesson); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := database.DB.Save(&lesson).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update lesson"})
	}

	return c.JSON(lesson)
}

// DeleteLesson is the handler for deleting a lesson.
func DeleteLesson(c *fiber.Ctx) error {
	var lesson models.Lesson

	id := c.Params("id")

	if err := database.DB.First(&lesson, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Lesson not found"})
	}

	if err := database.DB.Delete(&lesson).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete lesson"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
