package cache

import (
	"context"
	"log"
	"os"

	"github.com/go-redis/redis/v8"
)

var RDB *redis.Client

func Connect() {
	redisAddr := os.Getenv("REDIS_ADDR")
	log.Println("Redis Address:", redisAddr) // Debugging line
	RDB = redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	_, err := RDB.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis")
	}
}
