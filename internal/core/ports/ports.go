package ports

import (
	"context"
	"url-shortener/internal/core/domain"
)

type URLRepository interface {
	// Save returns domain.ErrCodeTaken if the short code is already in use.
	Save(ctx context.Context, url *domain.URL) error
	// GetByID returns domain.ErrNotFound if there is no such short code.
	GetByID(ctx context.Context, id string) (*domain.URL, error)
	IncrementVisits(ctx context.Context, id string) error
}

type CacheRepository interface {
	Set(ctx context.Context, key string, value string) error
	Get(ctx context.Context, key string) (string, error)
}

type ShortenerService interface {
	Shorten(ctx context.Context, originalURL string) (string, error)
	Resolve(ctx context.Context, code string) (string, error)
	Stats(ctx context.Context, code string) (*domain.URL, error)
	// Wait blocks until the visits counted in the background are saved.
	Wait()
}
