package cacheit

import (
	redisv8 "github.com/go-redis/redis/v8"
	gocache "github.com/patrickmn/go-cache"
	redisv9 "github.com/redis/go-redis/v9"
)

type OptionFunc func(driver *baseDriver) error

// withPrefix  set a cache prefix
func withPrefix(prefix string) OptionFunc {
	return func(driver *baseDriver) error {
		driver.prefix = prefix
		return nil
	}
}

// withRedisClient set a redis client
func withRedisClient(redis *redisv8.Client) OptionFunc {
	return func(driver *baseDriver) error {
		driver.redisStore = newRedisV8Store(redis)
		return nil
	}
}

// withRedisV9Client set a redis v9 client
func withRedisV9Client(redis *redisv9.Client) OptionFunc {
	return func(driver *baseDriver) error {
		driver.redisStore = newRedisV9Store(redis)
		return nil
	}
}

// withMemCache with a go-cache client
func withMemCache(memCache *gocache.Cache) OptionFunc {
	return func(driver *baseDriver) error {
		driver.memCache = memCache
		return nil
	}
}
