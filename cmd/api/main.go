package main

import (
	"log"
	"lms-go/internal/api/routes"
	"lms-go/internal/cache"
	"lms-go/internal/database"
	"lms-go/internal/worker"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

func main() {
	database.Connect()
	cache.Connect()
	worker.InitClient()

	app := fiber.New()

	routes.AuthRoutes(app)
	routes.CourseRoutes(app)
	routes.LessonRoutes(app)
	routes.QuizRoutes(app)
	routes.EnrollmentRoutes(app)
	routes.ProgressRoutes(app)
	routes.SubmissionRoutes(app)

	go func() {
		srv := asynq.NewServer(
			asynq.RedisClientOpt{Addr: "localhost:6379"},
			asynq.Config{Concurrency: 10},
		)

		mux := asynq.NewServeMux()
		mux.HandleFunc(worker.TypeWelcomeEmail, worker.HandleWelcomeEmailTask)

		if err := srv.Run(mux); err != nil {
			log.Fatalf("could not run server: %v", err)
		}
	}()

	app.Listen(":3000")
}