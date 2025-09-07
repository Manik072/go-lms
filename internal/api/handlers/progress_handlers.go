package handlers

import (
	"lms-go/internal/database"
	"lms-go/internal/models"

	"github.com/gofiber/fiber/v2"
)

// MarkLessonAsComplete is the handler for marking a lesson as complete.
func MarkLessonAsComplete(c *fiber.Ctx) error {
	var progress models.Progress

	lessonID := c.Params("id")
	userID := c.Locals("userID").(uint)

	if err := database.DB.Where("id = ?", lessonID).First(&models.Lesson{}).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Lesson not found"})
	}

	progress.LessonID = c.Locals("lessonID").(uint)
	progress.UserID = userID
	progress.Completed = true

	if err := database.DB.Where("user_id = ? AND lesson_id = ?", userID, lessonID).First(&models.Progress{}).Error; err == nil {
		if err := database.DB.Model(&models.Progress{}).Where("user_id = ? AND lesson_id = ?", userID, lessonID).Update("completed", true).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to mark lesson as complete"})
		}
	} else {
		if err := database.DB.Create(&progress).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to mark lesson as complete"})
		}
	}

	return c.Status(fiber.StatusOK).JSON(progress)
}
