package ports

import (
	"context"
	"url-shortener/internal/core/domain"
)

type URLRepository interface {
	Save(ctx context.Context, url *domain.URL) error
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
}
