package handlers

import (
	"lms-go/internal/database"
	"lms-go/internal/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// CreateQuiz is the handler for creating a new quiz.
func CreateQuiz(c *fiber.Ctx) error {
	var quiz models.Quiz

	if err := c.BodyParser(&quiz); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	lessonID := c.Params("lessonId")

	if err := database.DB.Where("id = ?", lessonID).First(&models.Lesson{}).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Lesson not found"})
	}

	parsedLessonID, err := strconv.ParseUint(lessonID, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Lesson ID"})
	}
	quiz.LessonID = uint(parsedLessonID)

	if err := database.DB.Create(&quiz).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create quiz"})
	}

	return c.Status(fiber.StatusCreated).JSON(quiz)
}

// GetQuizzes is the handler for getting all quizzes for a lesson.
func GetQuizzes(c *fiber.Ctx) error {
	var quizzes []models.Quiz

	lessonID := c.Params("lessonId")

	if err := database.DB.Where("lesson_id = ?", lessonID).Find(&quizzes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get quizzes"})
	}

	return c.JSON(quizzes)
}

// GetQuiz is the handler for getting a single quiz.
func GetQuiz(c *fiber.Ctx) error {
	var quiz models.Quiz

	id := c.Params("id")

	if err := database.DB.First(&quiz, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Quiz not found"})
	}

	return c.JSON(quiz)
}

// UpdateQuiz is the handler for updating a quiz.
func UpdateQuiz(c *fiber.Ctx) error {
	var quiz models.Quiz

	id := c.Params("id")

	if err := database.DB.First(&quiz, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Quiz not found"})
	}

	if err := c.BodyParser(&quiz); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := database.DB.Save(&quiz).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update quiz"})
	}

	return c.JSON(quiz)
}

// DeleteQuiz is the handler for deleting a quiz.
func DeleteQuiz(c *fiber.Ctx) error {
	var quiz models.Quiz

	id := c.Params("id")

	if err := database.DB.First(&quiz, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Quiz not found"})
	}

	if err := database.DB.Delete(&quiz).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete quiz"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
