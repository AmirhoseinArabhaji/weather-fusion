// Package config loads and validates application configuration from env vars.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName    string
	AppEnv     string
	AppPort    string
	AppVersion string

	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int
	CacheTTL      time.Duration

	OpenWeatherAPIKey     string
	OpenWeatherBaseURL    string
	WeatherAPIKey         string
	WeatherAPIBaseURL     string
	OpenMeteoBaseURL      string
	VisualCrossingAPIKey  string
	VisualCrossingBaseURL string
	TomorrowIOAPIKey      string
	TomorrowIOBaseURL     string
	WeatherbitAPIKey      string
	WeatherbitBaseURL     string
	MetnoBaseURL          string
	MetnoUserAgent        string

	LLMProvider string

	OmniRouteBaseURL   string
	OmniRouteAPIKey    string
	OmniRouteModel     string
	OmniRouteMaxTokens int

	GeminiAPIKey    string
	GeminiModel     string
	GeminiMaxTokens int

	CORSAllowedOrigins string
	TrustedProxies     string

	RateLimitNewLocationsPerHour int
	RateLimitSearchesPerHour     int

	LogLevel  string
	LogFormat string
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")

	cfg := &Config{
		AppName:    getEnv("APP_NAME", "weather-fusion"),
		AppEnv:     getEnv("APP_ENV", "development"),
		AppPort:    getEnv("APP_PORT", "8080"),
		AppVersion: getEnv("APP_VERSION", "v0.1.0"),

		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),
		CacheTTL:      time.Duration(getEnvInt("CACHE_TTL_SECONDS", 300)) * time.Second,

		OpenWeatherAPIKey:  getEnv("OPENWEATHER_API_KEY", ""),
		OpenWeatherBaseURL: getEnv("OPENWEATHER_BASE_URL", "https://api.openweathermap.org/data/2.5"),
		WeatherAPIKey:      getEnv("WEATHERAPI_KEY", ""),
		WeatherAPIBaseURL:  getEnv("WEATHERAPI_BASE_URL", "https://api.weatherapi.com/v1"),
		OpenMeteoBaseURL:   getEnv("OPENMETEO_BASE_URL", "https://api.open-meteo.com/v1"),

		VisualCrossingAPIKey:  getEnv("VISUALCROSSING_API_KEY", ""),
		VisualCrossingBaseURL: getEnv("VISUALCROSSING_BASE_URL", "https://weather.visualcrossing.com/VisualCrossingWebServices/rest/services/timeline"),

		TomorrowIOAPIKey:  getEnv("TOMORROWIO_API_KEY", ""),
		TomorrowIOBaseURL: getEnv("TOMORROWIO_BASE_URL", "https://api.tomorrow.io/v4"),

		WeatherbitAPIKey:  getEnv("WEATHERBIT_API_KEY", ""),
		WeatherbitBaseURL: getEnv("WEATHERBIT_BASE_URL", "https://api.weatherbit.io/v2.0"),

		MetnoBaseURL:   getEnv("METNO_BASE_URL", "https://api.met.no/weatherapi/locationforecast/2.0"),
		MetnoUserAgent: getEnv("METNO_USER_AGENT", "weather-fusion github.com/amirhosein/weather-fusion"),

		LLMProvider: getEnv("LLM_PROVIDER", "omniroute"),

		OmniRouteBaseURL:   getEnv("OMNIROUTE_BASE_URL", ""),
		OmniRouteAPIKey:    getEnv("OMNIROUTE_API_KEY", ""),
		OmniRouteModel:     getEnv("OMNIROUTE_MODEL", "gpt-4o-mini"),
		OmniRouteMaxTokens: getEnvInt("OMNIROUTE_MAX_TOKENS", 512),

		GeminiAPIKey:    getEnv("GEMINI_API_KEY", ""),
		GeminiModel:     getEnv("GEMINI_MODEL", "gemini-flash-latest"),
		GeminiMaxTokens: getEnvInt("GEMINI_MAX_TOKENS", 512),

		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"),
		TrustedProxies:     getEnv("TRUSTED_PROXIES", "127.0.0.1,::1,172.16.0.0/12"),

		RateLimitNewLocationsPerHour: getEnvInt("RATE_LIMIT_NEW_LOCATIONS_PER_HOUR", 5),
		RateLimitSearchesPerHour:     getEnvInt("RATE_LIMIT_SEARCHES_PER_HOUR", 120),

		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "json"),
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}
	return cfg, nil
}

func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

func (c *Config) IsProd() bool {
	return c.AppEnv == "production"
}

func (c *Config) validate() error {
	if _, err := strconv.Atoi(c.AppPort); err != nil {
		return fmt.Errorf("APP_PORT must be numeric")
	}
	if c.CacheTTL <= 0 {
		return fmt.Errorf("CACHE_TTL_SECONDS must be positive")
	}
	if c.RateLimitNewLocationsPerHour <= 0 {
		return fmt.Errorf("RATE_LIMIT_NEW_LOCATIONS_PER_HOUR must be positive")
	}
	if c.RateLimitSearchesPerHour <= 0 {
		return fmt.Errorf("RATE_LIMIT_SEARCHES_PER_HOUR must be positive")
	}

	switch strings.ToLower(c.LLMProvider) {
	case "", "none", "omniroute", "gemini":
	default:
		return fmt.Errorf("LLM_PROVIDER must be one of: omniroute, gemini, none")
	}
	switch strings.ToLower(c.LogLevel) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL must be one of: debug, info, warn, error")
	}
	switch strings.ToLower(c.LogFormat) {
	case "json", "text":
	default:
		return fmt.Errorf("LOG_FORMAT must be one of: json, text")
	}

	origins := splitCSV(c.CORSAllowedOrigins)
	if len(origins) == 0 {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS must contain at least one origin")
	}
	for _, proxy := range splitCSV(c.TrustedProxies) {
		if net.ParseIP(proxy) == nil {
			if _, _, err := net.ParseCIDR(proxy); err != nil {
				return fmt.Errorf("TRUSTED_PROXIES contains invalid IP/CIDR %q", proxy)
			}
		}
	}
	return nil
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}
