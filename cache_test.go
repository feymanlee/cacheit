package cacheit

import (
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-redis/redis/v8"
	gocache "github.com/patrickmn/go-cache"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRegisterRedisDriver tests the RegisterRedisDriver function
func TestRegisterRedisDriver(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	redisClient := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		require.NoError(t, redisClient.Close())
	})

	driverName := nextDriverName("redis_register")
	err = RegisterRedisDriver(driverName, redisClient, "cache_prefix")
	assert.NoError(t, err)

	err = RegisterRedisDriver(driverName, redisClient, "cache_prefix")
	assert.Error(t, err)
}

// TestRegisterGoCacheDriver tests the RegisterGoCacheDriver function
func TestRegisterGoCacheDriver(t *testing.T) {
	memCache := gocache.New(5*time.Minute, 10*time.Minute)
	driverName := nextDriverName("memory_register")
	err := RegisterGoCacheDriver(driverName, memCache, "cache_prefix")
	assert.NoError(t, err)

	err = RegisterGoCacheDriver(driverName, memCache, "cache_prefix")
	assert.Error(t, err)
}

// TestUse tests the Use function
func TestUse(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	redisClient := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		require.NoError(t, redisClient.Close())
	})

	redisDriverName := nextDriverName("redis_use")
	require.NoError(t, RegisterRedisDriver(redisDriverName, redisClient, "cache_prefix"))

	memCache := gocache.New(5*time.Minute, 10*time.Minute)
	memoryDriverName := nextDriverName("memory_use")
	require.NoError(t, RegisterGoCacheDriver(memoryDriverName, memCache, "cache_prefix"))

	d, err := Use[string](redisDriverName)
	assert.NoError(t, err)
	assert.NotNil(t, d)

	d, err = Use[string](memoryDriverName)
	assert.NoError(t, err)
	assert.NotNil(t, d)

	d, err = Use[string]("non_existing_driver")
	assert.Nil(t, d)
	assert.Error(t, err)
}

// TestUseDefault tests the UseDefault function
func TestUseDefault(t *testing.T) {
	driver := setupGoCacheDriverWithPrefix[string](t, "default_prefix")
	driverName := nextDriverName("default_driver")
	require.NoError(t, RegisterGoCacheDriver(driverName, driver.memCache, "default_prefix"))
	SetDefault(driverName)
	t.Cleanup(UnSetDefault)

	d := UseDefault[string]()
	assert.NotNil(t, d)
	assert.Panics(t, func() {
		UnSetDefault()
		_ = UseDefault[string]()
	}, "The function should panic when the default driver is not set")
}

