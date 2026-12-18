package openweather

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

func TestMapCondition(t *testing.T) {
	if mapCondition(611, "Snow") != models.ConditionSleet {
		t.Errorf("expected sleet for id 611")
	}
	if mapCondition(0, "Thunderstorm") != models.ConditionThunder {
		t.Errorf("expected thunder")
	}
	if mapCondition(0, "Drizzle") != models.ConditionRain {
		t.Errorf("expected rain for drizzle")
	}
	if mapCondition(511, "Rain") != models.ConditionSleet {
		t.Errorf("expected freezing rain 511 -> sleet")
	}
	if mapCondition(615, "Snow") != models.ConditionSleet {
		t.Errorf("expected rain+snow 615 -> sleet")
	}
	if mapCondition(781, "Tornado") != models.ConditionUnknown {
		t.Errorf("expected tornado to be excluded from fog condition")
	}
}

func TestBuildURLsPreferCoordinatesAndMetric(t *testing.T) {
	p := &Provider{apiKey: "k", baseURL: "https://example.test/data/2.5"}
	lat, lon := 51.5, -0.1
	req := models.WeatherRequest{City: "London", Lat: &lat, Lon: &lon, Units: "imperial"}

	u, err := url.Parse(p.buildCurrentURL(req))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("units") != "metric" {
		t.Errorf("expected units=metric, got %q", q.Get("units"))
	}
	if q.Get("q") != "" {
		t.Errorf("coordinates should take precedence over city, got q=%q", q.Get("q"))
	}
	if q.Get("lat") == "" || q.Get("lon") == "" {
		t.Errorf("expected lat/lon query, got %v", q)
	}

	fu, _ := url.Parse(p.buildForecastURL(req, 40))
	fq := fu.Query()
	if fq.Get("units") != "metric" || fq.Get("cnt") != "40" || fq.Get("q") != "" {
		t.Errorf("unexpected forecast query: %v", fq)
	}
}

func TestFetchCurrentAndForecastMapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("units") != "metric" {
			t.Errorf("expected metric request, got %v", r.URL.Query())
		}
		switch r.URL.Path {
		case "/weather":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"coord":      map[string]any{"lat": 51.5, "lon": -0.1},
				"weather":    []map[string]any{{"id": 800, "main": "Clear", "description": "clear sky", "icon": "01d"}},
				"main":       map[string]any{"temp": 20.5, "feels_like": 19.5, "pressure": 1010, "humidity": 55},
				"wind":       map[string]any{"speed": 4.5, "deg": 180, "gust": 8.2},
				"clouds":     map[string]any{"all": 40.0},
				"visibility": 10000, "dt": 1788000000, "sys": map[string]any{"country": "GB"}, "name": "London",
			})
		case "/forecast":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"city": map[string]any{"name": "London", "timezone": 3600},
				"list": []map[string]any{
					{"dt": 1788000000, "weather": []map[string]any{{"id": 611, "main": "Snow", "description": "light sleet"}}, "main": map[string]any{"temp": 4, "humidity": 80}, "wind": map[string]any{"speed": 3}, "pop": 0.2},
					{"dt": 1788007200, "weather": []map[string]any{{"id": 611, "main": "Snow", "description": "light sleet"}}, "main": map[string]any{"temp": 6, "humidity": 90}, "wind": map[string]any{"speed": 5}, "pop": 0.4},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	lat, lon := 51.5, -0.1
	req := models.WeatherRequest{Lat: &lat, Lon: &lon, Units: "imperial"}

	obs, err := p.FetchCurrent(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 20.5 || !obs.HasFeelsLike || obs.PrecipProb != nil || obs.Visibility != 10 {
		t.Errorf("unexpected observation: %+v", obs)
	}
	if obs.WindGust == nil || *obs.WindGust != 8.2 || obs.CloudCover == nil || *obs.CloudCover != 40 {
		t.Errorf("expected gust/cloud mapped: %+v", obs)
	}
	if obs.Condition != models.ConditionClear || obs.IsDay == nil || !*obs.IsDay {
		t.Errorf("unexpected condition/day: %+v", obs)
	}

	fc, err := p.FetchForecast(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(fc.Days) != 1 {
		t.Fatalf("expected 1 grouped day, got %d", len(fc.Days))
	}
	d := fc.Days[0]
	if d.TempMin != 4 || d.TempMax != 6 || d.PrecipProb != 0.4 || d.Condition != models.ConditionSleet {
		t.Errorf("unexpected grouped day: %+v", d)
	}
	if d.WindSpeed != 5.0 {
		t.Errorf("expected daily max wind speed 5.0, got %v", d.WindSpeed)
	}
	if d.LocalDate != "2026-08-29" {
		t.Errorf("expected LocalDate 2026-08-29, got %q", d.LocalDate)
	}
	wantDate := time.Date(2026, 8, 28, 23, 0, 0, 0, time.UTC) // local midnight at +01:00 for epoch 1788000000
	if !d.Date.Equal(wantDate) {
		t.Errorf("expected date %v, got %v", wantDate, d.Date)
	}
}

func TestConfigured(t *testing.T) {
	if (&Provider{apiKey: ""}).Configured() {
		t.Error("expected unconfigured without key")
	}
	if !(&Provider{apiKey: "key"}).Configured() {
		t.Error("expected configured with key")
	}
}
