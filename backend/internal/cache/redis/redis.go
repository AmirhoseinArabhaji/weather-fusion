// Package redis provides a Redis-backed implementation of cache.Cache.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/internal/config"
)

// client wraps go-redis to satisfy the cache.Cache interface.
type client struct {
	rdb *goredis.Client
}

// NewClient creates and validates a Redis connection.
func NewClient(cfg *config.Config) (cache.Cache, error) {
	rdb := goredis.NewClient(&goredis.Options{
		Addr:     cfg.RedisAddr(),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &client{rdb: rdb}, nil
}

func (c *client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

func (c *client) Get(ctx context.Context, key string) (string, error) {
	val, err := c.rdb.Get(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		return "", cache.ErrCacheMiss
	}
	return val, err
}

func (c *client) Delete(ctx context.Context, keys ...string) error {
	return c.rdb.Del(ctx, keys...).Err()
}

func (c *client) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.rdb.Exists(ctx, key).Result()
	return n > 0, err
}

func (c *client) FlushAll(ctx context.Context) error {
	return c.rdb.FlushAll(ctx).Err()
}

var incrScript = goredis.NewScript(`
local v = redis.call('INCR', KEYS[1])
if v == 1 then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return v
`)

func (c *client) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	return incrScript.Run(ctx, c.rdb, []string{key}, int64(ttl.Seconds())).Int64()
}

func (c *client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

var allowLocationScript = goredis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then
  return {1, 0, 0}
end
local limit = tonumber(ARGV[1])
local current = tonumber(redis.call('GET', KEYS[2]) or '0')
if current >= limit then
  local ttl = redis.call('TTL', KEYS[2])
  if ttl < 0 then ttl = tonumber(ARGV[2]) end
  return {0, 0, ttl}
end
local total = redis.call('INCR', KEYS[2])
if total == 1 then
  redis.call('EXPIRE', KEYS[2], ARGV[2])
end
redis.call('SET', KEYS[1], '1', 'EX', ARGV[2])
return {1, 1, 0}
`)

func locationKeys(clientID, locationID string) (markerKey, totalKey string) {
	return fmt.Sprintf("ratelimit:newloc:%s:loc:%s", clientID, locationID),
		fmt.Sprintf("ratelimit:newloc:%s:total", clientID)
}

func (c *client) AllowLocationAdd(ctx context.Context, clientID, locationID string, limit int, window time.Duration) (cache.RateLimitDecision, error) {
	markerKey, totalKey := locationKeys(clientID, locationID)
	res, err := allowLocationScript.Run(ctx, c.rdb, []string{markerKey, totalKey}, limit, int64(window.Seconds())).Slice()
	if err != nil {
		return cache.RateLimitDecision{}, err
	}
	if len(res) < 3 {
		return cache.RateLimitDecision{}, fmt.Errorf("unexpected rate-limit script result")
	}
	allowed, _ := res[0].(int64)
	counted, _ := res[1].(int64)
	retryAfter, _ := res[2].(int64)
	return cache.RateLimitDecision{
		Allowed:    allowed == 1,
		Counted:    counted == 1,
		RetryAfter: time.Duration(retryAfter) * time.Second,
	}, nil
}

var releaseLocationScript = goredis.NewScript(`
if redis.call('DEL', KEYS[1]) == 1 then
  local current = tonumber(redis.call('GET', KEYS[2]) or '0')
  if current > 0 then
    redis.call('DECR', KEYS[2])
  end
end
return 1
`)

func (c *client) ReleaseLocationAdd(ctx context.Context, clientID, locationID string) error {
	markerKey, totalKey := locationKeys(clientID, locationID)
	return releaseLocationScript.Run(ctx, c.rdb, []string{markerKey, totalKey}).Err()
}

func (c *client) Close() error {
	return c.rdb.Close()
}
