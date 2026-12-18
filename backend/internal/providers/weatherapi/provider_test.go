package weatherapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
		"Blizzard":           models.ConditionSnow,
		"Freezing drizzle":   models.ConditionSleet,
		"Freezing rain":      models.ConditionSleet,
		"Dust storm":         models.ConditionFog,
		"Smoke":              models.ConditionFog,
		"Something odd":      models.ConditionUnknown,
	}
	for text, want := range cases {
		if got := mapCondition(0, text); got != want {
			t.Errorf("mapCondition(0, %q) = %s, want %s", text, got, want)
		}
	}
}

func TestMapConditionCodes(t *testing.T) {
	cases := map[int]models.WeatherCondition{
		1000: models.ConditionClear,
		1003: models.ConditionCloudy,
		1018: models.ConditionFog,
		1087: models.ConditionThunder,
		1117: models.ConditionSnow,  // Blizzard
		1168: models.ConditionSleet, // Freezing drizzle
		1198: models.ConditionSleet, // Light freezing rain
		1210: models.ConditionSnow,
		1237: models.ConditionSleet, // Ice pellets
		1279: models.ConditionThunder,
	}
	for code, want := range cases {
		if got := mapCondition(code, "ignored"); got != want {
			t.Errorf("mapCondition(%d) = %s, want %s", code, got, want)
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
				"gust_kph": 54.0, "cloud": 25, "dewpoint_c": 11.5, "precip_mm": 0.2,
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
	if obs.WindGust == nil || *obs.WindGust != 15.0 || obs.CloudCover == nil || *obs.CloudCover != 25 || obs.DewPoint == nil || *obs.DewPoint != 11.5 {
		t.Errorf("expected gust/cloud/dewpoint mapped: %+v", obs)
	}
	if obs.UVIndex == nil || *obs.UVIndex != 4 {
		t.Errorf("expected UV mapped: %v", obs.UVIndex)
	}
}

func TestForecastAndHourlyCombineSnowChanceAndLocalDates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"name": "Rome", "country": "Italy", "tz_id": "Europe/Rome"},
			"forecast": map[string]any{
				"forecastday": []map[string]any{
					{
						"date":       "2026-09-07",
						"date_epoch": 1788734400,
						"day": map[string]any{
							"maxtemp_c": 26.0, "maxtemp_f": 78.8, "mintemp_c": 15.0, "mintemp_f": 59.0,
							"avghumidity": 60.0, "maxwind_kph": 36.0, "maxwind_mph": 22.0,
							"daily_chance_of_rain": 0.0, "daily_chance_of_snow": 80.0,
							"condition": map[string]any{"text": "Patchy light snow", "code": 1210},
						},
						"hour": []map[string]any{
							{
								"time_epoch": 1788734400, "temp_c": 18.0, "temp_f": 64.4,
								"chance_of_rain": 0.0, "chance_of_snow": 70.0,
								"condition": map[string]any{"text": "Light snow", "code": 1213},
							},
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
	if len(fc.Days) != 1 {
		t.Fatalf("expected 1 day, got %d", len(fc.Days))
	}
	day := fc.Days[0]
	if day.TempMax != 26.0 || day.TempMin != 15.0 || day.WindSpeed != 10.0 {
		t.Errorf("unexpected daily mapping: %+v", day)
	}
	if day.PrecipProb != 0.8 {
		t.Errorf("expected combined snow probability 0.8, got %v", day.PrecipProb)
	}
	if day.Condition != models.ConditionSnow {
		t.Errorf("expected snow condition, got %s", day.Condition)
	}
	if day.LocalDate != "2026-09-07" {
		t.Errorf("expected LocalDate 2026-09-07, got %q", day.LocalDate)
	}
	wantDate := time.Date(2026, 9, 6, 22, 0, 0, 0, time.UTC) // local midnight CEST (+02:00)
	if !day.Date.Equal(wantDate) {
		t.Errorf("expected date %v, got %v", wantDate, day.Date)
	}
	if fc.Location.Timezone != "Europe/Rome" {
		t.Errorf("expected timezone Europe/Rome, got %q", fc.Location.Timezone)
	}

	hf, err := p.FetchHourly(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(hf.Hours) != 1 || hf.Hours[0].PrecipProb != 0.7 || hf.Hours[0].Condition != models.ConditionSnow {
		t.Errorf("unexpected hourly mapping: %+v", hf.Hours)
	}
}
