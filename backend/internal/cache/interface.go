// Package cache defines the Cache interface used across the application.
package cache

import (
	"context"
	"time"
)

// RateLimitDecision is the outcome of an AllowLocationAdd check.
type RateLimitDecision struct {
	// Allowed is true when the request may proceed.
	Allowed bool
	// Counted is true when this request consumed a new-location slot; callers
	// should call ReleaseLocationAdd if the request ultimately fails.
	Counted bool
	// RetryAfter is how long until the current window resets (set when denied).
	RetryAfter time.Duration
}

// Cache is a generic key-value store interface.
// Implementations include Redis (production) and in-memory (testing).
type Cache interface {
	// Set stores a value under key with an optional TTL (0 = no expiry).
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Get retrieves the value stored under key.
	// Returns ErrCacheMiss if the key does not exist.
	Get(ctx context.Context, key string) (string, error)

	// Delete removes one or more keys.
	Delete(ctx context.Context, keys ...string) error

	// Exists returns true if the key exists.
	Exists(ctx context.Context, key string) (bool, error)

	// FlushAll removes all keys (use with care — mainly for testing).
	FlushAll(ctx context.Context) error

	// Incr atomically increments the counter at key and returns its new value.
	// ttl is applied only when the key is first created so it isn't pushed out
	// by later increments within the same window.
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)

	// Ping verifies the store is reachable.
	Ping(ctx context.Context) error

	// AllowLocationAdd atomically checks whether clientID may query another
	// distinct location within window. A given (clientID, locationID) pair
	// counts at most once per window, so concurrent requests for the same
	// location (e.g. current + forecast) share one slot.
	AllowLocationAdd(ctx context.Context, clientID, locationID string, limit int, window time.Duration) (RateLimitDecision, error)

	// ReleaseLocationAdd rolls back a counted location reservation when the
	// corresponding fetch failed and should not consume budget.
	ReleaseLocationAdd(ctx context.Context, clientID, locationID string) error

	// Close releases the underlying connection.
	Close() error
}

// ErrCacheMiss is returned when a requested key is not present.
var ErrCacheMiss = &cacheMissError{}

type cacheMissError struct{}

func (e *cacheMissError) Error() string { return "cache miss" }
