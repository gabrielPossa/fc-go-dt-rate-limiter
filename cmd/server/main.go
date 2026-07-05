package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	storages "github.com/gabrielPossa/fc-go-dt-rate-limiter/internal/Storages"
	ratelimiter "github.com/gabrielPossa/fc-go-dt-rate-limiter/internal/rateLimiter"
	"github.com/gabrielPossa/fc-go-dt-rate-limiter/internal/webserver"
	middlewares "github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/Middlewares"
	"github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/utils"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

func run(ctx context.Context) error {
	// SIGINT = Ctrl+C local; SIGTERM = docker stop / kubernetes.
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	_ = godotenv.Load()

	logger := utils.GetLogger()
	logger.Info("Starting Rate Limiter Server Test - init")

	redisAddr := utils.GetEnv("REDIS_ADDRESS", "redis:6379")
	redisPassword := utils.GetEnv("REDIS_PASS", "")

	redisDB := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0, // use default DB
		OnConnect: func(ctx context.Context, cn *redis.Conn) error {
			logger.Success("RedisDB Connected")
			return nil
		},
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	})
	if err := redisDB.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis setup failed: %w", err)
	}
	defer redisDB.Close()

	storage := storages.NewRedisStorage(redisDB)

	limiter := ratelimiter.NewRateLimiter(storage)

	webs := webserver.NewWebServer(utils.GetEnv("PORT", "8080"))
	webs.AddMiddlewares(middlewares.Logging(logger))
	webs.AddMiddlewares(middlewares.RateLimiter(limiter, logger))

	webs.AddHandler("/", webserver.GET, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))

	webs.AddHandler("/", webserver.POST, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))

	logger.Info("Rate Limiter Server Test - Init Completed")

	logger.Info("Starting Rate Limiter Server Test - main")
	if err := webs.Start(ctx); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	logger.Info("Rate Limiter Server Test - gracefully shut down")
	return nil
}

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}
