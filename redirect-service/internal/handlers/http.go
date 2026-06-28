package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/jayaram/url-shortener/redirect-service/internal/config"
	"github.com/jayaram/url-shortener/redirect-service/internal/kafka"
	"github.com/jayaram/url-shortener/redirect-service/internal/models"
	"github.com/jayaram/url-shortener/redirect-service/internal/ratelimit"
	"github.com/jayaram/url-shortener/redirect-service/internal/repository"
	"github.com/jayaram/url-shortener/redirect-service/internal/service"
)

type Handler struct {
	cfg       *config.Config
	repo      *repository.URLRepository
	shortener *service.ShortenerService
	rdb       *redis.Client
	limiter   *ratelimit.Limiter
	producer  *kafka.ClickProducer
}

type shortenRequest struct {
	URL         string `json:"url"`
	UserID      string `json:"user_id"`
	CustomAlias string `json:"custom_alias"`
	TTLDays     *int   `json:"ttl_days"`
}

func NewHandler(cfg *config.Config, repo *repository.URLRepository, shortener *service.ShortenerService, rdb *redis.Client, limiter *ratelimit.Limiter, producer *kafka.ClickProducer) *Handler {
	return &Handler{cfg: cfg, repo: repo, shortener: shortener, rdb: rdb, limiter: limiter, producer: producer}
}

func (h *Handler) Register(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Post("/shorten", h.rateLimitMiddleware, h.Shorten)
	app.Get("/:code", h.Redirect)
}

func (h *Handler) rateLimitMiddleware(c *fiber.Ctx) error {
	ip := c.IP()
	allowed, retryAfter, err := h.limiter.Check(c.Context(), ip)
	if err != nil {
		log.Printf("rate limit fallback: %v", err)
		return c.Next()
	}
	if !allowed {
		c.Set("Retry-After", fmt.Sprintf("%d", retryAfter))
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "rate limit exceeded"})
	}
	return c.Next()
}

func (h *Handler) Shorten(c *fiber.Ctx) error {
	var req shortenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	u, err := h.shortener.Shorten(ctx, strings.TrimSpace(req.URL), strings.TrimSpace(req.UserID), strings.TrimSpace(req.CustomAlias), req.TTLDays)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL), errors.Is(err, service.ErrInvalidAlias):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		case errors.Is(err, service.ErrAliasConflict):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to shorten url"})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"short_code": u.ShortCode,
		"short_url":  fmt.Sprintf("%s/%s", strings.TrimSuffix(h.cfg.BaseURL, "/"), u.ShortCode),
		"expires_at": u.ExpiresAt,
	})
}

func (h *Handler) Redirect(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}

	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()

	cacheKey := h.cfg.CachePrefix + code
	if cached, err := h.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var cu models.CachedURL
		if err := json.Unmarshal([]byte(cached), &cu); err == nil {
			if cu.ExpiresAt == nil || cu.ExpiresAt.After(time.Now().UTC()) {
				log.Printf("CACHE HIT code=%s", code)
				h.postRedirectAsync(c, code, cu.LongURL)
				return c.Redirect(cu.LongURL, fiber.StatusMovedPermanently)
			}
			_, _ = h.rdb.Del(ctx, cacheKey).Result()
		}
	}

	log.Printf("CACHE MISS code=%s", code)
	u, err := h.repo.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "short code not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "lookup failed"})
	}

	if u.ExpiresAt != nil && u.ExpiresAt.Before(time.Now().UTC()) {
		_, _ = h.rdb.Del(ctx, cacheKey).Result()
		return c.Status(fiber.StatusGone).JSON(fiber.Map{"error": "short url expired"})
	}

	ttl := 24 * time.Hour
	if u.ExpiresAt != nil {
		ttl = time.Until(*u.ExpiresAt)
		if ttl < 0 {
			ttl = time.Second
		}
	}

	payload, _ := json.Marshal(models.CachedURL{LongURL: u.LongURL, ExpiresAt: u.ExpiresAt})
	_ = h.rdb.Set(ctx, cacheKey, payload, ttl).Err()

	h.postRedirectAsync(c, u.ShortCode, u.LongURL)
	return c.Redirect(u.LongURL, fiber.StatusMovedPermanently)
}

func (h *Handler) postRedirectAsync(c *fiber.Ctx, shortCode, longURL string) {
	go h.repo.IncrementClickCount(context.Background(), shortCode)

	event := models.ClickEvent{
		EventID:   uuid.NewString(),
		ShortCode: shortCode,
		LongURL:   longURL,
		UserAgent: c.Get("User-Agent"),
		IP:        c.IP(),
		Country:   defaultString(c.Get("X-Country"), "unknown"),
		Timestamp: time.Now().UTC(),
		Referrer:  defaultString(c.Get("Referer"), "direct"),
	}

	go h.producer.PublishClick(context.Background(), event)
}

func defaultString(v, fallback string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	return v
}
