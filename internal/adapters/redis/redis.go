package redis

import (
	"context"
	"log"
	"os"

	goredis "github.com/redis/go-redis/v9"
)

func NewClient() *goredis.Client {

	redis_url := os.Getenv("REDIS_URL")
	if redis_url == "" {
		redis_url = "localhost:6379"
	}

	rdb := goredis.NewClient(&goredis.Options{
		Addr:     redis_url,
		Password: "",
		DB:       0,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}
	log.Printf("connected to redis at %s", redis_url)

	return rdb
}
