package main

import (
	"io"
	"log/slog"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/config"
	"github.com/amirhosein/weather-fusion/internal/providers"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestBuildProvidersOnlyIncludesConfigured(t *testing.T) {
	cfg := &config.Config{
		OpenWeatherBaseURL:    "https://ow.test",
		WeatherAPIBaseURL:     "https://wa.test",
		OpenMeteoBaseURL:      "https://om.test",
		VisualCrossingBaseURL: "https://vc.test",
		TomorrowIOBaseURL:     "https://ti.test",
		WeatherbitBaseURL:     "https://wb.test",
		MetnoBaseURL:          "https://met.test",
		MetnoUserAgent:        "test",
	}
	got := buildProviders(cfg, discardLogger())
	names := map[string]bool{}
	for _, p := range got {
		names[p.Name()] = true
	}
	if len(got) != 2 || !names["open-meteo"] || !names["met.no"] {
		t.Fatalf("expected only keyless providers, got %v", names)
	}

	cfg.OpenWeatherAPIKey = "key"
	got = buildProviders(cfg, discardLogger())
	names = map[string]bool{}
	for _, p := range got {
		names[p.Name()] = true
	}
	if len(got) != 3 || !names["openweather"] {
		t.Fatalf("expected openweather added when key set, got %v", names)
	}
}

func TestBuildLLMSelection(t *testing.T) {
	log := discardLogger()

	if got := buildLLM(&config.Config{LLMProvider: "none"}, log); got != nil {
		t.Errorf("expected nil LLM for none provider, got %T", got)
	}
	if got := buildLLM(&config.Config{LLMProvider: ""}, log); got != nil {
		t.Errorf("expected nil LLM for empty provider, got %T", got)
	}

	omniDisabled := buildLLM(&config.Config{LLMProvider: "omniroute"}, log)
	if omniDisabled == nil || omniDisabled.Enabled() {
		t.Errorf("expected disabled omniroute without URL/key")
	}
	omni := buildLLM(&config.Config{LLMProvider: "omniroute", OmniRouteBaseURL: "https://omni.test/v1", OmniRouteAPIKey: "k"}, log)
	if omni == nil || !omni.Enabled() {
		t.Errorf("expected enabled omniroute with URL/key")
	}
	geminiDisabled := buildLLM(&config.Config{LLMProvider: "gemini"}, log)
	if geminiDisabled == nil || geminiDisabled.Enabled() {
		t.Errorf("expected disabled gemini without key")
	}
	gemini := buildLLM(&config.Config{LLMProvider: "gemini", GeminiAPIKey: "k"}, log)
	if gemini == nil || !gemini.Enabled() {
		t.Errorf("expected enabled gemini with key")
	}

	var _ providers.WeatherProvider
}
