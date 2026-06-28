package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/jayaram/url-shortener/redirect-service/internal/config"
	"github.com/jayaram/url-shortener/redirect-service/internal/kafka"
	"github.com/jayaram/url-shortener/redirect-service/internal/ratelimit"
)

func TestHealthEndpoint(t *testing.T) {
	app := fiber.New()
	handler := NewHandler(
		&config.Config{BaseURL: "http://localhost:8081", CachePrefix: "url:"},
		nil,
		nil,
		&redis.Client{},
		ratelimit.NewLimiter(&redis.Client{}, "rate:", 1, 1),
		&kafka.ClickProducer{},
	)
	handler.Register(app)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test returned error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestHandlerRegister(t *testing.T) {
	app := fiber.New()
	handler := NewHandler(
		&config.Config{BaseURL: "http://localhost:8081", CachePrefix: "url:"},
		nil,
		nil,
		&redis.Client{},
		ratelimit.NewLimiter(&redis.Client{}, "rate:", 1, 1),
		&kafka.ClickProducer{},
	)

	handler.Register(app)
	if app == nil {
		t.Fatal("expected fiber app to be initialized")
	}
}
