// internal/repository/redis_repository.go
package repository

import "time"

type RedisStateRepository interface {
	Get(key string) (interface{}, error)
	Set(key string, value interface{}, ttl time.Duration) error
	Incr(key string, delta int64) (int64, error)
}
