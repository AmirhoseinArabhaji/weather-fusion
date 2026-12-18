// Package memory provides a concurrency-safe in-memory implementation of
// cache.Cache for tests and local fallbacks.
package memory

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"
	"time"

	"github.com/amirhosein/weather-fusion/internal/cache"
)

type entry struct {
	value   string
	expires time.Time
}

type Cache struct {
	mu      sync.Mutex
	entries map[string]entry
}

// New creates an empty in-memory cache.
func New() *Cache {
	return &Cache{entries: map[string]entry{}}
}

func (c *Cache) getLocked(key string, now time.Time) (entry, bool) {
	e, ok := c.entries[key]
	if !ok {
		return entry{}, false
	}
	if !e.expires.IsZero() && now.After(e.expires) {
		delete(c.entries, key)
		return entry{}, false
	}
	return e, true
}

func (c *Cache) Set(_ context.Context, key string, value interface{}, ttl time.Duration) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	c.entries[key] = entry{value: string(raw), expires: exp}
	return nil
}

func (c *Cache) Get(_ context.Context, key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.getLocked(key, time.Now())
	if !ok {
		return "", cache.ErrCacheMiss
	}
	return e.value, nil
}

func (c *Cache) Delete(_ context.Context, keys ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range keys {
		delete(c.entries, k)
	}
	return nil
}

func (c *Cache) Exists(_ context.Context, key string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.getLocked(key, time.Now())
	return ok, nil
}

func (c *Cache) FlushAll(_ context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]entry{}
	return nil
}

func (c *Cache) Incr(_ context.Context, key string, ttl time.Duration) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	var n int64
	if e, ok := c.getLocked(key, now); ok {
		parsed, err := strconv.ParseInt(e.value, 10, 64)
		if err != nil {
			return 0, err
		}
		n = parsed
	}
	n++
	exp := time.Time{}
	if existing, ok := c.entries[key]; ok {
		exp = existing.expires
	}
	if exp.IsZero() && ttl > 0 {
		exp = now.Add(ttl)
	}
	c.entries[key] = entry{value: strconv.FormatInt(n, 10), expires: exp}
	return n, nil
}

func (c *Cache) Ping(context.Context) error { return nil }

func limitKeys(clientID, locationID string) (marker, total string) {
	return "ratelimit:newloc:" + clientID + ":loc:" + locationID,
		"ratelimit:newloc:" + clientID + ":total"
}

func (c *Cache) AllowLocationAdd(_ context.Context, clientID, locationID string, limit int, window time.Duration) (cache.RateLimitDecision, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	markerKey, totalKey := limitKeys(clientID, locationID)
	if _, ok := c.getLocked(markerKey, now); ok {
		return cache.RateLimitDecision{Allowed: true}, nil
	}

	var total int64
	if e, ok := c.getLocked(totalKey, now); ok {
		total, _ = strconv.ParseInt(e.value, 10, 64)
	}
	if int(total) >= limit {
		retry := window
		if e, ok := c.entries[totalKey]; ok && !e.expires.IsZero() {
			retry = time.Until(e.expires)
			if retry < 0 {
				retry = 0
			}
		}
		return cache.RateLimitDecision{Allowed: false, RetryAfter: retry}, nil
	}

	total++
	c.entries[totalKey] = entry{value: strconv.FormatInt(total, 10), expires: now.Add(window)}
	c.entries[markerKey] = entry{value: "1", expires: now.Add(window)}
	return cache.RateLimitDecision{Allowed: true, Counted: true}, nil
}

func (c *Cache) ReleaseLocationAdd(_ context.Context, clientID, locationID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	markerKey, totalKey := limitKeys(clientID, locationID)
	if _, ok := c.getLocked(markerKey, now); !ok {
		return nil
	}
	delete(c.entries, markerKey)
	if e, ok := c.getLocked(totalKey, now); ok {
		if n, err := strconv.ParseInt(e.value, 10, 64); err == nil && n > 0 {
			e.value = strconv.FormatInt(n-1, 10)
			c.entries[totalKey] = e
		}
	}
	return nil
}

func (c *Cache) Close() error { return nil }
