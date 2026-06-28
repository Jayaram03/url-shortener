package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"time"

	"github.com/jayaram/url-shortener/redirect-service/internal/models"
	"github.com/jayaram/url-shortener/redirect-service/internal/repository"
	"github.com/jayaram/url-shortener/redirect-service/internal/shortcode"
)

var (
	ErrInvalidURL    = errors.New("invalid url")
	ErrInvalidAlias  = errors.New("invalid custom alias")
	ErrAliasConflict = errors.New("custom alias already in use")
)

var aliasRegex = regexp.MustCompile(`^[A-Za-z0-9]{3,32}$`)

type ShortenerService struct {
	repo             *repository.URLRepository
	shortCodeLength  int
	defaultTTLInDays int
}

func NewShortenerService(repo *repository.URLRepository, shortCodeLength, defaultTTLInDays int) *ShortenerService {
	return &ShortenerService{
		repo:             repo,
		shortCodeLength:  shortCodeLength,
		defaultTTLInDays: defaultTTLInDays,
	}
}

func (s *ShortenerService) Shorten(ctx context.Context, longURL, userID, customAlias string, ttlDays *int) (*models.URL, error) {
	if err := validateURL(longURL); err != nil {
		return nil, err
	}

	if userID == "" {
		userID = "anonymous"
	}

	var expiresAt *time.Time
	effectiveTTL := s.defaultTTLInDays
	if ttlDays != nil {
		effectiveTTL = *ttlDays
	}
	if effectiveTTL > 0 {
		t := time.Now().UTC().Add(time.Duration(effectiveTTL) * 24 * time.Hour)
		expiresAt = &t
	}

	if customAlias != "" {
		if !aliasRegex.MatchString(customAlias) {
			return nil, ErrInvalidAlias
		}
		exists, err := s.repo.Exists(ctx, customAlias)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrAliasConflict
		}
		u := &models.URL{ShortCode: customAlias, LongURL: longURL, UserID: userID, ExpiresAt: expiresAt}
		if err := s.repo.Create(ctx, u); err != nil {
			return nil, err
		}
		return u, nil
	}

	for attempt := 0; attempt < 3; attempt++ {
		code, err := shortcode.Generate(s.shortCodeLength)
		if err != nil {
			return nil, err
		}
		exists, err := s.repo.Exists(ctx, code)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}

		u := &models.URL{ShortCode: code, LongURL: longURL, UserID: userID, ExpiresAt: expiresAt}
		if err := s.repo.Create(ctx, u); err != nil {
			return nil, err
		}
		return u, nil
	}

	return nil, fmt.Errorf("failed to generate unique short code after retries")
}

func validateURL(v string) error {
	parsed, err := url.ParseRequestURI(v)
	if err != nil {
		return ErrInvalidURL
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrInvalidURL
	}
	return nil
}
