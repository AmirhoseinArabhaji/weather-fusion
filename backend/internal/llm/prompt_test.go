package llm

import (
	"strings"
	"testing"
)

func TestFormatSummarizePrompt(t *testing.T) {
	precip := 0.3
	req := SummarizeRequest{
		City:        "Padova",
		Temperature: 25.1,
		FeelsLike:   0.0,
		TempMin:     24.2,
		TempMax:     26.5,
		TempSpread:  2.3,
		TempStdDev:  0.9,
		Humidity:    50,
		WindSpeed:   3.2,
		PrecipProb:  &precip,
		Condition:   "clear",
		Confidence:  0.88,
		Providers: []ProviderReading{
			{Provider: "open-meteo", Temperature: 24.8, Condition: "clear", Humidity: 50},
			{Provider: "met.no", Temperature: 26.5, Condition: "clear", Humidity: 48},
		},
	}

	prompt := FormatSummarizePrompt(req)

	if !strings.Contains(prompt, "Location: Padova") {
		t.Errorf("prompt missing location: %s", prompt)
	}
	if !strings.Contains(prompt, "Consensus Temperature: 25.1°C") {
		t.Errorf("prompt missing temp: %s", prompt)
	}
	if !strings.Contains(prompt, "Range: 24.2°C to 26.5°C") {
		t.Errorf("prompt missing range: %s", prompt)
	}
	if !strings.Contains(prompt, "Spread: 2.3°C") {
		t.Errorf("prompt missing spread: %s", prompt)
	}
	if !strings.Contains(prompt, "Feels Like: 0.0°C") {
		t.Errorf("prompt should include zero feels-like: %s", prompt)
	}
	if !strings.Contains(prompt, "Precipitation Probability") {
		t.Errorf("prompt missing precip probability: %s", prompt)
	}
	if !strings.Contains(prompt, "StdDev: 0.9°C") {
		t.Errorf("prompt missing stddev: %s", prompt)
	}
	if !strings.Contains(prompt, "open-meteo: 24.8°C") {
		t.Errorf("prompt missing provider info: %s", prompt)
	}
}

func TestFormatSummarizePromptImperialAndNilPrecip(t *testing.T) {
	req := SummarizeRequest{
		City:        "Padova",
		Units:       "imperial",
		Temperature: 77.2,
		FeelsLike:   77.0,
		TempMin:     75.6,
		TempMax:     79.7,
		TempSpread:  4.1,
		TempStdDev:  1.6,
		Humidity:    50,
		WindSpeed:   7.2,
		Condition:   "clear",
		Confidence:  0.88,
	}
	prompt := FormatSummarizePrompt(req)
	if !strings.Contains(prompt, "°F") || !strings.Contains(prompt, "mph") {
		t.Errorf("expected imperial unit labels, got: %s", prompt)
	}
	if strings.Contains(prompt, "Precipitation Probability") {
		t.Errorf("nil PrecipProb should omit precipitation line: %s", prompt)
	}
	if strings.Contains(prompt, "°C") || strings.Contains(prompt, "m/s") {
		t.Errorf("imperial prompt should not contain metric labels: %s", prompt)
	}
}

func TestFallbackSummary(t *testing.T) {
	req := SummarizeRequest{
		City:        "Padova",
		Temperature: 25.1,
		FeelsLike:   25.0,
		TempMin:     24.2,
		TempMax:     26.5,
		TempSpread:  2.3,
		TempStdDev:  0.9,
		Humidity:    50,
		WindSpeed:   3.2,
		Condition:   "clear",
		Confidence:  0.88,
		Providers: []ProviderReading{
			{Provider: "open-meteo", Temperature: 24.8, Condition: "clear", Humidity: 50},
		},
	}
	summary := FallbackSummary(req)
	for _, want := range []string{"Padova", "clear", "25.1°C", "1 provider"} {
		if !strings.Contains(summary, want) {
			t.Errorf("fallback summary missing %q: %s", want, summary)
		}
	}
}
