package models

import (
	"time"
)

// User represents a user of the LMS, who can be a student or an instructor.
type User struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"not null"`
	Email     string    `gorm:"uniqueIndex;not null"`
	Password  string    `gorm:"not null"`
	Role      string    `gorm:"not null"` // "student" or "instructor"
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// Course represents a course in the LMS.
type Course struct {
	ID           uint   `gorm:"primaryKey"`
	Title        string `gorm:"not null"`
	Description  string
	InstructorID uint
	Instructor   User `gorm:"foreignKey:InstructorID"`
	Lessons      []Lesson
	Enrollments  []Enrollment
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

// Lesson represents a lesson within a course.
type Lesson struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"not null"`
	Content     string
	CourseID    uint
	Course      Course `gorm:"foreignKey:CourseID"`
	Quizzes     []Quiz
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

// Enrollment represents the many-to-many relationship between users and courses.
type Enrollment struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID"`
	CourseID  uint      `gorm:"not null"`
	Course    Course    `gorm:"foreignKey:CourseID"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// Quiz represents a quiz within a lesson.
type Quiz struct {
	ID        uint       `gorm:"primaryKey"`
	Title     string     `gorm:"not null"`
	LessonID  uint       `gorm:"not null"`
	Lesson    Lesson     `gorm:"foreignKey:LessonID"`
	Questions []Question `gorm:"foreignKey:QuizID"`
	CreatedAt time.Time  `gorm:"autoCreateTime"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime"`
}

// Question represents a question in a quiz.
type Question struct {
	ID        uint     `gorm:"primaryKey"`
	Text      string   `gorm:"not null"`
	QuizID    uint     `gorm:"not null"`
	Quiz      Quiz     `gorm:"foreignKey:QuizID"`
	Answers   []Answer `gorm:"foreignKey:QuestionID"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// Answer represents an answer to a question in a quiz.
type Answer struct {
	ID         uint     `gorm:"primaryKey"`
	Text       string   `gorm:"not null"`
	IsCorrect  bool     `gorm:"not null"`
	QuestionID uint     `gorm:"not null"`
	Question   Question `gorm:"foreignKey:QuestionID"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime"`
}

// Submission represents a user's submission for a quiz.
type Submission struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID"`
	QuizID    uint      `gorm:"not null"`
	Quiz      Quiz      `gorm:"foreignKey:QuizID"`
	Score     int       `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// Progress represents a user's progress in a course.
type Progress struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID"`
	LessonID  uint      `gorm:"not null"`
	Lesson    Lesson    `gorm:"foreignKey:LessonID"`
	Completed bool      `gorm:"default:false"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
