package handlers

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/internal/config"
	"github.com/amirhosein/weather-fusion/internal/geocoding"
	"github.com/amirhosein/weather-fusion/internal/llm"
	"github.com/amirhosein/weather-fusion/internal/middleware"
	"github.com/amirhosein/weather-fusion/internal/providers"
	"github.com/amirhosein/weather-fusion/pkg/response"
)

// NewRouter constructs and returns a fully-configured Gin engine.
func NewRouter(
	cfg *config.Config,
	log *slog.Logger,
	weatherProviders []providers.WeatherProvider,
	llmService llm.LLMService,
	geocoder geocoding.LocationSearch,
	cacheClient cache.Cache,
) *gin.Engine {
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true

	// Only trust forwarded headers from explicitly configured proxies (nginx /
	// Docker network) so clients cannot spoof their IP to bypass rate limits.
	proxies := splitList(cfg.TrustedProxies)
	if err := r.SetTrustedProxies(proxies); err != nil {
		log.Warn("invalid TRUSTED_PROXIES, ignoring forwarded headers", "error", err)
		_ = r.SetTrustedProxies(nil)
	}

	r.Use(middleware.Recovery(log))
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger(log))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "resource not found")
	})
	r.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	})

	healthHandler := NewHealthHandler(cfg.AppVersion, cacheClient)
	r.GET("/health", healthHandler.Check)
	r.GET("/health/ready", healthHandler.Ready)

	weatherHandler := NewWeatherHandler(weatherProviders, llmService, geocoder, cacheClient, cfg, log)
	locationsHandler := NewLocationsHandler(geocoder, cacheClient, cfg.RateLimitSearchesPerHour, log)

	v1 := r.Group("/api/v1")
	v1.GET("/weather/current", weatherHandler.Current)
	v1.GET("/weather/forecast", weatherHandler.Forecast)
	v1.GET("/locations/search", locationsHandler.Search)

	for _, info := range r.Routes() {
		log.Debug("route registered", "method", info.Method, "path", info.Path)
	}

	return r
}

func splitList(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
