package memory

import (
	"context"
	"testing"
	"time"

	"github.com/amirhosein/weather-fusion/internal/cache"
)

func TestSetGetDelete(t *testing.T) {
	c := New()
	ctx := context.Background()
	if _, err := c.Get(ctx, "missing"); err != cache.ErrCacheMiss {
		t.Fatalf("expected ErrCacheMiss, got %v", err)
	}
	if err := c.Set(ctx, "k", map[string]string{"a": "b"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	raw, err := c.Get(ctx, "k")
	if err != nil || raw != `{"a":"b"}` {
		t.Fatalf("unexpected get: %q err=%v", raw, err)
	}
	if err := c.Delete(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "k"); err != cache.ErrCacheMiss {
		t.Fatalf("expected miss after delete, got %v", err)
	}
}

func TestIncrKeepsTTL(t *testing.T) {
	c := New()
	ctx := context.Background()
	for i := int64(1); i <= 3; i++ {
		got, err := c.Incr(ctx, "counter", time.Hour)
		if err != nil || got != i {
			t.Fatalf("expected %d, got %d err=%v", i, got, err)
		}
	}
}

func TestAllowLocationAdd(t *testing.T) {
	c := New()
	ctx := context.Background()

	// First request for a location counts once.
	dec, err := c.AllowLocationAdd(ctx, "ip1", "locA", 1, time.Hour)
	if err != nil || !dec.Allowed || !dec.Counted {
		t.Fatalf("expected first location allowed+counted, got %+v err=%v", dec, err)
	}
	// Same location again (e.g. forecast after current) shares the slot.
	dec, err = c.AllowLocationAdd(ctx, "ip1", "locA", 1, time.Hour)
	if err != nil || !dec.Allowed || dec.Counted {
		t.Fatalf("expected repeat location allowed+uncounted, got %+v err=%v", dec, err)
	}
	// New location over the limit is denied.
	dec, err = c.AllowLocationAdd(ctx, "ip1", "locB", 1, time.Hour)
	if err != nil || dec.Allowed || dec.Counted || dec.RetryAfter <= 0 {
		t.Fatalf("expected second location denied with retry-after, got %+v err=%v", dec, err)
	}

	// Releasing locA decrements the total so locB becomes allowed.
	if err := c.ReleaseLocationAdd(ctx, "ip1", "locA"); err != nil {
		t.Fatal(err)
	}
	dec, err = c.AllowLocationAdd(ctx, "ip1", "locB", 1, time.Hour)
	if err != nil || !dec.Allowed || !dec.Counted {
		t.Fatalf("expected locB allowed after release, got %+v err=%v", dec, err)
	}

	// Different client has its own budget.
	dec, err = c.AllowLocationAdd(ctx, "ip2", "locC", 1, time.Hour)
	if err != nil || !dec.Allowed {
		t.Fatalf("expected other client allowed, got %+v err=%v", dec, err)
	}
}

func TestPingAndClose(t *testing.T) {
	c := New()
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.FlushAll(context.Background()); err != nil {
		t.Fatal(err)
	}
}
