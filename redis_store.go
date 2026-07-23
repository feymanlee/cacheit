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

type redisValue struct {
	value string
	found bool
}

type redisStore interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	SetMany(ctx context.Context, items []redisSetItem) error
	Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error)
	Get(ctx context.Context, key string) (redisValue, error)
	MGet(ctx context.Context, keys ...string) ([]redisValue, error)
	Delete(ctx context.Context, keys ...string) error
	Has(ctx context.Context, key string) (bool, error)
	Flush(ctx context.Context, prefix string) error
	TTL(ctx context.Context, key string) (time.Duration, error)
	Increment(ctx context.Context, key string, value any, kind numberKind) (any, error)
	Decrement(ctx context.Context, key string, value any, kind numberKind) (any, error)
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

func (s redisV8Store) Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, key, value, ttl).Result()
}

func (s redisV8Store) Get(ctx context.Context, key string) (redisValue, error) {
	value, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redisv8.Nil) {
		return redisValue{}, nil
	}
	return redisValue{value: value, found: true}, err
}

func (s redisV8Store) MGet(ctx context.Context, keys ...string) ([]redisValue, error) {
	values, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	results := make([]redisValue, len(values))
	for i, value := range values {
		if value != nil {
			results[i] = redisValue{value: value.(string), found: true}
		}
	}
	return results, nil
}

func (s redisV8Store) Delete(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

func (s redisV8Store) Has(ctx context.Context, key string) (bool, error) {
	result, err := s.client.Exists(ctx, key).Result()
	return result > 0, err
}

func (s redisV8Store) Flush(ctx context.Context, prefix string) error {
	keys := keyspace{prefix: prefix}
	if prefix == "" {
		return s.client.FlushDB(ctx).Err()
	}
	var cursor uint64
	for {
		matches, nextCursor, err := s.client.Scan(ctx, cursor, keys.redisScanPattern(), 0).Result()
		if err != nil {
			return err
		}
		if len(matches) > 0 {
			if err := s.client.Del(ctx, matches...).Err(); err != nil {
				return err
			}
		}
		if nextCursor == 0 {
			return nil
		}
		cursor = nextCursor
	}
}

func (s redisV8Store) TTL(ctx context.Context, key string) (time.Duration, error) {
	return s.client.TTL(ctx, key).Result()
}

func (s redisV8Store) Increment(ctx context.Context, key string, value any, kind numberKind) (any, error) {
	switch kind {
	case signedNumber, unsignedNumber:
		return s.client.IncrBy(ctx, key, mustInt64(value)).Result()
	case floatNumber:
		return s.client.IncrByFloat(ctx, key, mustFloat64(value)).Result()
	default:
		return nil, errors.New("value is not a number")
	}
}

func (s redisV8Store) Decrement(ctx context.Context, key string, value any, kind numberKind) (any, error) {
	switch kind {
	case signedNumber, unsignedNumber:
		return s.client.DecrBy(ctx, key, mustInt64(value)).Result()
	case floatNumber:
		return s.client.IncrByFloat(ctx, key, 0-mustFloat64(value)).Result()
	default:
		return nil, errors.New("value is not a number")
	}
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

func (s redisV9Store) Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, key, value, ttl).Result()
}

func (s redisV9Store) Get(ctx context.Context, key string) (redisValue, error) {
	value, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redisv9.Nil) {
		return redisValue{}, nil
	}
	return redisValue{value: value, found: true}, err
}

func (s redisV9Store) MGet(ctx context.Context, keys ...string) ([]redisValue, error) {
	values, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	results := make([]redisValue, len(values))
	for i, value := range values {
		if value != nil {
			results[i] = redisValue{value: value.(string), found: true}
		}
	}
	return results, nil
}

func (s redisV9Store) Delete(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

func (s redisV9Store) Has(ctx context.Context, key string) (bool, error) {
	result, err := s.client.Exists(ctx, key).Result()
	return result > 0, err
}

func (s redisV9Store) Flush(ctx context.Context, prefix string) error {
	keys := keyspace{prefix: prefix}
	if prefix == "" {
		return s.client.FlushDB(ctx).Err()
	}
	var cursor uint64
	for {
		matches, nextCursor, err := s.client.Scan(ctx, cursor, keys.redisScanPattern(), 0).Result()
		if err != nil {
			return err
		}
		if len(matches) > 0 {
			if err := s.client.Del(ctx, matches...).Err(); err != nil {
				return err
			}
		}
		if nextCursor == 0 {
			return nil
		}
		cursor = nextCursor
	}
}

func (s redisV9Store) TTL(ctx context.Context, key string) (time.Duration, error) {
	return s.client.TTL(ctx, key).Result()
}

func (s redisV9Store) Increment(ctx context.Context, key string, value any, kind numberKind) (any, error) {
	switch kind {
	case signedNumber, unsignedNumber:
		return s.client.IncrBy(ctx, key, mustInt64(value)).Result()
	case floatNumber:
		return s.client.IncrByFloat(ctx, key, mustFloat64(value)).Result()
	default:
		return nil, errors.New("value is not a number")
	}
}

func (s redisV9Store) Decrement(ctx context.Context, key string, value any, kind numberKind) (any, error) {
	switch kind {
	case signedNumber, unsignedNumber:
		return s.client.DecrBy(ctx, key, mustInt64(value)).Result()
	case floatNumber:
		return s.client.IncrByFloat(ctx, key, 0-mustFloat64(value)).Result()
	default:
		return nil, errors.New("value is not a number")
	}
}
