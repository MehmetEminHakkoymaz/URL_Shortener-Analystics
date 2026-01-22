package services

import (
	"context"
	"errors"
	"math/rand"
	"time"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"
	"url-shortener/pkg/base62"
)

type shortenerService struct {
	urlRepo   ports.URLRepository
	cacheRepo ports.CacheRepository
}

func NewShortenerService(urlRepo ports.URLRepository, cacheRepo ports.CacheRepository) ports.ShortenerService {
	return &shortenerService{
		urlRepo:   urlRepo,
		cacheRepo: cacheRepo,
	}
}

func (s *shortenerService) Shorten(ctx context.Context, originalURL string) (string, error) {
	// 1. Generate ID (For this demo, we use a random number generator + Base62)
	// In production, use a distributed ID generator (e.g., Snowflake)
	// or rely on DB auto-increment ID (requires insert then update).
	id := rand.New(rand.NewSource(time.Now().UnixNano())).Uint64() % 10000000000 // Simple random
	code := base62.Encode(id)

	urlItem := &domain.URL{
		ID:          code,
		OriginalURL: originalURL,
		CreatedAt:   time.Now(),
		Visits:      0,
	}

	// 2. Save to DB
	if err := s.urlRepo.Save(ctx, urlItem); err != nil {
		return "", err
	}

	// 3. Cache it (Optional write-through)
	_ = s.cacheRepo.Set(ctx, code, originalURL)

	return code, nil
}

func (s *shortenerService) Resolve(ctx context.Context, code string) (string, error) {
	// 1. Check Cache
	cachedURL, err := s.cacheRepo.Get(ctx, code)
	if err == nil && cachedURL != "" {
		// Async increment stats (fire and forget or queue)
		go s.urlRepo.IncrementVisits(context.Background(), code)
		return cachedURL, nil
	}

	// 2. Check DB
	urlItem, err := s.urlRepo.GetByID(ctx, code)
	if err != nil {
		return "", errors.New("URL not found")
	}

	// 3. Populate Cache
	_ = s.cacheRepo.Set(ctx, code, urlItem.OriginalURL)

	// 4. Increment Stats
	go s.urlRepo.IncrementVisits(context.Background(), code)

	return urlItem.OriginalURL, nil
}
