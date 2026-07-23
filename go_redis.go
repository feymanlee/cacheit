package cacheit

import (
	"context"
	"fmt"
	"time"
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
		if !r.found {
			continue
		}
		var v V
		err = d.serializer.UnSerialize([]byte(r.value), &v)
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
	return d.redisStore.Delete(d.ctx, cacheKeys...)
}

func (d *RedisDriver[V]) ForgetMany(keys []string) error {
	return d.DelMany(keys)
}

func (d *RedisDriver[V]) Add(key string, value V, t time.Duration) error {
	serialize, err := d.serializer.Serialize(value)
	if err != nil {
		return err
	}
	res, err := d.redisStore.Add(d.ctx, d.getCacheKey(key), string(serialize), t)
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
	return d.redisStore.Delete(d.ctx, d.getCacheKey(key))
}

func (d *RedisDriver[V]) Del(key string) error {
	return d.Forget(key)
}

func (d *RedisDriver[V]) Flush() error {
	return d.redisStore.Flush(d.ctx, d.prefix)
}

func (d *RedisDriver[V]) Get(key string) (V, error) {
	var result V
	value, err := d.redisStore.Get(d.ctx, d.getCacheKey(key))
	if err != nil {
		return result, err
	}
	if !value.found {
		return result, ErrCacheMiss
	}
	err = d.serializer.UnSerialize([]byte(value.value), &result)
	return result, err
}

func (d *RedisDriver[V]) Has(key string) (bool, error) {
	return d.redisStore.Has(d.ctx, d.getCacheKey(key))
}

func (d *RedisDriver[V]) SetNumber(key string, value V, t time.Duration) error {
	cacheValue, err := numericCacheValue(value)
	if err != nil {
		return err
	}
	return d.redisStore.Set(d.ctx, d.getCacheKey(key), cacheValue, t)
}

func (d *RedisDriver[V]) Increment(key string, n V) (ret V, err error) {
	kind := classifyNumber(n)
	if kind == notNumber {
		var res V
		return res, fmt.Errorf("the value for %v is not a number", n)
	}
	res, err := d.redisStore.Increment(d.ctx, d.getCacheKey(key), n, kind)
	if err != nil {
		return
	}
	ret, err = toAnyE[V](res)
	return
}

func (d *RedisDriver[V]) Decrement(key string, n V) (ret V, err error) {
	kind := classifyNumber(n)
	if kind == notNumber {
		var res V
		return res, fmt.Errorf("the value for %v is not a number", n)
	}
	res, err := d.redisStore.Decrement(d.ctx, d.getCacheKey(key), n, kind)
	if err != nil {
		return
	}
	ret, err = toAnyE[V](res)
	return
}

func (d *RedisDriver[V]) Remember(key string, ttl time.Duration, callback func() (V, error), force bool) (result V, err error) {
	return remember[V](d, key, ttl, callback, force)
}

func (d *RedisDriver[V]) RememberForever(key string, callback func() (V, error), force bool) (V, error) {
	return d.Remember(key, 0, callback, force)
}

func (d *RedisDriver[V]) RememberMany(keys []string, ttl time.Duration, callback func(notHitKeys []string) (map[string]V, error), force bool) (map[string]V, error) {
	return rememberMany[V](d, keys, ttl, callback, force)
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
