package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"github.com/jayaram/url-shortener/redirect-service/internal/config"
	"github.com/jayaram/url-shortener/redirect-service/internal/db"
	"github.com/jayaram/url-shortener/redirect-service/internal/handlers"
	"github.com/jayaram/url-shortener/redirect-service/internal/kafka"
	"github.com/jayaram/url-shortener/redirect-service/internal/models"
	"github.com/jayaram/url-shortener/redirect-service/internal/ratelimit"
	"github.com/jayaram/url-shortener/redirect-service/internal/repository"
	"github.com/jayaram/url-shortener/redirect-service/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	database, err := db.NewDB(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("postgres error: %v", err)
	}

	if err := database.AutoMigrate(&models.URL{}); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	rdb, err := db.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("redis error: %v", err)
	}
	defer rdb.Close()

	producer, err := kafka.NewClickProducer(cfg.KafkaBrokers, cfg.KafkaTopicClicks)
	if err != nil {
		log.Fatalf("kafka producer error: %v", err)
	}
	defer producer.Close()

	repo := repository.NewURLRepository(database)
	shortenerSvc := service.NewShortenerService(repo, cfg.ShortCodeLength, cfg.DefaultTTLDays)
	limiter := ratelimit.NewLimiter(rdb, cfg.RatePrefix, cfg.RateLimitCapacity, cfg.RateLimitRefillPerMin)

	service.StartExpiryCleaner(ctx, repo, 1*time.Minute)

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	h := handlers.NewHandler(cfg, repo, shortenerSvc, rdb, limiter, producer)
	h.Register(app)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = app.ShutdownWithContext(shutdownCtx)
	}()

	log.Printf("redirect-service listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
