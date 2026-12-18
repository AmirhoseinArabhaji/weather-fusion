package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/providers"
)

const locationMetaTTL = 24 * time.Hour

// locationMeta holds canonical location metadata resolved once per location
// (independent of weather providers) to align local calendar days and provide
// MET Norway with an altitude.
type locationMeta struct {
	Timezone  string  `json:"timezone"`
	Elevation float64 `json:"elevation"`
}

// enrichLocationMeta fills req.Timezone and req.Elevation from a cached
// Open-Meteo metadata lookup. Failures are non-fatal: providers fall back to
// their own timezone handling / UTC days.
func (h *WeatherHandler) enrichLocationMeta(ctx context.Context, req *models.WeatherRequest) {
	if !req.HasCoordinates() || strings.TrimSpace(h.cfg.OpenMeteoBaseURL) == "" {
		return
	}
	lat, lon := req.LatVal(), req.LonVal()
	cacheKey := fmt.Sprintf("geo:meta:v1:%.4f,%.4f", lat, lon)

	var meta locationMeta
	if h.cache != nil {
		if raw, err := h.cache.Get(ctx, cacheKey); err == nil {
			if json.Unmarshal([]byte(raw), &meta) == nil && meta.Timezone != "" {
				applyLocationMeta(req, meta)
				return
			}
		}
	}

	base := strings.TrimRight(h.cfg.OpenMeteoBaseURL, "/")
	reqURL := fmt.Sprintf("%s/forecast?latitude=%.4f&longitude=%.4f&timezone=auto&forecast_days=1&current=temperature_2m",
		base, lat, lon)
	metaCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	raw, err := providers.HTTPGet(metaCtx, h.metaClient, reqURL, nil)
	if err != nil {
		h.log.DebugContext(ctx, "location metadata lookup failed", "error", err)
		return
	}
	var parsed struct {
		Timezone  string  `json:"timezone"`
		Elevation float64 `json:"elevation"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed.Timezone == "" {
		return
	}
	meta = locationMeta{Timezone: parsed.Timezone, Elevation: parsed.Elevation}
	applyLocationMeta(req, meta)

	if h.cache != nil {
		setCtx, cancelSet := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelSet()
		if err := h.cache.Set(setCtx, cacheKey, meta, locationMetaTTL); err != nil {
			h.log.DebugContext(ctx, "failed to cache location metadata", "error", err)
		}
	}
}

func applyLocationMeta(req *models.WeatherRequest, meta locationMeta) {
	if meta.Timezone != "" {
		req.Timezone = meta.Timezone
	}
	elevation := meta.Elevation
	req.Elevation = &elevation
}
