package worker

import (
	"github.com/hibiken/asynq"
)

var Client *asynq.Client

func InitClient() {
	redisAddr := "localhost:6379"
	Client = asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
}
