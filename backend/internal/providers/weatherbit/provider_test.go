package weatherbit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func TestBuildURLUsesMetricAndCoordinates(t *testing.T) {
	p := &Provider{apiKey: "k", baseURL: "https://example.test/v2.0"}
	lat, lon := 10.0, 20.0
	req := models.WeatherRequest{City: "Rome", Lat: &lat, Lon: &lon, Units: "imperial"}
	u, err := url.Parse(p.buildURL(req, "forecast/daily", 5))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("units") != "M" || q.Get("city") != "" || q.Get("lat") == "" || q.Get("lon") == "" {
		t.Errorf("unexpected query: %v", q)
	}
	if q.Get("days") != "5" {
		t.Errorf("expected days=5, got %q", q.Get("days"))
	}
}

func TestFetchCurrentUsesSeaLevelPressureAndExtraFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"temp": 20.0, "app_temp": 19.0, "rh": 55,
				"pres": 1009.3, "slp": 1023.0,
				"wind_spd": 4.0, "wind_dir": 180, "gust": 7.5,
				"clouds": 40.0, "dewpt": 10.5, "vis": 10.0, "uv": 3.0,
				"precip": 0.5, "pod": "d",
				"weather":   map[string]any{"code": 800, "description": "Clear sky"},
				"city_name": "Rome", "country_code": "IT", "lat": 10.0, "lon": 20.0,
				"timezone": "Europe/Rome", "ob_time": "2026-09-07 12:00",
				"sources": []string{"1327W", "radar"},
			}},
		})
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	lat, lon := 10.0, 20.0
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{Lat: &lat, Lon: &lon, Units: "imperial"})
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 20.0 || !obs.HasFeelsLike || obs.PrecipProb != nil {
		t.Errorf("unexpected observation: %+v", obs)
	}
	if obs.Pressure != 1023.0 {
		t.Errorf("expected sea-level pressure 1023, got %v", obs.Pressure)
	}
	if obs.WindGust == nil || *obs.WindGust != 7.5 || obs.CloudCover == nil || *obs.CloudCover != 40 || obs.DewPoint == nil || *obs.DewPoint != 10.5 {
		t.Errorf("expected extra fields mapped: %+v", obs)
	}
	if obs.UVIndex == nil || *obs.UVIndex != 3 {
		t.Errorf("expected UV mapped: %v", obs.UVIndex)
	}
	if obs.Condition != models.ConditionClear || obs.IsDay == nil || !*obs.IsDay {
		t.Errorf("unexpected condition/day: %+v", obs)
	}
}

func TestFetchForecastUsesLocalDatesWithTimezone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"city_name": "New York", "lat": 40.7, "lon": -74.0, "timezone": "America/New_York",
			"data": []map[string]any{{
				"valid_date": "2026-09-07", "max_temp": 25.0, "min_temp": 15.0,
				"rh": 60, "wind_spd": 4.0, "pop": 30, "weather": map[string]any{"code": 800, "description": "Clear sky"},
			}},
		})
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	fc, err := p.FetchForecast(context.Background(), models.WeatherRequest{City: "New York", Days: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(fc.Days) != 1 {
		t.Fatalf("expected 1 day, got %d", len(fc.Days))
	}
	day := fc.Days[0]
	if day.LocalDate != "2026-09-07" {
		t.Errorf("expected LocalDate 2026-09-07, got %q", day.LocalDate)
	}
	want := time.Date(2026, 9, 7, 4, 0, 0, 0, time.UTC) // midnight EDT (-04:00)
	if !day.Date.Equal(want) {
		t.Errorf("expected %v, got %v", want, day.Date)
	}
	if day.PrecipProb != 0.3 {
		t.Errorf("expected precip 0.3, got %v", day.PrecipProb)
	}
}

func TestMapWeatherCodeSleetAndSnow(t *testing.T) {
	if mapWeatherCode(611) != models.ConditionSleet {
		t.Errorf("expected sleet for 611")
	}
	if mapWeatherCode(600) != models.ConditionSnow {
		t.Errorf("expected snow for 600")
	}
	if mapWeatherCode(200) != models.ConditionThunder {
		t.Errorf("expected thunder for 200")
	}
}
