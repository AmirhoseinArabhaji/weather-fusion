// Package handlers contains the HTTP handler layer (Gin controllers).
package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/pkg/response"
)

// HealthResponse describes the /health endpoint payload.
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// HealthHandler holds dependencies for the health endpoints.
type HealthHandler struct {
	version string
	cache   cache.Cache
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(version string, cacheClient cache.Cache) *HealthHandler {
	return &HealthHandler{version: version, cache: cacheClient}
}

// Check godoc
//
//	@Summary     Liveness check
//	@Description Returns server liveness and basic runtime metadata
//	@Tags        system
//	@Produce     json
//	@Success     200 {object} response.Envelope{data=HealthResponse}
//	@Router      /health [get]
func (h *HealthHandler) Check(c *gin.Context) {
	c.JSON(http.StatusOK, response.Envelope{
		Success: true,
		Data: HealthResponse{
			Status:    "ok",
			Timestamp: time.Now().UTC(),
			Version:   h.version,
		},
	})
}

// Ready godoc
//
//	@Summary     Readiness check
//	@Description Verifies required backing services (cache) are reachable
//	@Tags        system
//	@Produce     json
//	@Router      /health/ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	if h.cache != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := h.cache.Ping(ctx); err != nil {
			response.Error(c, http.StatusServiceUnavailable, "NOT_READY", "cache is unavailable")
			return
		}
	}
	c.JSON(http.StatusOK, response.Envelope{
		Success: true,
		Data: HealthResponse{
			Status:    "ready",
			Timestamp: time.Now().UTC(),
			Version:   h.version,
		},
	})
}
