package services

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"url-shortener/internal/core/domain"
)

var errDown = errors.New("connection refused")

// fakeRepo keeps the links in memory. The first `taken` calls to Save report a used code.
type fakeRepo struct {
	mu    sync.Mutex
	urls  map[string]*domain.URL
	taken int
	saves int
	reads int
	err   error
}

func (r *fakeRepo) Save(_ context.Context, url *domain.URL) error {
	r.saves++
	if r.err != nil {
		return r.err
	}
	if r.saves <= r.taken {
		return domain.ErrCodeTaken
	}
	r.urls[url.ID] = url
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id string) (*domain.URL, error) {
	r.reads++
	if r.err != nil {
		return nil, r.err
	}
	if url, ok := r.urls[id]; ok {
		return url, nil
	}
	return nil, domain.ErrNotFound
}

func (r *fakeRepo) IncrementVisits(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.urls[id].Visits++
	return nil
}

type fakeCache struct {
	values map[string]string
	err    error
}

func (c *fakeCache) Set(_ context.Context, key, value string) error {
	if c.err == nil {
		c.values[key] = value
	}
	return c.err
}

func (c *fakeCache) Get(_ context.Context, key string) (string, error) {
	if value, ok := c.values[key]; ok && c.err == nil {
		return value, nil
	}
	return "", errors.New("cache miss")
}

func newFakes() (*fakeRepo, *fakeCache) {
	return &fakeRepo{urls: map[string]*domain.URL{}}, &fakeCache{values: map[string]string{}}
}

func TestShortenAndResolve(t *testing.T) {
	repo, cache := newFakes()
	svc := NewShortenerService(repo, cache)

	code, err := svc.Shorten(t.Context(), "  https://example.com/page?q=1  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(code) == 0 || len(code) > 7 {
		t.Errorf("code %q, want 1 to 7 characters", code)
	}

	got, err := svc.Resolve(t.Context(), code)
	if err != nil || got != "https://example.com/page?q=1" {
		t.Errorf("Resolve = %q, %v", got, err)
	}
	if repo.reads != 0 {
		t.Errorf("database read %d times, want the cache to answer", repo.reads)
	}
}

func TestShortenRejectsInvalidURLs(t *testing.T) {
	repo, cache := newFakes()
	svc := NewShortenerService(repo, cache)

	for _, raw := range []string{
		"", "example.com", "/path", "https://", "https://:8080", "javascript:alert(1)", "ftp://example.com/file",
		"https://example.com/" + strings.Repeat("a", maxURLLength),
	} {
		if _, err := svc.Shorten(t.Context(), raw); !errors.Is(err, domain.ErrInvalidURL) {
			t.Errorf("Shorten(%.40q) error = %v, want ErrInvalidURL", raw, err)
		}
	}
	if repo.saves != 0 {
		t.Errorf("%d invalid links saved", repo.saves)
	}
}

func TestShortenTriesAnotherCodeWhenTaken(t *testing.T) {
	repo, cache := newFakes()
	repo.taken = 2
	svc := NewShortenerService(repo, cache)

	if _, err := svc.Shorten(t.Context(), "https://example.com"); err != nil {
		t.Fatal(err)
	}
	if repo.saves != 3 {
		t.Errorf("saved %d times, want 3", repo.saves)
	}

	repo.saves, repo.taken = 0, 100
	if _, err := svc.Shorten(t.Context(), "https://example.com"); !errors.Is(err, domain.ErrCodeTaken) {
		t.Errorf("error = %v, want ErrCodeTaken", err)
	}
	if repo.saves != saveAttempts {
		t.Errorf("saved %d times, want %d", repo.saves, saveAttempts)
	}
}

func TestEveryVisitIsCounted(t *testing.T) {
	repo, cache := newFakes()
	svc := NewShortenerService(repo, cache)
	code, err := svc.Shorten(t.Context(), "https://example.com")
	if err != nil {
		t.Fatal(err)
	}

	for i := range 20 {
		if i == 10 {
			clear(cache.values) // The second half starts from the database.
		}
		if _, err := svc.Resolve(t.Context(), code); err != nil {
			t.Fatal(err)
		}
	}
	svc.Wait()

	stats, err := svc.Stats(t.Context(), code)
	if err != nil || stats.Visits != 20 {
		t.Errorf("Stats = %+v, %v, want 20 visits", stats, err)
	}
}

func TestWorksWithoutCache(t *testing.T) {
	repo, cache := newFakes()
	cache.err = errDown
	svc := NewShortenerService(repo, cache)

	code, err := svc.Shorten(t.Context(), "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := svc.Resolve(t.Context(), code); err != nil || got != "https://example.com" {
		t.Errorf("Resolve = %q, %v", got, err)
	}
	svc.Wait()
}

func TestResolveErrors(t *testing.T) {
	repo, cache := newFakes()
	svc := NewShortenerService(repo, cache)

	if _, err := svc.Resolve(t.Context(), "favicon.ico"); !errors.Is(err, domain.ErrNotFound) || repo.reads != 0 {
		t.Errorf("invalid code: error = %v after %d reads, want ErrNotFound after 0", err, repo.reads)
	}
	if _, err := svc.Resolve(t.Context(), "abc123"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown code: error = %v, want ErrNotFound", err)
	}

	repo.err = errDown
	if _, err := svc.Resolve(t.Context(), "abc123"); !errors.Is(err, errDown) {
		t.Errorf("database down: error = %v, want the database error", err)
	}
}
