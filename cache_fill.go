package cacheit

import "time"

type cacheFillBackend[V any] interface {
	Get(key string) (V, error)
	Set(key string, value V, ttl time.Duration) error
	Many(keys []string) (map[string]V, error)
	SetMany(many []Many[V]) error
}

func remember[V any](store cacheFillBackend[V], key string, ttl time.Duration, callback func() (V, error), force bool) (result V, err error) {
	if !force {
		if result, err = store.Get(key); err == nil {
			return result, nil
		}
	}
	if result, err = callback(); err != nil {
		return result, err
	}
	err = store.Set(key, result, ttl)
	return result, err
}

func rememberMany[V any](store cacheFillBackend[V], keys []string, ttl time.Duration, callback func(notHitKeys []string) (map[string]V, error), force bool) (map[string]V, error) {
	many := make(map[string]V)
	notHitKeys := keys
	if !force {
		var err error
		many, err = store.Many(keys)
		if err != nil {
			return nil, err
		}
		notHitKeys = missingKeys(keys, many)
		if len(notHitKeys) == 0 {
			return many, nil
		}
	}

	notCacheItems, err := callback(notHitKeys)
	if err != nil {
		return nil, err
	}

	needCacheItems := make([]Many[V], 0, len(notCacheItems))
	for key, value := range notCacheItems {
		needCacheItems = append(needCacheItems, Many[V]{
			Key:   key,
			Value: value,
			TTL:   ttl,
		})
	}
	if err := store.SetMany(needCacheItems); err != nil {
		return nil, err
	}
	for key, value := range notCacheItems {
		many[key] = value
	}
	return many, nil
}

func missingKeys[V any](keys []string, found map[string]V) []string {
	notHitKeys := make([]string, 0, len(keys))
	for _, key := range keys {
		if _, ok := found[key]; !ok {
			notHitKeys = append(notHitKeys, key)
		}
	}
	return notHitKeys
}
