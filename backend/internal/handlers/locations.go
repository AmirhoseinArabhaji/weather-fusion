package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/internal/geocoding"
	"github.com/amirhosein/weather-fusion/pkg/response"
)

const (
	searchCacheTTL      = time.Hour
	searchRateWindow    = time.Hour
	maxSearchQueryRunes = 100
)

// LocationsHandler serves place-name search for the frontend's autocomplete.
type LocationsHandler struct {
	geocoder       geocoding.LocationSearch
	cache          cache.Cache
	rateLimitPerHr int
	log            *slog.Logger
}

// NewLocationsHandler creates a LocationsHandler.
func NewLocationsHandler(geocoder geocoding.LocationSearch, cacheClient cache.Cache, rateLimitPerHour int, log *slog.Logger) *LocationsHandler {
	return &LocationsHandler{
		geocoder:       geocoder,
		cache:          cacheClient,
		rateLimitPerHr: rateLimitPerHour,
		log:            log.With("handler", "locations"),
	}
}

// Search godoc
//
//	@Summary     Search place names
//	@Description Resolves a free-text query into candidate place matches with coordinates
//	@Tags        locations
//	@Produce     json
//	@Param       q query string true "Place name query"
//	@Router      /locations/search [get]
func (h *LocationsHandler) Search(c *gin.Context) {
	ctx := c.Request.Context()
	q := strings.TrimSpace(c.Query("q"))
	if len([]rune(q)) > maxSearchQueryRunes {
		response.ErrorWithDetails(c, http.StatusBadRequest, "VALIDATION_ERROR", "query validation failed",
			map[string]string{"q": fmt.Sprintf("must be at most %d characters", maxSearchQueryRunes)})
		return
	}
	if len([]rune(q)) < 2 {
		response.OK(c, []geocoding.LocationMatch{})
		return
	}

	limit := 5
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 10 {
			limit = n
		}
	}

	if h.cache != nil && h.rateLimitPerHr > 0 {
		key := "ratelimit:search:" + c.ClientIP()
		count, err := h.cache.Incr(ctx, key, searchRateWindow)
		if err != nil {
			h.log.WarnContext(ctx, "search rate limit check failed, allowing request", "error", err)
		} else if int(count) > h.rateLimitPerHr {
			c.Header("Retry-After", strconv.Itoa(int(searchRateWindow.Seconds())))
			response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "too many location searches, try again later")
			return
		}
	}

	cacheK := fmt.Sprintf("geocode:search:v1:%d:%s", limit, strings.ToLower(q))
	if h.cache != nil {
		if raw, err := h.cache.Get(ctx, cacheK); err == nil {
			var cached []geocoding.LocationMatch
			if json.Unmarshal([]byte(raw), &cached) == nil {
				response.OK(c, cached)
				return
			}
		} else if err != cache.ErrCacheMiss {
			h.log.WarnContext(ctx, "location search cache lookup failed", "error", err)
		}
	}

	matches, err := h.geocoder.Search(ctx, q, limit)
	if err != nil {
		h.log.WarnContext(ctx, "location search failed", "query", q, "error", err)
		response.Error(c, http.StatusBadGateway, "GEOCODER_ERROR", "location search unavailable")
		return
	}
	if matches == nil {
		matches = []geocoding.LocationMatch{}
	}
	if h.cache != nil {
		setCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := h.cache.Set(setCtx, cacheK, matches, searchCacheTTL); err != nil {
			h.log.WarnContext(ctx, "failed to cache location search", "error", err)
		}
		cancel()
	}
	response.OK(c, matches)
}
