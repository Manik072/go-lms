package worker

import (
	"context"
	"encoding/json"
	"log"

	"github.com/hibiken/asynq"
)

const (
	TypeWelcomeEmail = "email:welcome"
)

// NewWelcomeEmailTask creates a new welcome email task.
func NewWelcomeEmailTask(userID uint) (*asynq.Task, error) {
	payload, err := json.Marshal(map[string]interface{}{"user_id": userID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeWelcomeEmail, payload), nil
}

// HandleWelcomeEmailTask handles the welcome email task.
func HandleWelcomeEmailTask(ctx context.Context, t *asynq.Task) error {
	var p map[string]interface{}
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	userID := p["user_id"].(float64)
	log.Printf("Sending welcome email to user %d", uint(userID))
	return nil
}
