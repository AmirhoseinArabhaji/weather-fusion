package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/units"
	"github.com/amirhosein/weather-fusion/pkg/response"
)

// cacheKey builds the Redis key for a weather request. Coordinates take
// precedence (the resolved location is canonical) and are rounded to ~1km
// buckets so nearby GPS reads share a cache entry.
func cacheKey(kind string, req models.WeatherRequest) string {
	u := units.Normalize(req.Units)
	sig := "city:" + strings.ToLower(strings.TrimSpace(req.City))
	if req.HasCoordinates() {
		sig = fmt.Sprintf("geo:%.2f,%.2f", req.LatVal(), req.LonVal())
	}
	if kind == "forecast" {
		return fmt.Sprintf("weather:v2:forecast:%s:%s:d%d", sig, u, req.Days)
	}
	return fmt.Sprintf("weather:v2:current:%s:%s", sig, u)
}

// cachedSSEEvent is one recorded SSE event, replayed verbatim on a cache hit.
type cachedSSEEvent struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

func prepareSSE(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(c.Writer)
	_ = rc.SetWriteDeadline(time.Time{})
}

// tryServeFromCache replays a cached event sequence if present. Returns true
// if the response was fully served from cache.
func (h *WeatherHandler) tryServeFromCache(c *gin.Context, key string) bool {
	if h.cache == nil {
		return false
	}
	ctx := c.Request.Context()
	raw, err := h.cache.Get(ctx, key)
	if err != nil {
		if err != cache.ErrCacheMiss {
			h.log.WarnContext(ctx, "cache lookup failed", "error", err)
		}
		return false
	}
	var events []cachedSSEEvent
	if err := json.Unmarshal([]byte(raw), &events); err != nil {
		h.log.WarnContext(ctx, "failed to decode cached response", "error", err)
		return false
	}
	prepareSSE(c)
	c.Header("X-Cache", "HIT")
	lastEvent := ""
	for _, ev := range events {
		c.SSEvent(ev.Event, ev.Data)
		lastEvent = ev.Event
	}
	if lastEvent != "done" {
		c.SSEvent("done", gin.H{})
	}
	c.Writer.Flush()
	return true
}

const rateLimitWindow = time.Hour

// locationSignature identifies a location independently of endpoint/kind/units
// so current + forecast requests for the same place share one rate-limit slot.
func locationSignature(req models.WeatherRequest) string {
	base := "city:" + strings.ToLower(strings.TrimSpace(req.City))
	if req.HasCoordinates() {
		base = fmt.Sprintf("%.2f,%.2f", req.LatVal(), req.LonVal())
	}
	sum := sha256.Sum256([]byte(base))
	return hex.EncodeToString(sum[:8])
}

// allowLocation checks the client's per-hour new-location budget.
// Returns counted=true when a slot was reserved and should be released if the
// request fails before producing any data. Returns ok=false after writing a 429.
func (h *WeatherHandler) allowLocation(c *gin.Context, req models.WeatherRequest) (counted bool, ok bool) {
	if h.cache == nil {
		return false, true
	}
	ctx := c.Request.Context()
	dec, err := h.cache.AllowLocationAdd(ctx, c.ClientIP(), locationSignature(req), h.cfg.RateLimitNewLocationsPerHour, rateLimitWindow)
	if err != nil {
		h.log.WarnContext(ctx, "rate limit check failed, allowing request", "error", err)
		return false, true
	}
	if !dec.Allowed {
		retry := int(math.Ceil(dec.RetryAfter.Seconds()))
		if retry < 1 {
			retry = int(rateLimitWindow.Seconds())
		}
		c.Header("Retry-After", strconv.Itoa(retry))
		response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "too many new-location requests, try again later")
		return false, false
	}
	return dec.Counted, true
}

// releaseLocation rolls back a reserved new-location slot after a failed fetch.
func (h *WeatherHandler) releaseLocation(clientID string, req models.WeatherRequest) {
	if h.cache == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := h.cache.ReleaseLocationAdd(ctx, clientID, locationSignature(req)); err != nil {
		h.log.Warn("failed to release rate-limit slot", "error", err)
	}
}