func testCache[V any](t *testing.T, driver Driver[V], key string, value V) {
	duration := time.Second * 2
	var err error
	t.Run("add", func(t *testing.T) {
		err = driver.Add(key, value, duration)
		assert.NoError(t, err)

		err = driver.Add(key, value, duration)
		assert.ErrorIs(t, err, ErrCacheExisted)

		ttl, err := driver.TTL(key)
		assert.NoError(t, err)
		assert.True(t, ttl != 0)
		assert.LessOrEqual(t, ttl, duration)

		result, err := driver.Get(key)
		assert.NoError(t, err)
		assert.Equal(t, value, result)
		err = driver.Flush()
		assert.NoError(t, err)
	})
	t.Run("set and get and has", func(t *testing.T) {
		err = driver.Set(key, value, duration)
		assert.NoError(t, err)

		err = driver.Set(key, value, duration)
		assert.NoError(t, err)
		has, err := driver.Has(key)
		assert.NoError(t, err)
		assert.True(t, has)

		result, err := driver.Get(key)
		assert.NoError(t, err)
		assert.Equal(t, value, result)
		err = driver.Flush()
		assert.NoError(t, err)

		has, err = driver.Has(key)
		assert.NoError(t, err)
		assert.True(t, !has)
	})
	t.Run("remember", func(t *testing.T) {
		result, err := driver.Remember(key, duration, func() (V, error) {
			return value, nil
		}, false)
		assert.NoError(t, err)
		assert.Equal(t, value, result)
		err = driver.Flush()
		assert.NoError(t, err)
	})
	t.Run("remember forever", func(t *testing.T) {
		result, err := driver.RememberForever(key, func() (V, error) {
			return value, nil
		}, false)
		assert.NoError(t, err)
		assert.Equal(t, value, result)

		ttl, err := driver.TTL(key)
		assert.NoError(t, err)
		assert.Equal(t, NoExpirationTTL, ttl)

		err = driver.Flush()
		assert.NoError(t, err)
	})
	t.Run("forever", func(t *testing.T) {
		err = driver.Forever(key, value)
		assert.NoError(t, err)

		result, err := driver.Get(key)
		assert.NoError(t, err)
		assert.Equal(t, result, value)

		ttl, err := driver.TTL(key)
		assert.NoError(t, err)
		assert.Equal(t, NoExpirationTTL, ttl)

		err = driver.Flush()
		assert.NoError(t, err)
	})
	t.Run("forget", func(t *testing.T) {
		err = driver.Forever(key, value)
		assert.NoError(t, err)

		err = driver.Forget(key)
		assert.NoError(t, err)

		result, err := driver.Get(key)
		assert.Zerof(t, result, "")
		assert.ErrorIs(t, err, ErrCacheMiss)

		ttl, _ := driver.TTL(key)
		assert.Equal(t, ItemNotExistedTTL, ttl)

		has, _ := driver.Has(key)
		assert.True(t, !has)
	})
	t.Run("del", func(t *testing.T) {
		err = driver.Forever(key, value)
		assert.NoError(t, err)

		err = driver.Del(key)
		assert.NoError(t, err)

		result, err := driver.Get(key)
		assert.Zerof(t, result, "")
		assert.ErrorIs(t, err, ErrCacheMiss)

		ttl, _ := driver.TTL(key)
		assert.Equal(t, ItemNotExistedTTL, ttl)

		has, _ := driver.Has(key)
		assert.True(t, !has)
	})

	t.Run("ttl", func(t *testing.T) {
		err = driver.Forever(key, value)
		assert.NoError(t, err)

		err = driver.Del(key)
		assert.NoError(t, err)

		result, err := driver.Get(key)
		assert.Zerof(t, result, "")
		assert.ErrorIs(t, err, ErrCacheMiss)

		ttl, _ := driver.TTL(key)
		assert.Equal(t, ItemNotExistedTTL, ttl)

		has, _ := driver.Has(key)
		assert.True(t, !has)
	})

	t.Run("many and set many", func(t *testing.T) {
		expected := make(map[string]V)
		var items []Many[V]
		itemsCount := 10
		kes := make([]string, 0, itemsCount)
		for i := 0; i < itemsCount; i++ {
			k := key + cast.ToString(i)
			expected[k] = value
			kes = append(kes, k)
			items = append(items, Many[V]{
				Key:   k,
				Value: value,
				TTL:   duration,
			})
		}
		err = driver.SetMany(items)
		assert.NoError(t, err)

		result, err := driver.Many(kes)
		assert.NoError(t, err)
		assert.Equal(t, expected, result)

		ttl, err := driver.TTL(kes[3])
		assert.NoError(t, err)
		assert.True(t, ttl != 0)
		assert.LessOrEqual(t, ttl, duration)

		has, _ := driver.Has(key)
		assert.True(t, !has)
	})
	t.Run("many and remember many", func(t *testing.T) {
		expected := make(map[string]V)
		itemsCount := 10
		keys := make([]string, 0, itemsCount)
		for i := 0; i < itemsCount; i++ {
			k := fmt.Sprintf("%s:%d", key, i)
			expected[k] = value
			keys = append(keys, k)
		}
		result1, err := driver.RememberMany(keys, time.Second, func(notHitKeys []string) (map[string]V, error) {
			var ret = make(map[string]V)
			for _, notHitKey := range notHitKeys {
				ret[notHitKey] = value
			}
			return ret, nil
		}, true)
		assert.NoError(t, err)
		assert.Equal(t, expected, result1)

		assert.NoError(t, driver.DelMany(keys))
		result5, err := driver.Many(keys)
		assert.NoError(t, err)
		assert.Empty(t, result5)

		result2, err := driver.RememberMany(keys, time.Second, func(notHitKeys []string) (map[string]V, error) {
			var ret = make(map[string]V)
			for _, notHitKey := range notHitKeys {
				ret[notHitKey] = value
			}
			return ret, nil
		}, false)
		assert.NoError(t, err)
		assert.Equal(t, expected, result2)

		result3, err := driver.Many(keys)
		assert.NoError(t, err)
		assert.Equal(t, expected, result3)

		ttl, err := driver.TTL(keys[3])
		assert.NoError(t, err)
		assert.True(t, ttl != 0)
		assert.LessOrEqual(t, ttl, duration)

		has, _ := driver.Has(key)
		assert.True(t, !has)
	})
}

func testNumberCache[V any](t *testing.T, driver Driver[V], key string, value V) {
	duration := time.Second * 10
	var err error
	t.Run("set number", func(t *testing.T) {
		if isNumeric(value) {
			err = driver.SetNumber(key, value, duration)
			assert.NoError(t, err)

			_, err = driver.Increment(key, value)
			assert.NoError(t, err)

			value2, err := driver.Decrement(key, value)
			assert.NoError(t, err)
			assert.Equal(t, value, value2)

			err = driver.Flush()
			assert.NoError(t, err)
		} else {
			err = driver.SetNumber(key, value, duration)
			assert.Error(t, err)

			_, err = driver.Increment(key, value)
			assert.Error(t, err)

			_, err = driver.Decrement(key, value)
			assert.Error(t, err)
		}
	})
}
