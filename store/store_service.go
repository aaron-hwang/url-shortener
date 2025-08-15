package store

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type StorageService struct {
	redisClient *redis.Client
}

var (
	storeService = &StorageService{}
	ctx          = context.Background()
)

const cacheDur = 6 * time.Hour

func InitializeService() *StorageService {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	pong, err := redisClient.Ping(ctx).Result()
	if err != nil {
		panic(fmt.Sprintf("Error while initing redis: %v", err))
	}

	fmt.Printf("\nRedis successfully initialized: pong message %s", pong)
	storeService.redisClient = redisClient
	return storeService
}

// API for our store

func SaveURLMapping(shortURL, originalURL, userID string) {
	err := storeService.redisClient.Set(ctx, shortURL, originalURL, cacheDur).Err()
	if err != nil {
		panic(fmt.Sprintf("Failed to save short url mapping: {%s} to {%s}", shortURL, originalURL))
	}
}

func GetOriginalURL(short string) string {
	res, err := storeService.redisClient.Get(ctx, short).Result()
	if err != nil {
		panic(fmt.Sprintf("Failed to get original url associated with short url : {%s}", short))
	}
	return res
}
