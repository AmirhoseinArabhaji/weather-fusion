package openmeteo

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

func TestMapWMOCode(t *testing.T) {
	cases := map[int]models.WeatherCondition{
		0:  models.ConditionClear,
		2:  models.ConditionCloudy,
		45: models.ConditionFog,
		56: models.ConditionSleet,
		61: models.ConditionRain,
		71: models.ConditionSnow,
		95: models.ConditionThunder,
		99: models.ConditionThunder,
		-1: models.ConditionUnknown,
	}
	for code, want := range cases {
		if got := mapWMOCode(code); got != want {
			t.Errorf("mapWMOCode(%d) = %s, want %s", code, got, want)
		}
	}
}

func TestBuildURLsUseCanonicalMetricUnits(t *testing.T) {
	p := &Provider{baseURL: "https://example.test/v1"}
	u, err := url.Parse(p.buildDailyURL(10, 20, 5))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("temperature_unit") != "celsius" || q.Get("wind_speed_unit") != "ms" {
		t.Errorf("expected canonical metric units, got temp=%q wind=%q", q.Get("temperature_unit"), q.Get("wind_speed_unit"))
	}
	if !contains(q.Get("daily"), "relative_humidity_2m_mean") {
		t.Errorf("daily query missing humidity: %s", q.Get("daily"))
	}
	if q.Get("forecast_days") != "5" || q.Get("timezone") != "auto" {
		t.Errorf("unexpected daily query: %v", q)
	}

	cu, _ := url.Parse(p.buildCurrentURL(10, 20))
	cq := cu.Query()
	if cq.Get("temperature_unit") != "celsius" || cq.Get("wind_speed_unit") != "ms" {
		t.Errorf("current query not canonical metric: %v", cq)
	}
	for _, field := range []string{"cloud_cover", "dew_point_2m", "precipitation_probability", "wind_gusts_10m"} {
		if !contains(cq.Get("current"), field) {
			t.Errorf("current query missing %s: %s", field, cq.Get("current"))
		}
	}
	hu, _ := url.Parse(p.buildHourlyURL(10, 20, 24))
	if hu.Query().Get("wind_speed_unit") != "ms" {
		t.Errorf("hourly query missing canonical wind unit: %v", hu.Query())
	}
}

func TestFetchForecastMapsHumidityAndLocalDates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("temperature_unit") != "celsius" || q.Get("wind_speed_unit") != "ms" {
			t.Errorf("unexpected units in request: %v", q)
		}
		if !contains(q.Get("daily"), "relative_humidity_2m_mean") {
			t.Errorf("request missing humidity field: %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"timezone":           "Europe/Rome",
			"utc_offset_seconds": 7200,
			"daily": map[string]any{
				"time":                          []string{"2026-09-07", "2026-09-08"},
				"weather_code":                  []int{0, 61},
				"temperature_2m_max":            []float64{25, 22},
				"temperature_2m_min":            []float64{15, 13},
				"relative_humidity_2m_mean":     []float64{55, 70},
				"precipitation_probability_max": []int{20, 80},
				"wind_speed_10m_max":            []float64{3, 5},
			},
		})
	}))
	defer srv.Close()

	p := &Provider{baseURL: srv.URL, client: srv.Client()}
	lat, lon := 45.4, 11.9
	req := models.WeatherRequest{Lat: &lat, Lon: &lon, Units: "imperial", Days: 2}
	fc, err := p.FetchForecast(context.Background(), req)
	if err != nil {
		t.Fatalf("FetchForecast failed: %v", err)
	}
	if len(fc.Days) != 2 {
		t.Fatalf("expected 2 days, got %d", len(fc.Days))
	}
	if fc.Days[0].Humidity != 55 || fc.Days[1].Humidity != 70 {
		t.Errorf("expected mapped humidity 55/70, got %d/%d", fc.Days[0].Humidity, fc.Days[1].Humidity)
	}
	wantDate := time.Date(2026, 9, 6, 22, 0, 0, 0, time.UTC) // local midnight at +02:00
	if !fc.Days[0].Date.Equal(wantDate) {
		t.Errorf("expected local-midnight instant %v, got %v", wantDate, fc.Days[0].Date)
	}
	if fc.UTCOffsetSeconds == nil || *fc.UTCOffsetSeconds != 7200 {
		t.Errorf("expected UTC offset 7200, got %v", fc.UTCOffsetSeconds)
	}
	if fc.Days[0].LocalDate != "2026-09-07" {
		t.Errorf("expected LocalDate 2026-09-07, got %q", fc.Days[0].LocalDate)
	}
	if fc.Days[1].Condition != models.ConditionRain || fc.Days[1].PrecipProb != 0.8 {
		t.Errorf("unexpected second day: %+v", fc.Days[1])
	}
}

func TestFetchCurrentMapsObservedAtAndCoordinates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"latitude": 45.4, "longitude": 11.9, "timezone": "Europe/Rome", "utc_offset_seconds": 7200,
			"current": map[string]any{
				"time": "2026-09-07T12:00", "temperature_2m": 21.5, "relative_humidity_2m": 60,
				"apparent_temperature": 22.0, "weather_code": 0, "wind_speed_10m": 4.0,
				"wind_direction_10m": 180, "pressure_msl": 1012, "visibility": 15000, "is_day": 1,
				"wind_gusts_10m": 9.5, "cloud_cover": 35, "dew_point_2m": 12.5,
				"precipitation_probability": 43,
			},
		})
	}))
	defer srv.Close()

	p := &Provider{baseURL: srv.URL, client: srv.Client()}
	lat, lon := 45.4, 11.9
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{Lat: &lat, Lon: &lon})
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC)
	if !obs.ObservedAt.Equal(want) {
		t.Errorf("expected observed_at %v, got %v", want, obs.ObservedAt)
	}
	if obs.Temperature != 21.5 || !obs.HasFeelsLike || obs.Visibility != 15 {
		t.Errorf("unexpected observation mapping: %+v", obs)
	}
	if obs.PrecipProb == nil || *obs.PrecipProb != 0.43 {
		t.Errorf("expected real precipitation probability 0.43, got %v", obs.PrecipProb)
	}
	if obs.WindGust == nil || *obs.WindGust != 9.5 || obs.CloudCover == nil || *obs.CloudCover != 35 || obs.DewPoint == nil || *obs.DewPoint != 12.5 {
		t.Errorf("expected gust/cloud/dewpoint mapped, got %+v", obs)
	}
	if obs.IsDay == nil || !*obs.IsDay {
		t.Errorf("expected is_day true")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
