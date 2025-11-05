package di

import (
	"log"

	bootserver "github.com/abhiii71/clean-code-abhi/pkg/boot"
	"github.com/abhiii71/clean-code-abhi/pkg/config"
	"github.com/abhiii71/clean-code-abhi/pkg/db"
	userauth "github.com/abhiii71/clean-code-abhi/pkg/user_auth"
	"github.com/go-redis/redis/v8"
)

func InitializeEvents(conf config.Config) (*bootserver.ServerHttp, error) {
	DB := db.ConnectPGDB(conf)

	// ✅ Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     conf.RedisHost, // e.g., "localhost:6379"
		Password: "",             // if any
		DB:       0,
	})
	if _, err := rdb.Ping(rdb.Context()).Result(); err != nil {
		log.Fatalf("❌ Failed to connect to Redis: %v", err)
	} else {
		log.Println("✅ Connected to Redis successfully!")
	}
	// Wrap Redis client into your RedisEntity abstraction
	redisEntity := userauth.NewRedisEntity(rdb)

	// Create rate limiter middleware instance
	rateLimiter := userauth.NewRateLimiterMiddleware(redisEntity)

	userRepository := userauth.NewRepository(DB)
	userService := userauth.NewService(userRepository)
	userHandler := userauth.NewHandler(userService)

	serverHttp := bootserver.NewServerHttp(*userHandler, rateLimiter)

	return serverHttp, nil

}
