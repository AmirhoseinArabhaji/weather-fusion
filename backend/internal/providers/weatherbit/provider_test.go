package weatherbit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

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

func TestFetchCurrentMapsCanonicalUnitsAndNoPrecip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"temp": 20.0, "app_temp": 19.0, "rh": 55, "pres": 1010.0, "wind_spd": 4.0,
				"wind_dir": 180, "vis": 10.0, "uv": 3.0, "precip": 0.5, "pod": "d",
				"weather":   map[string]any{"code": 800, "description": "Clear sky"},
				"city_name": "Rome", "country_code": "IT", "lat": 10.0, "lon": 20.0,
				"timezone": "Europe/Rome", "ob_time": "2026-09-07 12:00",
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
	if obs.Condition != models.ConditionClear || obs.IsDay == nil || !*obs.IsDay {
		t.Errorf("unexpected condition/day: %+v", obs)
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
