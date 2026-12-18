package metno

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func TestFetchCurrentCompleteFieldsAndRealProbability(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "test-agent" {
			t.Errorf("missing required User-Agent, got %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path != "/complete" {
			t.Errorf("expected complete endpoint, got %q", r.URL.Path)
		}
		if r.URL.Query().Get("altitude") != "12" {
			t.Errorf("expected altitude=12, got %q", r.URL.Query().Get("altitude"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"properties": map[string]any{
				"timeseries": []map[string]any{
					{
						"time": "2026-09-07T12:00:00Z",
						"data": map[string]any{
							"instant": map[string]any{"details": map[string]any{
								"air_temperature": 5.0, "apparent_air_temperature": 2.0,
								"relative_humidity": 80.0, "wind_speed": 3.0, "wind_speed_of_gust": 7.5,
								"wind_from_direction": 90.0, "air_pressure_at_sea_level": 1000.0,
								"cloud_area_fraction": 99.9, "dew_point_temperature": 2.1,
							}},
							"next_1_hours": map[string]any{
								"summary": map[string]any{"symbol_code": "cloudy"},
								"details": map[string]any{
									"precipitation_amount": 0.4, "probability_of_precipitation": 15.3,
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	p := &Provider{baseURL: srv.URL, userAgent: "test-agent", client: srv.Client()}
	lat, lon := 10.0, 20.0
	alt := 12.0
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{Lat: &lat, Lon: &lon, Elevation: &alt, Units: "imperial"})
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 5.0 || obs.WindSpeed != 3.0 {
		t.Errorf("expected native metric values, got temp=%v wind=%v", obs.Temperature, obs.WindSpeed)
	}
	if !obs.HasFeelsLike || obs.FeelsLike != 2.0 {
		t.Errorf("expected apparent temperature 2.0, got feels=%v has=%v", obs.FeelsLike, obs.HasFeelsLike)
	}
	if obs.PrecipProb == nil || *obs.PrecipProb != 0.153 || obs.PrecipProbIsBinary {
		t.Errorf("expected real probability 0.153, got %v binary=%v", obs.PrecipProb, obs.PrecipProbIsBinary)
	}
	if obs.WindGust == nil || *obs.WindGust != 7.5 || obs.CloudCover == nil || *obs.CloudCover != 99.9 || obs.DewPoint == nil || *obs.DewPoint != 2.1 {
		t.Errorf("expected gust/cloud/dew mapped: %+v", obs)
	}
	if obs.Condition != models.ConditionCloudy {
		t.Errorf("expected cloudy, got %s", obs.Condition)
	}
}

func TestProbabilityHelpersAndSymbols(t *testing.T) {
	var e timeseriesEntry
	if err := json.Unmarshal([]byte(`{"data":{"instant":{"details":{}},"next_1_hours":{"summary":{"symbol_code":"clearsky_day"},"details":{"precipitation_amount":0}}}}`), &e); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.probOfPrecip(); ok {
		t.Errorf("expected missing probability when field absent")
	}
	if e.precipAmount() != 0 || e.symbolCode() != "clearsky_day" {
		t.Errorf("unexpected precip/symbol")
	}
	day := symbolIsDay("clearsky_day")
	if day == nil || !*day {
		t.Errorf("expected day symbol")
	}
	if symbolIsDay("cloudy") != nil {
		t.Errorf("symbol without day/night suffix should return nil")
	}
	if mapSymbolCode("heavyrainshowersandthunder_night") != models.ConditionThunder {
		t.Errorf("expected thunder mapping")
	}
	if describeSymbolCode("light_snow_day") != "light snow" {
		t.Errorf("unexpected description %q", describeSymbolCode("light_snow_day"))
	}
}

func TestFetchForecastUsesLocalDatesAndCompleteFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"properties": map[string]any{
				"timeseries": []map[string]any{
					{
						"time": "2026-09-07T22:00:00Z", // 2026-09-08 00:00 Europe/Oslo
						"data": map[string]any{
							"instant": map[string]any{"details": map[string]any{"air_temperature": 6.0, "relative_humidity": 70.0, "wind_speed": 2.0}},
							"next_1_hours": map[string]any{
								"summary": map[string]any{"symbol_code": "rain"},
								"details": map[string]any{"precipitation_amount": 0.4, "probability_of_precipitation": 70.0},
							},
							"next_6_hours": map[string]any{
								"summary": map[string]any{"symbol_code": "heavyrain"},
								"details": map[string]any{
									"precipitation_amount": 1.2, "probability_of_precipitation": 90.0,
									"air_temperature_max": 11.5, "air_temperature_min": 4.5,
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	p := &Provider{baseURL: srv.URL, userAgent: "test-agent", client: srv.Client()}
	lat, lon := 10.0, 20.0
	fc, err := p.FetchForecast(context.Background(), models.WeatherRequest{
		Lat: &lat, Lon: &lon, Timezone: "Europe/Oslo", Units: "imperial",
	})
	if err != nil {
		t.Fatal(err)
	}
	if fc.PrecipProbIsBinary {
		t.Errorf("expected real probabilities, not binary")
	}
	if len(fc.Days) != 1 {
		t.Fatalf("expected 1 day, got %d", len(fc.Days))
	}
	day := fc.Days[0]
	if day.LocalDate != "2026-09-08" || day.Date.UTC().Format("2006-01-02T15:04") != "2026-09-07T22:00" {
		t.Errorf("unexpected day date/label: %s %v", day.LocalDate, day.Date)
	}
	if day.TempMin != 4.5 || day.TempMax != 11.5 {
		t.Errorf("expected 6h temperature extremes 4.5..11.5, got %v..%v", day.TempMin, day.TempMax)
	}
	if day.PrecipProb != 0.9 || day.WindSpeed != 2.0 {
		t.Errorf("unexpected precip/wind: %v %v", day.PrecipProb, day.WindSpeed)
	}
}
