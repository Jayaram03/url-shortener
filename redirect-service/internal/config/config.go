package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                  string
	BaseURL               string
	PostgresDSN           string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	KafkaBrokers          []string
	KafkaTopicClicks      string
	ShortCodeLength       int
	DefaultTTLDays        int
	RateLimitCapacity     int
	RateLimitRefillPerMin int
	CachePrefix           string
	RatePrefix            string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:                  env("APP_PORT", "8081"),
		BaseURL:               env("BASE_URL", "http://localhost:8081"),
		PostgresDSN:           env("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable"),
		RedisAddr:             env("REDIS_ADDR", "localhost:6379"),
		RedisPassword:         env("REDIS_PASSWORD", ""),
		RedisDB:               envInt("REDIS_DB", 0),
		KafkaBrokers:          strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopicClicks:      env("KAFKA_TOPIC_CLICKS", "click-events"),
		ShortCodeLength:       envInt("SHORT_CODE_LENGTH", 6),
		DefaultTTLDays:        envInt("DEFAULT_TTL_DAYS", 30),
		RateLimitCapacity:     envInt("RATE_LIMIT_CAPACITY", 10),
		RateLimitRefillPerMin: envInt("RATE_LIMIT_REFILL_PER_MIN", 10),
		CachePrefix:           env("CACHE_PREFIX", "url:"),
		RatePrefix:            env("RATE_PREFIX", "rate:"),
	}
	if cfg.ShortCodeLength < 4 {
		return nil, fmt.Errorf("SHORT_CODE_LENGTH must be >= 4")
	}
	return cfg, nil
}

func env(key string, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
