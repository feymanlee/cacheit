package cacheit

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/samber/lo"
	"github.com/spf13/cast"
)

// RedisDriver go-redis driver implemented
type RedisDriver[V any] struct {
	baseDriver
}

func (d *RedisDriver[V]) Set(key string, value V, t time.Duration) error {
	serialize, err := d.serializer.Serialize(value)
	if err != nil {
		return err
	}

	return d.redisStore.Set(d.ctx, d.getCacheKey(key), string(serialize), t)
}

func (d *RedisDriver[V]) SetMany(many []Many[V]) error {
	if len(many) == 0 {
		return nil
	}
	items := make([]redisSetItem, 0, len(many))
	for _, m := range many {
		serialize, err := d.serializer.Serialize(m.Value)
		if err != nil {
			return err
		}
		items = append(items, redisSetItem{
			key:   d.getCacheKey(m.Key),
			value: string(serialize),
			ttl:   normalizeTTL(m.TTL),
		})
	}
	return d.redisStore.SetMany(d.ctx, items)
}

func (d *RedisDriver[V]) Many(keys []string) (map[string]V, error) {
	results := make(map[string]V)
	if len(keys) == 0 {
		return results, nil
	}
	cacheKeys := d.getCacheKeys(keys)
	result, err := d.redisStore.MGet(d.ctx, cacheKeys...)
	if err != nil {
		return nil, err
	}
	for i, r := range result {
		if r == nil {
			continue
		}
		var v V
		err = d.serializer.UnSerialize([]byte(cast.ToString(r)), &v)
		if err != nil {
			return nil, fmt.Errorf("deserialize cache item for key %q: %w", keys[i], err)
		}

		results[keys[i]] = v
	}

	return results, nil
}

func (d *RedisDriver[V]) DelMany(keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	cacheKeys := d.getCacheKeys(keys)
	return d.redisStore.Del(d.ctx, cacheKeys...)
}

func (d *RedisDriver[V]) ForgetMany(keys []string) error {
	return d.DelMany(keys)
}

func (d *RedisDriver[V]) Add(key string, value V, t time.Duration) error {
	serialize, err := d.serializer.Serialize(value)
	if err != nil {
		return err
	}
	res, err := d.redisStore.SetNX(d.ctx, d.getCacheKey(key), string(serialize), t)
	if err != nil {
		return err
	}
	if !res {
		return ErrCacheExisted
	}
	return nil
}

func (d *RedisDriver[V]) Forever(key string, value V) error {
	serialize, err := d.serializer.Serialize(value)
	if err != nil {
		return err
	}
	return d.redisStore.Set(d.ctx, d.getCacheKey(key), string(serialize), 0)
}

func (d *RedisDriver[V]) Forget(key string) error {
	return d.redisStore.Del(d.ctx, d.getCacheKey(key))
}

func (d *RedisDriver[V]) Del(key string) error {
	return d.Forget(key)
}

func (d *RedisDriver[V]) Flush() error {
	if d.prefix != "" {
		var cursor uint64
		pattern := d.prefix + ":*"
		for {
			keys, nextCursor, err := d.redisStore.Scan(d.ctx, cursor, pattern, 0)
			if err != nil {
				return err
			}
			if len(keys) > 0 {
				if err := d.redisStore.Del(d.ctx, keys...); err != nil {
					return err
				}
			}
			if nextCursor == 0 {
				return nil
			}
			cursor = nextCursor
		}
	}
	return d.redisStore.FlushDB(d.ctx)
}

func (d *RedisDriver[V]) Get(key string) (V, error) {
	var result V
	if value, err := d.redisStore.Get(d.ctx, d.getCacheKey(key)); err != nil {
		if d.redisStore.IsNil(err) {
			return result, ErrCacheMiss
		}
		return result, err
	} else {
		err = d.serializer.UnSerialize([]byte(value), &result)
		return result, err
	}
}

