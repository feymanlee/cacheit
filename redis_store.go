package cacheit

import (
	"context"
	"errors"
	"time"

	redisv8 "github.com/go-redis/redis/v8"
	redisv9 "github.com/redis/go-redis/v9"
)

type redisSetItem struct {
	key   string
	value any
	ttl   time.Duration
}

type redisStore interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	SetMany(ctx context.Context, items []redisSetItem) error
	SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error)
	Get(ctx context.Context, key string) (string, error)
	MGet(ctx context.Context, keys ...string) ([]any, error)
	Del(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, key string) (int64, error)
	Scan(ctx context.Context, cursor uint64, pattern string, count int64) ([]string, uint64, error)
	FlushDB(ctx context.Context) error
	TTL(ctx context.Context, key string) (time.Duration, error)
	IncrBy(ctx context.Context, key string, value int64) (int64, error)
	DecrBy(ctx context.Context, key string, value int64) (int64, error)
	IncrByFloat(ctx context.Context, key string, value float64) (float64, error)
	IsNil(error) bool
}

type redisV8Store struct {
	client *redisv8.Client
}

func newRedisV8Store(client *redisv8.Client) redisStore {
	return redisV8Store{client: client}
}

func (s redisV8Store) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s redisV8Store) SetMany(ctx context.Context, items []redisSetItem) error {
	pipeline := s.client.Pipeline()
	defer pipeline.Close()
	for _, item := range items {
		pipeline.Set(ctx, item.key, item.value, item.ttl)
	}
	_, err := pipeline.Exec(ctx)
	return err
}

func (s redisV8Store) SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, key, value, ttl).Result()
}

func (s redisV8Store) Get(ctx context.Context, key string) (string, error) {
	return s.client.Get(ctx, key).Result()
}

func (s redisV8Store) MGet(ctx context.Context, keys ...string) ([]any, error) {
	return s.client.MGet(ctx, keys...).Result()
}

func (s redisV8Store) Del(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

func (s redisV8Store) Exists(ctx context.Context, key string) (int64, error) {
	return s.client.Exists(ctx, key).Result()
}

func (s redisV8Store) Scan(ctx context.Context, cursor uint64, pattern string, count int64) ([]string, uint64, error) {
	return s.client.Scan(ctx, cursor, pattern, count).Result()
}

func (s redisV8Store) FlushDB(ctx context.Context) error {
	return s.client.FlushDB(ctx).Err()
}

func (s redisV8Store) TTL(ctx context.Context, key string) (time.Duration, error) {
	return s.client.TTL(ctx, key).Result()
}

func (s redisV8Store) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return s.client.IncrBy(ctx, key, value).Result()
}

func (s redisV8Store) DecrBy(ctx context.Context, key string, value int64) (int64, error) {
	return s.client.DecrBy(ctx, key, value).Result()
}

func (s redisV8Store) IncrByFloat(ctx context.Context, key string, value float64) (float64, error) {
	return s.client.IncrByFloat(ctx, key, value).Result()
}

func (s redisV8Store) IsNil(err error) bool {
	return errors.Is(err, redisv8.Nil)
}

type redisV9Store struct {
	client *redisv9.Client
}

func newRedisV9Store(client *redisv9.Client) redisStore {
	return redisV9Store{client: client}
}

func (s redisV9Store) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s redisV9Store) SetMany(ctx context.Context, items []redisSetItem) error {
	pipeline := s.client.Pipeline()
	for _, item := range items {
		pipeline.Set(ctx, item.key, item.value, item.ttl)
	}
	_, err := pipeline.Exec(ctx)
	return err
}

func (s redisV9Store) SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, key, value, ttl).Result()
}

func (s redisV9Store) Get(ctx context.Context, key string) (string, error) {
	return s.client.Get(ctx, key).Result()
}

func (s redisV9Store) MGet(ctx context.Context, keys ...string) ([]any, error) {
	return s.client.MGet(ctx, keys...).Result()
}

func (s redisV9Store) Del(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

func (s redisV9Store) Exists(ctx context.Context, key string) (int64, error) {
	return s.client.Exists(ctx, key).Result()
}

func (s redisV9Store) Scan(ctx context.Context, cursor uint64, pattern string, count int64) ([]string, uint64, error) {
	return s.client.Scan(ctx, cursor, pattern, count).Result()
}

func (s redisV9Store) FlushDB(ctx context.Context) error {
	return s.client.FlushDB(ctx).Err()
}

func (s redisV9Store) TTL(ctx context.Context, key string) (time.Duration, error) {
	return s.client.TTL(ctx, key).Result()
}

func (s redisV9Store) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return s.client.IncrBy(ctx, key, value).Result()
}

func (s redisV9Store) DecrBy(ctx context.Context, key string, value int64) (int64, error) {
	return s.client.DecrBy(ctx, key, value).Result()
}

func (s redisV9Store) IncrByFloat(ctx context.Context, key string, value float64) (float64, error) {
	return s.client.IncrByFloat(ctx, key, value).Result()
}

func (s redisV9Store) IsNil(err error) bool {
	return errors.Is(err, redisv9.Nil)
}
