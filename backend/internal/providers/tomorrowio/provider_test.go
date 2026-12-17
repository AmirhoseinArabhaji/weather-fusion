package tomorrowio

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
	p := &Provider{apiKey: "k", baseURL: "https://example.test/v4"}
	lat, lon := 10.0, 20.0
	req := models.WeatherRequest{City: "Rome", Lat: &lat, Lon: &lon, Units: "imperial"}
	u, err := url.Parse(p.buildURL(req, "realtime", ""))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("units") != "metric" || q.Get("location") != "10.000000,20.000000" {
		t.Errorf("unexpected query: %v", q)
	}
	if u.Path != "/v4/weather/realtime" {
		t.Errorf("unexpected path: %q", u.Path)
	}
}

func TestFetchCurrentMapsPrecipAndFeelsLike(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"time": "2026-09-07T12:00:00Z",
				"values": map[string]any{
					"temperature": 21.0, "temperatureApparent": 22.0, "humidity": 50.0,
					"pressureSeaLevel": 1015.0, "windSpeed": 3.0, "windDirection": 90.0,
					"visibility": 16.0, "precipitationProbability": 40.0, "weatherCode": 1000,
				},
			},
			"location": map[string]any{"lat": 10.0, "lon": 20.0},
		})
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	lat, lon := 10.0, 20.0
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{Lat: &lat, Lon: &lon, Units: "imperial"})
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 21.0 || !obs.HasFeelsLike || obs.Condition != models.ConditionClear {
		t.Errorf("unexpected observation: %+v", obs)
	}
	if obs.PrecipProb == nil || *obs.PrecipProb != 0.4 {
		t.Errorf("expected real precipitation probability 0.4, got %v", obs.PrecipProb)
	}
}

func TestMapWeatherCode(t *testing.T) {
	cases := map[int]models.WeatherCondition{
		1000: models.ConditionClear,
		1101: models.ConditionCloudy,
		2000: models.ConditionFog,
		4001: models.ConditionRain,
		5000: models.ConditionSnow,
		6001: models.ConditionSleet,
		7000: models.ConditionSleet,
		8000: models.ConditionThunder,
	}
	for code, want := range cases {
		if got := mapWeatherCode(code); got != want {
			t.Errorf("mapWeatherCode(%d) = %s, want %s", code, got, want)
		}
	}
}
