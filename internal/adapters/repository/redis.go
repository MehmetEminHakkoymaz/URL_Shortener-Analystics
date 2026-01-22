package repository

import (
	"context"
	"time"
	"url-shortener/internal/core/ports"

	"github.com/redis/go-redis/v9"
)

type redisRepository struct {
	client *redis.Client
}

func NewRedisRepository(client *redis.Client) ports.CacheRepository {
	return &redisRepository{client: client}
}

func (r *redisRepository) Set(ctx context.Context, key string, value string) error {
	return r.client.Set(ctx, key, value, 24*time.Hour).Err() // TTL 24h
}

func (r *redisRepository) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}
