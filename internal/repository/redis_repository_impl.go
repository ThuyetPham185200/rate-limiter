// internal/repository/redis_repository_impl.go
package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepositoryImpl struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisRepository(client *redis.Client) *RedisRepositoryImpl {
	return &RedisRepositoryImpl{
		client: client,
		ctx:    context.Background(),
	}
}

func (r *RedisRepositoryImpl) Get(key string) (interface{}, error) {
	return r.client.Get(r.ctx, key).Result()
}

func (r *RedisRepositoryImpl) Set(key string, value interface{}, ttl time.Duration) error {
	return r.client.Set(r.ctx, key, value, ttl).Err()
}

func (r *RedisRepositoryImpl) Incr(key string, delta int64) (int64, error) {
	return r.client.IncrBy(r.ctx, key, delta).Result()
}
