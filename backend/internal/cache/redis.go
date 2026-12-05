package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker/v2"
)

type RedisCache struct {
	client  *redis.Client
	cbGet   *gobreaker.CircuitBreaker[[]byte]
	cbSet   *gobreaker.CircuitBreaker[struct{}]
	cbSetNx *gobreaker.CircuitBreaker[bool]
}

func NewRedisCache(c *redis.Client) *RedisCache {
	return &RedisCache{
		client:  c,
		cbGet:   gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{}),
		cbSet:   gobreaker.NewCircuitBreaker[struct{}](gobreaker.Settings{}),
		cbSetNx: gobreaker.NewCircuitBreaker[bool](gobreaker.Settings{}),
	}
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := r.cbGet.Execute(func() ([]byte, error) {
		return r.client.Get(ctx, key).Bytes()
	})

	if errors.Is(err, redis.Nil) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return data, nil
}

func (r *RedisCache) SetNx(ctx context.Context, key string, data []byte, ttl time.Duration) (bool, error) {
	ok, err := r.cbSetNx.Execute(func() (bool, error) {
		return r.client.SetNX(ctx, key, data, ttl).Result()
	})

	if err != nil {
		return false, err
	}

	return ok, nil
}

func (r *RedisCache) Set(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	_, err := r.cbSet.Execute(func() (struct{}, error) {
		return struct{}{}, r.client.Set(ctx, key, data, ttl).Err()
	})

	if err != nil {
		return err
	}

	return nil
}
