package handlers

import (
	"context"
	"encoding/json"
	"lms-go/internal/cache"
	"lms-go/internal/database"
	"lms-go/internal/models"
	"time"

	"github.com/gofiber/fiber/v2"
)

// CreateCourse is the handler for creating a new course.
func CreateCourse(c *fiber.Ctx) error {
	var course models.Course

	if err := c.BodyParser(&course); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	userID := c.Locals("userID").(uint)
	course.InstructorID = userID

	if err := database.DB.Create(&course).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create course"})
	}

	// Invalidate cache
	cache.RDB.Del(context.Background(), "courses")

	return c.Status(fiber.StatusCreated).JSON(course)
}

// GetCourses is the handler for getting all courses.
func GetCourses(c *fiber.Ctx) error {
	// Check cache first
	val, err := cache.RDB.Get(context.Background(), "courses").Result()
	if err == nil {
		var courses []models.Course
		json.Unmarshal([]byte(val), &courses)
		return c.JSON(courses)
	}

	// If not in cache, get from database
	var courses []models.Course

	if err := database.DB.Find(&courses).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get courses"})
	}

	// Store in cache
	json, _ := json.Marshal(courses)
	cache.RDB.Set(context.Background(), "courses", json, 10*time.Minute)

	return c.JSON(courses)
}

// GetCourse is the handler for getting a single course.
func GetCourse(c *fiber.Ctx) error {
	var course models.Course

	id := c.Params("id")

	// Check cache first
	val, err := cache.RDB.Get(context.Background(), "course:"+id).Result()
	if err == nil {
		json.Unmarshal([]byte(val), &course)
		return c.JSON(course)
	}

	// If not in cache, get from database
	if err := database.DB.First(&course, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Course not found"})
	}

	// Store in cache
	json, _ := json.Marshal(course)
	cache.RDB.Set(context.Background(), "course:"+id, json, 10*time.Minute)

	return c.JSON(course)
}

// UpdateCourse is the handler for updating a course.
func UpdateCourse(c *fiber.Ctx) error {
	var course models.Course

	id := c.Params("id")

	if err := database.DB.First(&course, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Course not found"})
	}

	if err := c.BodyParser(&course); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := database.DB.Save(&course).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update course"})
	}

	// Invalidate cache
	cache.RDB.Del(context.Background(), "courses", "course:"+id)

	return c.JSON(course)
}

// DeleteCourse is the handler for deleting a course.
func DeleteCourse(c *fiber.Ctx) error {
	var course models.Course

	id := c.Params("id")

	if err := database.DB.First(&course, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Course not found"})
	}

	if err := database.DB.Delete(&course).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete course"})
	}

	// Invalidate cache
	cache.RDB.Del(context.Background(), "courses", "course:"+id)

	return c.SendStatus(fiber.StatusNoContent)
}