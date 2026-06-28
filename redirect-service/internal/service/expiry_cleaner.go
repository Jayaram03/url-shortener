package service

import (
	"context"
	"log"
	"time"

	"github.com/jayaram/url-shortener/redirect-service/internal/repository"
)

func StartExpiryCleaner(ctx context.Context, repo *repository.URLRepository, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				deleted, err := repo.DeleteExpired(ctx, time.Now().UTC(), 1000)
				if err != nil {
					log.Printf("expiry cleaner failed: %v", err)
					continue
				}
				if deleted > 0 {
					log.Printf("expiry cleaner deleted %d expired rows", deleted)
				}
			}
		}
	}()
}
