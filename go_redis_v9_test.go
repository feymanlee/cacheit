package cacheit

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	redisv9 "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRedisV9Driver[V any](t *testing.T) *RedisDriver[V] {
	t.Helper()

	mr, err := miniredis.Run()
	require.NoError(t, err, "setup miniredis")
	t.Cleanup(mr.Close)

	opt, err := redisv9.ParseURL("redis://" + mr.Addr())
	require.NoError(t, err, "parse miniredis URL")

	client := redisv9.NewClient(opt)
	t.Cleanup(func() {
		require.NoError(t, client.Close(), "close redis v9 client")
	})

	driverName := nextDriverName("redis_v9_test")
	err = RegisterRedisV9Driver(driverName, client, "cache_prefix")
	require.NoError(t, err, "register redis v9 driver")

	driver, err := Use[V](driverName)
	require.NoError(t, err, "use redis v9 driver")

	driver = driver.WithCtx(context.Background())
	driver = driver.WithSerializer(&JSONSerializer{})
	return driver.(*RedisDriver[V])
}

func TestRedisV9Driver(t *testing.T) {
	driver := setupRedisV9Driver[string](t)

	assert.NoError(t, driver.Set("key", "value", time.Minute))

	got, err := driver.Get("key")
	assert.NoError(t, err)
	assert.Equal(t, "value", got)

	has, err := driver.Has("key")
	assert.NoError(t, err)
	assert.True(t, has)
}

func TestRedisV9ManyAndSetMany(t *testing.T) {
	driver := setupRedisV9Driver[string](t)

	assert.NoError(t, driver.SetMany([]Many[string]{
		{Key: "first", Value: "one", TTL: time.Minute},
		{Key: "second", Value: "two", TTL: NoExpirationTTL},
	}))

	got, err := driver.Many([]string{"first", "second", "missing"})
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{
		"first":  "one",
		"second": "two",
	}, got)

	ttl, err := driver.TTL("second")
	assert.NoError(t, err)
	assert.Equal(t, NoExpirationTTL, ttl)
}

func TestRedisV9AddDelFlushAndNumbers(t *testing.T) {
	driver := setupRedisV9Driver[int](t)

	assert.NoError(t, driver.Add("number", 2, time.Minute))
	assert.ErrorIs(t, driver.Add("number", 2, time.Minute), ErrCacheExisted)

	got, err := driver.Increment("number", 3)
	assert.NoError(t, err)
	assert.Equal(t, 5, got)

	got, err = driver.Decrement("number", 2)
	assert.NoError(t, err)
	assert.Equal(t, 3, got)

	assert.NoError(t, driver.Del("number"))
	_, err = driver.Get("number")
	assert.ErrorIs(t, err, ErrCacheMiss)

	assert.NoError(t, driver.Set("kept", 1, time.Minute))
	assert.NoError(t, driver.Flush())
	_, err = driver.Get("kept")
	assert.ErrorIs(t, err, ErrCacheMiss)
}
