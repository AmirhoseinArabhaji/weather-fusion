package consensus

import (
	"math"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func fptr(v float64) *float64 { return &v }

func TestMergeEmpty(t *testing.T) {
	res := Merge(nil, 5)
	if res != nil {
		t.Errorf("expected nil result for empty observations, got %+v", res)
	}
}

func TestMergeCalculations(t *testing.T) {
	isDay := true
	isNight := false

	obs := []*models.WeatherObservation{
		{
			Provider:     "openmeteo",
			Temperature:  20.0,
			FeelsLike:    19.0,
			HasFeelsLike: true,
			Humidity:     50,
			WindSpeed:    5.0,
			PrecipProb:   fptr(0.2),
			Condition:    models.ConditionClear,
			IsDay:        &isDay,
			Location: models.Location{
				City:     "Tehran",
				Timezone: "Asia/Tehran",
			},
		},
		{
			Provider:     "weatherapi",
			Temperature:  22.0,
			FeelsLike:    23.0,
			HasFeelsLike: true,
			Humidity:     60,
			WindSpeed:    7.0,
			PrecipProb:   fptr(0.4),
			Condition:    models.ConditionClear,
			IsDay:        &isDay,
			Location: models.Location{
				City:    "Tehran",
				Country: "Iran",
			},
		},
		{
			Provider:           "met.no",
			Temperature:        21.0,
			FeelsLike:          21.0,
			Humidity:           55,
			WindSpeed:          6.0,
			PrecipProb:         fptr(1.0), // binary heuristic, must be excluded
			PrecipProbIsBinary: true,
			Condition:          models.ConditionCloudy,
			IsDay:              &isNight,
			Location: models.Location{
				City: "Tehran",
			},
		},
	}

	res := Merge(obs, 3)
	if res == nil {
		t.Fatal("expected non-nil consensus result")
	}

	if math.Abs(res.Temperature-21.0) > 1e-6 {
		t.Errorf("expected avg temp 21.0, got %f", res.Temperature)
	}

	// FeelsLike averages only real readings (19 + 23) / 2 = 21, skipping met.no.
	if math.Abs(res.FeelsLike-21.0) > 1e-6 {
		t.Errorf("expected avg feels-like 21.0 (skipping missing), got %f", res.FeelsLike)
	}

	// Precip average should be (0.2 + 0.4) / 2 = 0.3, excluding binary met.no.
	if res.PrecipProb == nil || math.Abs(*res.PrecipProb-0.3) > 1e-6 {
		t.Errorf("expected avg precip 0.3 (excluding binary), got %v", res.PrecipProb)
	}

	if res.Condition != models.ConditionClear {
		t.Errorf("expected majority condition Clear, got %s", res.Condition)
	}

	if !res.IsDay {
		t.Errorf("expected majority IsDay true, got %v", res.IsDay)
	}

	// bestLocation merges fields from different observations.
	if res.Location.Timezone != "Asia/Tehran" {
		t.Errorf("expected merged timezone Asia/Tehran, got %s", res.Location.Timezone)
	}
	if res.Location.Country != "Iran" {
		t.Errorf("expected merged country Iran, got %s", res.Location.Country)
	}
}

func TestMergePrecipProbUnavailable(t *testing.T) {
	obs := []*models.WeatherObservation{
		{Provider: "a", Temperature: 10, PrecipProb: nil, Condition: models.ConditionClear},
		{Provider: "met.no", Temperature: 10, PrecipProb: fptr(1), PrecipProbIsBinary: true, Condition: models.ConditionClear},
	}
	res := Merge(obs, 2)
	if res.PrecipProb != nil {
		t.Errorf("expected nil precip probability when no real values exist, got %v", *res.PrecipProb)
	}
}

func TestMajorityConditionDeterministicTie(t *testing.T) {
	obs := []*models.WeatherObservation{
		{Provider: "a", Temperature: 10, Condition: models.ConditionRain},
		{Provider: "b", Temperature: 10, Condition: models.ConditionClear},
		{Provider: "c", Temperature: 10, Condition: models.ConditionClear},
		{Provider: "d", Temperature: 10, Condition: models.ConditionRain},
	}
	for i := 0; i < 50; i++ {
		if got := majorityCondition(obs); got != models.ConditionClear {
			t.Fatalf("iteration %d: expected deterministic tie-break Clear, got %s", i, got)
		}
	}
}

func TestBestLocationFallsBackToAverageTempForFeelsLike(t *testing.T) {
	obs := []*models.WeatherObservation{
		{Provider: "met.no", Temperature: 12, HasFeelsLike: false, Condition: models.ConditionClear},
		{Provider: "other", Temperature: 16, HasFeelsLike: false, Condition: models.ConditionClear},
	}
	res := Merge(obs, 2)
	if math.Abs(res.FeelsLike-14) > 1e-6 {
		t.Errorf("expected feels-like fallback to average temp 14, got %f", res.FeelsLike)
	}
}

func TestConfidenceScore(t *testing.T) {
	if confidenceScore(0, 0, 0) != 0 {
		t.Errorf("expected 0 for total=0")
	}

	scorePerfect := confidenceScore(5, 5, 0.0)
	if scorePerfect != 1.0 {
		t.Errorf("expected 1.0 for perfect agreement, got %f", scorePerfect)
	}

	scoreLow := confidenceScore(5, 5, 5.0)
	if scoreLow >= scorePerfect {
		t.Errorf("expected lower confidence for high stddev, got %f", scoreLow)
	}
}
