package cacheit

import (
	"context"
	"fmt"
	"time"

	gocache "github.com/patrickmn/go-cache"
)

// GoCacheDriver go-cache driver implemented
type GoCacheDriver[V any] struct {
	baseDriver
}

func (d *GoCacheDriver[V]) Set(key string, value V, t time.Duration) error {
	d.memCache.Set(d.getCacheKey(key), value, t)
	return nil
}

func (d *GoCacheDriver[V]) SetMany(many []Many[V]) error {
	for _, item := range many {
		_ = d.Set(item.Key, item.Value, item.TTL)
	}
	return nil
}

func (d *GoCacheDriver[V]) Many(keys []string) (map[string]V, error) {
	items := make(map[string]V)
	for _, key := range keys {
		if value, found := d.memCache.Get(d.getCacheKey(key)); found {
			item, ok, err := convertCachedValue[V](value)
			if err != nil {
				return nil, fmt.Errorf("cache item type mismatch for key %q: %w", key, err)
			}
			if !ok {
				var zero V
				return nil, fmt.Errorf("cache item type mismatch for key %q: expected %T, got %T", key, zero, value)
			}
			items[key] = item
		}
	}
	return items, nil
}

func (d *GoCacheDriver[V]) DelMany(keys []string) error {
	for _, key := range keys {
		d.memCache.Delete(d.getCacheKey(key))
	}
	return nil
}

func (d *GoCacheDriver[V]) ForgetMany(keys []string) error {
	return d.DelMany(keys)
}

func (d *GoCacheDriver[V]) Add(key string, value V, t time.Duration) error {
	err := d.memCache.Add(d.getCacheKey(key), value, t)
	if err != nil {
		return ErrCacheExisted
	}
	return err
}

func (d *GoCacheDriver[V]) Forever(key string, value V) error {
	d.memCache.Set(d.getCacheKey(key), value, gocache.NoExpiration)
	return nil
}

func (d *GoCacheDriver[V]) Forget(key string) error {
	d.memCache.Delete(d.getCacheKey(key))
	return nil
}

func (d *GoCacheDriver[V]) Del(key string) error {
	return d.Forget(key)
}

func (d *GoCacheDriver[V]) Flush() error {
	if d.prefix != "" {
		keys := keyspace{prefix: d.prefix}
		for key := range d.memCache.Items() {
			if keys.hasPrefix(key) {
				d.memCache.Delete(key)
			}
		}
		return nil
	}
	d.memCache.Flush()
	return nil
}

func (d *GoCacheDriver[V]) Get(key string) (result V, err error) {
	if value, found := d.memCache.Get(d.getCacheKey(key)); !found {
		return result, ErrCacheMiss
	} else {
		var ok bool
		result, ok, err = convertCachedValue[V](value)
		if err != nil {
			return result, fmt.Errorf("cache item type mismatch: %w", err)
		}
		if !ok {
			return result, fmt.Errorf("cache item type mismatch: expected %T, got %T", result, value)
		}
		return result, nil
	}
}

func (d *GoCacheDriver[V]) Has(key string) (bool, error) {
	_, found := d.memCache.Get(d.getCacheKey(key))
	return found, nil
}

func (d *GoCacheDriver[V]) SetNumber(key string, value V, t time.Duration) error {
	cacheValue, err := numericCacheValue(value)
	if err != nil {
		return err
	}
	d.memCache.Set(d.getCacheKey(key), cacheValue, t)
	return nil
}

func (d *GoCacheDriver[V]) Increment(key string, n V) (ret V, err error) {
	var res any
	switch classifyNumber(n) {
	case signedNumber:
		res, err = d.memCache.IncrementInt64(d.getCacheKey(key), mustInt64(n))
	case unsignedNumber:
		res, err = d.memCache.IncrementUint64(d.getCacheKey(key), mustUint64(n))
	case floatNumber:
		res, err = d.memCache.IncrementFloat64(d.getCacheKey(key), mustFloat64(n))
	default:
		return ret, fmt.Errorf("invalid number type: %T", n)
	}
	if err != nil {
		return
	}
	return toAnyE[V](res)
}

func (d *GoCacheDriver[V]) Decrement(key string, n V) (ret V, err error) {
	var res any
	switch classifyNumber(n) {
	case signedNumber:
		res, err = d.memCache.DecrementInt64(d.getCacheKey(key), mustInt64(n))
	case unsignedNumber:
		res, err = d.memCache.DecrementUint64(d.getCacheKey(key), mustUint64(n))
	case floatNumber:
		res, err = d.memCache.DecrementFloat64(d.getCacheKey(key), mustFloat64(n))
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

func (d *GoCacheDriver[V]) Remember(key string, ttl time.Duration, callback func() (V, error), force bool) (result V, err error) {
	return remember[V](d, key, ttl, callback, force)
}

func (d *GoCacheDriver[V]) RememberForever(key string, callback func() (V, error), force bool) (V, error) {
	return d.Remember(key, gocache.NoExpiration, callback, force)
}

func (d *GoCacheDriver[V]) RememberMany(keys []string, ttl time.Duration, callback func(notHitKeys []string) (map[string]V, error), force bool) (map[string]V, error) {
	return rememberMany[V](d, keys, ttl, callback, force)
}

func (d *GoCacheDriver[V]) TTL(key string) (ttl time.Duration, err error) {
	items := d.memCache.Items()
	if item, found := items[d.getCacheKey(key)]; found {
		return ttlFromExpiration(key, item.Expiration, time.Now())
	}
	return ItemNotExistedTTL, fmt.Errorf("cached item %v not found", key)
}

func (d *GoCacheDriver[V]) WithCtx(ctx context.Context) Driver[V] {
	derived := *d
	derived.ctx = ctx
	return &derived
}

func (d *GoCacheDriver[V]) WithSerializer(serializer Serializer) Driver[V] {
	derived := *d
	derived.serializer = serializer
	return &derived
}