func (d *RedisDriver[V]) Has(key string) (bool, error) {
	result, err := d.redisStore.Exists(d.ctx, d.getCacheKey(key))
	if err != nil {
		return false, err
	}
	return result > 0, err
}

func (d *RedisDriver[V]) SetNumber(key string, value V, t time.Duration) error {
	if !isNumeric(value) {
		return fmt.Errorf("the value for %v is not a number", value)
	}
	return d.redisStore.Set(d.ctx, d.getCacheKey(key), value, t)
}

func (d *RedisDriver[V]) Increment(key string, n V) (ret V, err error) {
	var res any
	switch reflect.TypeOf(n).Name() {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		res, err = d.redisStore.IncrBy(d.ctx, d.getCacheKey(key), cast.ToInt64(n))
	case "float32", "float64":
		res, err = d.redisStore.IncrByFloat(d.ctx, d.getCacheKey(key), cast.ToFloat64(n))
	default:
		var res V
		return res, fmt.Errorf("the value for %v is not a number", n)
	}
	if err != nil {
		return
	}
	ret, err = toAnyE[V](res)
	return
}

func (d *RedisDriver[V]) Decrement(key string, n V) (ret V, err error) {
	var res any
	switch reflect.TypeOf(n).Name() {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		res, err = d.redisStore.DecrBy(d.ctx, d.getCacheKey(key), cast.ToInt64(n))
	case "float32", "float64":
		res, err = d.redisStore.IncrByFloat(d.ctx, d.getCacheKey(key), 0-cast.ToFloat64(n))
	default:
		var res V
		return res, fmt.Errorf("the value for %v is not a number", n)
	}
	if err != nil {
		return
	}
	ret, err = toAnyE[V](res)
	return
}

func (d *RedisDriver[V]) Remember(key string, ttl time.Duration, callback func() (V, error), force bool) (result V, err error) {
	if !force {
		if result, err = d.Get(key); err == nil {
			return
		}
	}
	if result, err = callback(); err != nil {
		return
	}
	err = d.Set(key, result, ttl)
	return
}

func (d *RedisDriver[V]) RememberForever(key string, callback func() (V, error), force bool) (V, error) {
	return d.Remember(key, 0, callback, force)
}

func (d *RedisDriver[V]) RememberMany(keys []string, ttl time.Duration, callback func(notHitKeys []string) (map[string]V, error), force bool) (map[string]V, error) {
	var (
		notHitKeys []string
		err        error
	)
	many := make(map[string]V)
	if !force {
		many, err = d.Many(keys)
		if err != nil {
			return nil, err
		}
		notHitKeys = lo.Without(keys, lo.Keys(many)...)
		if len(notHitKeys) == 0 {
			return many, nil
		}
	} else {
		notHitKeys = keys
	}
	notCacheItems, err := callback(notHitKeys)
	if err != nil {
		return nil, err
	}
	var needCacheItems []Many[V]
	for s, v := range notCacheItems {
		needCacheItems = append(needCacheItems, Many[V]{
			Key:   s,
			Value: v,
			TTL:   ttl,
		})
	}
	err = d.SetMany(needCacheItems)
	if err != nil {
		return nil, err
	}
	return lo.Assign(many, notCacheItems), nil
}

func (d *RedisDriver[V]) TTL(key string) (ttl time.Duration, err error) {
	return d.redisStore.TTL(d.ctx, d.getCacheKey(key))
}

func (d *RedisDriver[V]) WithCtx(ctx context.Context) Driver[V] {
	derived := *d
	derived.ctx = ctx
	return &derived
}

func (d *RedisDriver[V]) WithSerializer(serializer Serializer) Driver[V] {
	derived := *d
	derived.serializer = serializer
	return &derived
}

func normalizeTTL(ttl time.Duration) time.Duration {
	if ttl == NoExpirationTTL {
		return 0
	}
	return ttl
}
