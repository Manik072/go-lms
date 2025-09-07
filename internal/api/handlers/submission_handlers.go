package handlers

import (
	"lms-go/internal/database"
	"lms-go/internal/models"

	"github.com/gofiber/fiber/v2"
)

// SubmitQuiz is the handler for submitting a quiz.
func SubmitQuiz(c *fiber.Ctx) error {
	var submission models.Submission
	var answers []models.Answer

	quizID := c.Params("id")
	userID := c.Locals("userID").(uint)

	if err := c.BodyParser(&answers); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := database.DB.Where("id = ?", quizID).First(&models.Quiz{}).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Quiz not found"})
	}

	var score int
	for _, answer := range answers {
		var correctAnswer models.Answer
		if err := database.DB.Where("id = ? AND is_correct = ?", answer.ID, true).First(&correctAnswer).Error; err == nil {
			score++
		}
	}

	submission.QuizID = c.Locals("quizID").(uint)
	submission.UserID = userID
	submission.Score = score

	if err := database.DB.Create(&submission).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to submit quiz"})
	}

	return c.Status(fiber.StatusCreated).JSON(submission)
}
