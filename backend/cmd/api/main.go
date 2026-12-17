// Command api wires all dependencies and starts the HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/amirhosein/weather-fusion/internal/cache/redis"
	"github.com/amirhosein/weather-fusion/internal/config"
	"github.com/amirhosein/weather-fusion/internal/geocoding/photon"
	"github.com/amirhosein/weather-fusion/internal/handlers"
	"github.com/amirhosein/weather-fusion/internal/llm"
	"github.com/amirhosein/weather-fusion/internal/llm/gemini"
	"github.com/amirhosein/weather-fusion/internal/llm/omniroute"
	"github.com/amirhosein/weather-fusion/internal/providers"
	"github.com/amirhosein/weather-fusion/internal/providers/metno"
	"github.com/amirhosein/weather-fusion/internal/providers/openmeteo"
	"github.com/amirhosein/weather-fusion/internal/providers/openweather"
	"github.com/amirhosein/weather-fusion/internal/providers/tomorrowio"
	"github.com/amirhosein/weather-fusion/internal/providers/visualcrossing"
	"github.com/amirhosein/weather-fusion/internal/providers/weatherapi"
	"github.com/amirhosein/weather-fusion/internal/providers/weatherbit"
	"github.com/amirhosein/weather-fusion/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	log := logger.New(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(log)
	log.Info("starting weather-fusion", "version", cfg.AppVersion, "env", cfg.AppEnv)

	cache, err := redis.NewClient(cfg)
	if err != nil {
		return fmt.Errorf("redis connection failed: %w", err)
	}
	defer cache.Close()
	log.Info("redis connected")

	weatherProviders := buildProviders(cfg, log)
	llmClient := buildLLM(cfg, log)
	if llmClient == nil || !llmClient.Enabled() {
		log.Warn("LLM not configured; using deterministic fallback summaries")
	} else {
		log.Info("LLM enabled", "provider", cfg.LLMProvider, "model", llmClient.ModelName())
	}
	geocoder := photon.New()
	router := handlers.NewRouter(cfg, log, weatherProviders, llmClient, geocoder, cache)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("server listening", "addr", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	case sig := <-quit:
		log.Info("shutdown signal received", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown error", "error", err)
	}
	log.Info("server stopped gracefully")
	return nil
}

// buildProviders constructs the list of configured weather providers.
func buildProviders(cfg *config.Config, log *slog.Logger) []providers.WeatherProvider {
	all := []providers.WeatherProvider{
		openweather.New(cfg.OpenWeatherAPIKey, cfg.OpenWeatherBaseURL),
		weatherapi.New(cfg.WeatherAPIKey, cfg.WeatherAPIBaseURL),
		openmeteo.New(cfg.OpenMeteoBaseURL),
		visualcrossing.New(cfg.VisualCrossingAPIKey, cfg.VisualCrossingBaseURL),
		tomorrowio.New(cfg.TomorrowIOAPIKey, cfg.TomorrowIOBaseURL),
		weatherbit.New(cfg.WeatherbitAPIKey, cfg.WeatherbitBaseURL),
		metno.New(cfg.MetnoBaseURL, cfg.MetnoUserAgent),
	}

	enabled := make([]providers.WeatherProvider, 0, len(all))
	names := make([]string, 0, len(all))
	for _, p := range all {
		if !p.Configured() {
			log.Info("provider not configured, skipping", "provider", p.Name())
			continue
		}
		enabled = append(enabled, p)
		names = append(names, p.Name())
	}
	if len(enabled) == 0 {
		log.Warn("no weather providers configured")
	} else {
		log.Info("weather providers enabled", "providers", names)
	}
	return enabled
}

// buildLLM constructs the LLM service based on configured provider.
func buildLLM(cfg *config.Config, log *slog.Logger) llm.LLMService {
	switch strings.ToLower(cfg.LLMProvider) {
	case "", "none":
		return nil
	case "gemini":
		return gemini.New(cfg.GeminiAPIKey, cfg.GeminiModel, cfg.GeminiMaxTokens, log)
	default:
		return omniroute.New(cfg.OmniRouteBaseURL, cfg.OmniRouteAPIKey, cfg.OmniRouteModel, cfg.OmniRouteMaxTokens, log)
	}
}
