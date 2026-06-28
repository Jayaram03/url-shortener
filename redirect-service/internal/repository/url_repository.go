package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/jayaram/url-shortener/redirect-service/internal/models"
)

var ErrNotFound = errors.New("url not found")

type URLRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) *URLRepository {
	return &URLRepository{db: db}
}

func (r *URLRepository) Create(ctx context.Context, u *models.URL) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *URLRepository) GetByCode(ctx context.Context, code string) (*models.URL, error) {
	var out models.URL
	err := r.db.WithContext(ctx).Where("short_code = ?", code).First(&out).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *URLRepository) Exists(ctx context.Context, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.URL{}).Where("short_code = ?", code).Count(&count).Error
	return count > 0, err
}

func (r *URLRepository) IncrementClickCount(ctx context.Context, code string) error {
	return r.db.WithContext(ctx).Model(&models.URL{}).Where("short_code = ?", code).Update("click_count", gorm.Expr("click_count + 1")).Error
}

func (r *URLRepository) DeleteExpired(ctx context.Context, now time.Time, limit int) (int64, error) {
	res := r.db.WithContext(ctx).Where("expires_at IS NOT NULL AND expires_at <= ?", now).Limit(limit).Delete(&models.URL{})
	return res.RowsAffected, res.Error
}
