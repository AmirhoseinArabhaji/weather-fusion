package visualcrossing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func TestBuildURLPrefersCoordinatesAndMetric(t *testing.T) {
	p := &Provider{apiKey: "k", baseURL: "https://example.test/timeline"}
	lat, lon := 51.5, -0.1
	req := models.WeatherRequest{City: "London", Lat: &lat, Lon: &lon, Units: "imperial"}
	raw := p.buildURL(req, "current")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("unitGroup") != "metric" {
		t.Errorf("expected metric unitGroup, got %q", u.Query().Get("unitGroup"))
	}
	if u.Path != "/timeline/51.500000,-0.100000" {
		t.Errorf("expected coordinates path, got %q", u.Path)
	}
}

func TestResolveCityName(t *testing.T) {
	if got := resolveCityName("London", "Whatever"); got != "London" {
		t.Errorf("expected request city, got %q", got)
	}
	if got := resolveCityName("", "51.5,-0.1"); got != "" {
		t.Errorf("expected empty city for coordinate address, got %q", got)
	}
	if got := resolveCityName("", "Padova, Veneto, Italy"); got != "Padova" {
		t.Errorf("expected resolved address city, got %q", got)
	}
}

func TestFetchCurrentCanonicalUnitsAndPrecipNil(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("unitGroup") != "metric" {
			t.Errorf("expected metric request, got %v", r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"latitude": 51.5, "longitude": -0.1, "resolvedAddress": "London, England", "timezone": "Europe/London",
			"currentConditions": map[string]any{
				"datetimeEpoch": 1788000000, "temp": 20.0, "feelslike": 19.0, "humidity": 55.0,
				"pressure": 1010.0, "windspeed": 18.0, "winddir": 180.0, "visibility": 10.0,
				"precipprob": 0.0, "conditions": "Partially cloudy",
				"sunriseEpoch": 1787950000, "sunsetEpoch": 1788001000,
			},
		})
	}))
	defer srv.Close()

	p := &Provider{apiKey: "k", baseURL: srv.URL, client: srv.Client()}
	lat, lon := 51.5, -0.1
	obs, err := p.FetchCurrent(context.Background(), models.WeatherRequest{City: "London", Lat: &lat, Lon: &lon, Units: "imperial"})
	if err != nil {
		t.Fatal(err)
	}
	if obs.WindSpeed != 5.0 {
		t.Errorf("expected km/h converted to 5 m/s, got %v", obs.WindSpeed)
	}
	if obs.PrecipProb != nil {
		t.Errorf("current precipprob is unreliable and should be nil, got %v", *obs.PrecipProb)
	}
	if !obs.HasFeelsLike || obs.Condition != models.ConditionCloudy {
		t.Errorf("unexpected observation: %+v", obs)
	}
	if obs.IsDay == nil || !*obs.IsDay {
		t.Errorf("expected daytime from sunrise/sunset, got %v", obs.IsDay)
	}
}

func TestMapCondition(t *testing.T) {
	if mapCondition("Rain, Partially cloudy") != models.ConditionRain {
		t.Errorf("unexpected rain mapping")
	}
	if mapCondition("Thunderstorm") != models.ConditionThunder {
		t.Errorf("unexpected thunder mapping")
	}
}
