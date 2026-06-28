package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jayaram/url-shortener/redirect-service/internal/models"
)

var ErrNotFound = errors.New("url not found")

type URLRepository struct {
	db *pgxpool.Pool
}

func NewURLRepository(db *pgxpool.Pool) *URLRepository {
	return &URLRepository{db: db}
}

func (r *URLRepository) Create(ctx context.Context, u *models.URL) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO urls (short_code, long_url, user_id, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`, u.ShortCode, u.LongURL, u.UserID, u.ExpiresAt).Scan(&u.ID, &u.CreatedAt)
}

func (r *URLRepository) GetByCode(ctx context.Context, code string) (*models.URL, error) {
	var out models.URL
	err := r.db.QueryRow(ctx, `
		SELECT id, short_code, long_url, user_id, created_at, expires_at
		FROM urls WHERE short_code = $1
	`, code).Scan(&out.ID, &out.ShortCode, &out.LongURL, &out.UserID, &out.CreatedAt, &out.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *URLRepository) Exists(ctx context.Context, code string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM urls WHERE short_code = $1)`, code).Scan(&ok)
	return ok, err
}

func (r *URLRepository) IncrementClickCount(ctx context.Context, code string) {
	_, _ = r.db.Exec(ctx, `UPDATE urls SET click_count = click_count + 1 WHERE short_code = $1`, code)
}

func (r *URLRepository) DeleteExpired(ctx context.Context, now time.Time, limit int) (int64, error) {
	cmd, err := r.db.Exec(ctx, `
		DELETE FROM urls
		WHERE id IN (
			SELECT id FROM urls
			WHERE expires_at IS NOT NULL AND expires_at <= $1
			LIMIT $2
		)
	`, now, limit)
	if err != nil {
		return 0, err
	}
	return cmd.RowsAffected(), nil
}
