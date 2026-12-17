package weatherapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func TestMapCondition(t *testing.T) {
	cases := map[string]models.WeatherCondition{
		"Thunderstorm":       models.ConditionThunder,
		"Light sleet":        models.ConditionSleet,
		"Patchy snow nearby": models.ConditionSnow,
		"Light rain":         models.ConditionRain,
		"Mist":               models.ConditionFog,
		"Overcast":           models.ConditionCloudy,
		"Sunny":              models.ConditionClear,
		"Something odd":      models.ConditionUnknown,
	}
	for text, want := range cases {
		if got := mapCondition(text); got != want {
			t.Errorf("mapCondition(%q) = %s, want %s", text, got, want)
		}
	}
}

func TestFetchCurrentAlwaysMetricAndPrefersCoords(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "10.000000,20.000000" {
			t.Errorf("expected coordinate q, got %q", r.URL.Query().Get("q"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"name": "Rome", "country": "Italy", "lat": 10.0, "lon": 20.0, "tz_id": "Europe/Rome"},
			"current": map[string]any{
				"last_updated_epoch": 1788000000, "temp_c": 20.0, "temp_f": 68.0,
				"is_day": 1, "condition": map[string]any{"text": "Sunny", "code": 1000},
				"wind_kph": 36.0, "wind_mph": 22.0, "wind_degree": 90, "pressure_mb": 1010,
				"humidity": 50, "feelslike_c": 19.0, "feelslike_f": 66.0, "vis_km": 10.0, "vis_miles": 6.0, "uv": 4,
			},
		})
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	lat, lon := 10.0, 20.0
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{
		City: "Rome", Lat: &lat, Lon: &lon, Units: "imperial",
	})
	if err != nil {
		t.Fatal(err)
	}
	if obs.Temperature != 20.0 || obs.FeelsLike != 19.0 {
		t.Errorf("expected canonical Celsius values, got temp=%v feels=%v", obs.Temperature, obs.FeelsLike)
	}
	if obs.WindSpeed != 10.0 || obs.Visibility != 10.0 {
		t.Errorf("expected canonical m/s and km, got wind=%v vis=%v", obs.WindSpeed, obs.Visibility)
	}
	if !obs.HasFeelsLike || obs.PrecipProb != nil {
		t.Errorf("unexpected optional fields: %+v", obs)
	}
}

func TestForecastAndHourlyAlwaysMetric(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"name": "Rome"},
			"forecast": map[string]any{
				"forecastday": []map[string]any{
					{
						"date_epoch": 1788000000,
						"day": map[string]any{
							"maxtemp_c": 26.0, "maxtemp_f": 78.8, "mintemp_c": 15.0, "mintemp_f": 59.0,
							"avghumidity": 60.0, "maxwind_kph": 36.0, "maxwind_mph": 22.0,
							"daily_chance_of_rain": 40.0, "condition": map[string]any{"text": "Sunny"},
						},
						"hour": []map[string]any{
							{"time_epoch": 1788000000, "temp_c": 18.0, "temp_f": 64.4, "chance_of_rain": 30.0, "condition": map[string]any{"text": "Clear"}},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	req := models.WeatherRequest{City: "Rome", Units: "imperial", Days: 1}

	fc, err := p.FetchForecast(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(fc.Days) != 1 || fc.Days[0].TempMax != 26.0 || fc.Days[0].TempMin != 15.0 || fc.Days[0].WindSpeed != 10.0 || fc.Days[0].PrecipProb != 0.4 {
		t.Errorf("unexpected daily mapping: %+v", fc.Days)
	}

	hf, err := p.FetchHourly(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(hf.Hours) != 1 || hf.Hours[0].Temperature != 18.0 || hf.Hours[0].PrecipProb != 0.3 {
		t.Errorf("unexpected hourly mapping: %+v", hf.Hours)
	}
}
