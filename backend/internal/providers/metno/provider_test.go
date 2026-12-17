package metno

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func TestFetchCurrentCanonicalMetricAndBinaryPrecip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "test-agent" {
			t.Errorf("missing required User-Agent, got %q", r.Header.Get("User-Agent"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"properties": map[string]any{
				"timeseries": []map[string]any{
					{
						"time": "2026-09-07T12:00:00Z",
						"data": map[string]any{
							"instant": map[string]any{"details": map[string]any{
								"air_temperature": 5.0, "relative_humidity": 80.0, "wind_speed": 3.0,
								"wind_from_direction": 90.0, "air_pressure_at_sea_level": 1000.0,
							}},
							"next_1_hours": map[string]any{
								"summary": map[string]any{"symbol_code": "cloudy"},
								"details": map[string]any{"precipitation_amount": 0.4},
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
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{Lat: &lat, Lon: &lon, Units: "imperial"})
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 5.0 || obs.WindSpeed != 3.0 {
		t.Errorf("expected native metric values, got temp=%v wind=%v", obs.Temperature, obs.WindSpeed)
	}
	if obs.HasFeelsLike {
		t.Errorf("MET Norway has no apparent temperature; HasFeelsLike should be false")
	}
	if obs.PrecipProb == nil || *obs.PrecipProb != 1.0 || !obs.PrecipProbIsBinary {
		t.Errorf("expected binary precip flag/value, got %v binary=%v", obs.PrecipProb, obs.PrecipProbIsBinary)
	}
	if obs.Condition != models.ConditionCloudy {
		t.Errorf("expected cloudy, got %s", obs.Condition)
	}
}

func TestPrecipProbZeroAndDaySymbol(t *testing.T) {
	var e timeseriesEntry
	if err := json.Unmarshal([]byte(`{"data":{"instant":{"details":{}},"next_1_hours":{"summary":{"symbol_code":"clearsky_day"},"details":{"precipitation_amount":0}}}}`), &e); err != nil {
		t.Fatal(err)
	}
	if p := e.precipProb(); p == nil || *p != 0 {
		t.Errorf("expected zero precip probability, got %v", p)
	}
	if e.symbolCode() != "clearsky_day" {
		t.Errorf("unexpected symbol code %q", e.symbolCode())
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

func TestFetchForecastMarksBinaryPrecip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"properties": map[string]any{
				"timeseries": []map[string]any{
					{
						"time": "2026-09-07T12:00:00Z",
						"data": map[string]any{
							"instant":      map[string]any{"details": map[string]any{"air_temperature": 6.0, "relative_humidity": 70.0, "wind_speed": 2.0}},
							"next_6_hours": map[string]any{"summary": map[string]any{"symbol_code": "rain"}, "details": map[string]any{"precipitation_amount": 1.2}},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	p := &Provider{baseURL: srv.URL, userAgent: "test-agent", client: srv.Client()}
	lat, lon := 10.0, 20.0
	fc, err := p.FetchForecast(context.Background(), models.WeatherRequest{Lat: &lat, Lon: &lon, Units: "imperial"})
	if err != nil {
		t.Fatal(err)
	}
	if !fc.PrecipProbIsBinary {
		t.Errorf("expected binary precip flag on forecast")
	}
	if len(fc.Days) != 1 || fc.Days[0].TempMin != 6.0 || fc.Days[0].TempMax != 6.0 {
		t.Errorf("unexpected forecast: %+v", fc.Days)
	}
}
