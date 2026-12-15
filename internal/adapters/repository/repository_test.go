package repository

import (
	"errors"
	"os"
	"strconv"
	"testing"
	"time"
	"url-shortener/internal/core/domain"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// These tests need real servers. They are skipped unless the addresses are set:
// TEST_DATABASE_URL for PostgreSQL and TEST_REDIS_ADDR for Redis.

func uniqueID() string { return "test" + strconv.FormatInt(time.Now().UnixNano(), 36) }

func TestPostgresRepository(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&domain.URL{}); err != nil {
		t.Fatal(err)
	}
	repo := NewPostgresRepository(db)
	id := uniqueID()
	t.Cleanup(func() { db.Delete(&domain.URL{}, "id = ?", id) })

	if _, err := repo.GetByID(t.Context(), id); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("before Save: error = %v, want ErrNotFound", err)
	}
	if err := repo.Save(t.Context(), &domain.URL{ID: id, OriginalURL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(t.Context(), &domain.URL{ID: id, OriginalURL: "https://example.org"}); !errors.Is(err, domain.ErrCodeTaken) {
		t.Errorf("second Save: error = %v, want ErrCodeTaken", err)
	}
	for range 3 {
		if err := repo.IncrementVisits(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.GetByID(t.Context(), id)
	if err != nil || got.OriginalURL != "https://example.com" || got.Visits != 3 {
		t.Errorf("GetByID = %+v, %v", got, err)
	}
}

func TestRedisRepository(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is not set")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	cache := NewRedisRepository(client)
	key := uniqueID()

	if _, err := cache.Get(t.Context(), key); err == nil {
		t.Error("Get of a missing key returned no error")
	}
	if err := cache.Set(t.Context(), key, "https://example.com"); err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Get(t.Context(), key); err != nil || got != "https://example.com" {
		t.Errorf("Get = %q, %v", got, err)
	}
	client.Del(t.Context(), key)
}
