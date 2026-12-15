package services

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"math/big"
	"net/url"
	"strings"
	"sync"
	"time"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"
	"url-shortener/pkg/base62"
)

const (
	maxURLLength = 2048
	saveAttempts = 5
	visitTimeout = 5 * time.Second
)

// Codes are random numbers below 62^7, so they have at most 7 characters.
var codeLimit = new(big.Int).Exp(big.NewInt(62), big.NewInt(7), nil)

type shortenerService struct {
	urlRepo   ports.URLRepository
	cacheRepo ports.CacheRepository
	visits    sync.WaitGroup
}

func NewShortenerService(urlRepo ports.URLRepository, cacheRepo ports.CacheRepository) ports.ShortenerService {
	return &shortenerService{
		urlRepo:   urlRepo,
		cacheRepo: cacheRepo,
	}
}

func (s *shortenerService) Shorten(ctx context.Context, originalURL string) (string, error) {
	originalURL = strings.TrimSpace(originalURL)
	if !validURL(originalURL) {
		return "", domain.ErrInvalidURL
	}

	// A random code can already be in use. In that case, try another one.
	for range saveAttempts {
		code, err := newCode()
		if err != nil {
			return "", err
		}

		err = s.urlRepo.Save(ctx, &domain.URL{ID: code, OriginalURL: originalURL, CreatedAt: time.Now()})
		if errors.Is(err, domain.ErrCodeTaken) {
			continue
		}
		if err != nil {
			return "", err
		}

		s.cache(ctx, code, originalURL)
		return code, nil
	}
	return "", domain.ErrCodeTaken
}

func (s *shortenerService) Resolve(ctx context.Context, code string) (string, error) {
	if !validCode(code) {
		return "", domain.ErrNotFound
	}

	// A cache error is treated as a miss: the database has the answer.
	if cachedURL, err := s.cacheRepo.Get(ctx, code); err == nil && cachedURL != "" {
		s.countVisit(code)
		return cachedURL, nil
	}

	urlItem, err := s.urlRepo.GetByID(ctx, code)
	if err != nil {
		return "", err
	}

	s.cache(ctx, code, urlItem.OriginalURL)
	s.countVisit(code)
	return urlItem.OriginalURL, nil
}

func (s *shortenerService) Stats(ctx context.Context, code string) (*domain.URL, error) {
	if !validCode(code) {
		return nil, domain.ErrNotFound
	}
	return s.urlRepo.GetByID(ctx, code)
}

func (s *shortenerService) Wait() {
	s.visits.Wait()
}

// countVisit saves the visit in the background, so the redirect does not wait for the database.
func (s *shortenerService) countVisit(code string) {
	s.visits.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), visitTimeout)
		defer cancel()
		if err := s.urlRepo.IncrementVisits(ctx, code); err != nil {
			slog.Error("visit not counted", "code", code, "error", err)
		}
	})
}

// cache stores the link. The service works without the cache, so an error is only logged.
func (s *shortenerService) cache(ctx context.Context, code, originalURL string) {
	if err := s.cacheRepo.Set(ctx, code, originalURL); err != nil {
		slog.Warn("link not cached", "code", code, "error", err)
	}
}

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, codeLimit)
	if err != nil {
		return "", err
	}
	return base62.Encode(n.Uint64()), nil
}

func validCode(code string) bool {
	_, err := base62.Decode(code)
	return err == nil
}

func validURL(raw string) bool {
	if len(raw) > maxURLLength {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}
