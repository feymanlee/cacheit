package cacheit

import (
	"fmt"
	"strings"
	"time"
)

type keyspace struct {
	prefix string
}

func (k keyspace) cacheKey(key string) string {
	if k.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", k.prefix, key)
}

func (k keyspace) cacheKeys(keys []string) []string {
	cacheKeys := make([]string, 0, len(keys))
	for _, key := range keys {
		cacheKeys = append(cacheKeys, k.cacheKey(key))
	}
	return cacheKeys
}

func (k keyspace) hasPrefix(key string) bool {
	if k.prefix == "" {
		return true
	}
	return strings.HasPrefix(key, k.prefix+":")
}

func (k keyspace) redisScanPattern() string {
	if k.prefix == "" {
		return ""
	}
	return k.prefix + ":*"
}

func normalizeTTL(ttl time.Duration) time.Duration {
	if ttl == NoExpirationTTL {
		return 0
	}
	return ttl
}

func ttlFromExpiration(key string, expiration int64, now time.Time) (time.Duration, error) {
	if expiration == 0 {
		return NoExpirationTTL, nil
	}
	expirationTime := time.Unix(0, expiration)
	if expirationTime.Before(now) {
		return ItemNotExistedTTL, fmt.Errorf("cached item %v expired", key)
	}
	return expirationTime.Sub(now), nil
}
