// Package visualcrossing implements the WeatherProvider interface for
// Visual Crossing's Timeline Weather API.
package visualcrossing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/providers"
)

const providerName = "visualcrossing"

// Provider is the Visual Crossing implementation of providers.WeatherProvider.
type Provider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// New creates a new Visual Crossing provider.
func New(apiKey, baseURL string) providers.WeatherProvider {
	return &Provider{
		apiKey:  apiKey,
		baseURL: baseURL,
		client:  providers.NewHTTPClient(),
	}
}

func (p *Provider) Name() string { return providerName }

// currentResponse mirrors the Timeline API's response shape with include=current.
type currentResponse struct {
	Latitude          float64     `json:"latitude"`
	Longitude         float64     `json:"longitude"`
	ResolvedAddress   string      `json:"resolvedAddress"`
	Timezone          string      `json:"timezone"`
	CurrentConditions *conditions `json:"currentConditions"`
}

type conditions struct {
	DatetimeEpoch int64    `json:"datetimeEpoch"`
	Temp          float64  `json:"temp"`
	FeelsLike     float64  `json:"feelslike"`
	Humidity      float64  `json:"humidity"`
	Pressure      float64  `json:"pressure"`
	WindSpeed     float64  `json:"windspeed"` // km/h under unitGroup=metric
	WindGust      *float64 `json:"windgust"`
	WindDir       float64  `json:"winddir"`
	Visibility    float64  `json:"visibility"`
	CloudCover    *float64 `json:"cloudcover"`
	Dew           *float64 `json:"dew"`
	UVIndex       *float64 `json:"uvindex"`
	Precip        *float64 `json:"precip"`
	PrecipProb    float64  `json:"precipprob"` // forecast-only per docs; expect 0 for current
	PrecipType    []string `json:"preciptype"`
	Conditions    string   `json:"conditions"`
	Source        string   `json:"source"`
	SunriseEpoch  int64    `json:"sunriseEpoch"`
	SunsetEpoch   int64    `json:"sunsetEpoch"`
}

func (p *Provider) FetchCurrent(ctx context.Context, req models.WeatherRequest) (*models.WeatherObservation, error) {
	raw, err := p.get(ctx, p.buildURL(req, "current"))
	if err != nil {
		return nil, fmt.Errorf("visualcrossing: fetch current: %w", err)
	}

	var parsed currentResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("visualcrossing: decode response: %w", err)
	}
	if parsed.CurrentConditions == nil {
		return nil, fmt.Errorf("visualcrossing: response had no currentConditions")
	}
	cc := parsed.CurrentConditions

	return &models.WeatherObservation{
		Location: models.Location{
			City:      resolveCityName(req.City, parsed.ResolvedAddress),
			Latitude:  parsed.Latitude,
			Longitude: parsed.Longitude,
			Timezone:  parsed.Timezone,
		},
		Provider:     providerName,
		Temperature:  cc.Temp,
		FeelsLike:    cc.FeelsLike,
		HasFeelsLike: true,
		Humidity:     int(cc.Humidity),
		Pressure:     cc.Pressure,
		WindSpeed:    cc.WindSpeed / 3.6, // km/h -> m/s
		WindDir:      int(cc.WindDir),
		WindGust:     scaleKPH(cc.WindGust),
		CloudCover:   cc.CloudCover,
		DewPoint:     cc.Dew,
		Visibility:   cc.Visibility,
		UVIndex:      cc.UVIndex,
		// precipprob is forecast-only per Visual Crossing docs and is 0 on
		// current conditions, so it is intentionally left nil here.
		Condition:   mapConditions(cc.Conditions, cc.PrecipType),
		IsDay:       isDayFromSun(cc.DatetimeEpoch, cc.SunriseEpoch, cc.SunsetEpoch),
		Description: cc.Conditions,
		RawResponse: raw,
		ObservedAt:  time.Unix(cc.DatetimeEpoch, 0).UTC(),
		FetchedAt:   time.Now().UTC(),
	}, nil
}

// dailyResponse mirrors the Timeline API's response shape with include=days.
type dailyResponse struct {
	ResolvedAddress string       `json:"resolvedAddress"`
	Timezone        string       `json:"timezone"`
	Tzoffset        float64      `json:"tzoffset"` // hours from UTC, e.g. 10 for Sydney
	Days            []dailyEntry `json:"days"`
}

type dailyEntry struct {
	Datetime      string   `json:"datetime"`
	DatetimeEpoch int64    `json:"datetimeEpoch"`
	TempMax       float64  `json:"tempmax"`
	TempMin       float64  `json:"tempmin"`
	Humidity      float64  `json:"humidity"`
	WindSpeed     float64  `json:"windspeed"` // km/h under unitGroup=metric
	WindGust      *float64 `json:"windgust"`
	CloudCover    *float64 `json:"cloudcover"`
	Dew           *float64 `json:"dew"`
	UVIndex       *float64 `json:"uvindex"`
	PrecipProb    float64  `json:"precipprob"`
	PrecipType    []string `json:"preciptype"`
	Conditions    string   `json:"conditions"`
	Source        string   `json:"source"`
}

// FetchForecast retrieves the default forecast window (next 15 days) and
// trims it to req.Days if requested.
func (p *Provider) FetchForecast(ctx context.Context, req models.WeatherRequest) (*models.ProviderForecast, error) {
	raw, err := p.get(ctx, p.buildURL(req, "days"))
	if err != nil {
		return nil, fmt.Errorf("visualcrossing: fetch forecast: %w", err)
	}

	var parsed dailyResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("visualcrossing: decode forecast response: %w", err)
	}

	entries := parsed.Days
	if req.Days > 0 && req.Days < len(entries) {
		entries = entries[:req.Days]
	}

	offsetSeconds := int(parsed.Tzoffset * 3600)
	loc := time.UTC
	if parsed.Timezone != "" {
		if l, err := time.LoadLocation(parsed.Timezone); err == nil {
			loc = l
		}
	}
	forecast := &models.ProviderForecast{
		Location:         models.Location{City: resolveCityName(req.City, parsed.ResolvedAddress), Timezone: parsed.Timezone},
		Provider:         providerName,
		RawResponse:      raw,
		FetchedAt:        time.Now().UTC(),
		UTCOffsetSeconds: &offsetSeconds,
	}
	for _, d := range entries {
		var date time.Time
		localDate := d.Datetime
		if d.Datetime != "" {
			if parsedDate, err := time.ParseInLocation("2006-01-02", d.Datetime, loc); err == nil {
				date = parsedDate.UTC()
			}
		}
		if date.IsZero() {
			date = time.Unix(d.DatetimeEpoch, 0).UTC()
			localDate = date.Format("2006-01-02")
		}
		forecast.Days = append(forecast.Days, models.DailyForecast{
			Date:        date,
			LocalDate:   localDate,
			TempMin:     d.TempMin,
			TempMax:     d.TempMax,
			Humidity:    int(d.Humidity),
			WindSpeed:   d.WindSpeed / 3.6,
			PrecipProb:  d.PrecipProb / 100,
			Condition:   mapConditions(d.Conditions, d.PrecipType),
			Description: d.Conditions,
		})
	}
	return forecast, nil
}

// buildURL prefers coordinates for cross-provider consistency, falling back to
// city text; always requests metric units.
func (p *Provider) buildURL(req models.WeatherRequest, include string) string {
	location := req.City
	if req.HasCoordinates() {
		location = fmt.Sprintf("%f,%f", req.LatVal(), req.LonVal())
	}

	params := url.Values{}
	params.Set("key", p.apiKey)
	params.Set("unitGroup", "metric")
	params.Set("include", include)
	params.Set("contentType", "json")
	// p.baseURL already ends in "/timeline" (see VISUALCROSSING_BASE_URL) — don't
	// append it again here, or Visual Crossing's router mis-parses the path.
	return fmt.Sprintf("%s/%s?%s", p.baseURL, url.PathEscape(location), params.Encode())
}

// resolveCityName prefers the request's own city text (already known-good);
// otherwise falls back to Visual Crossing's resolvedAddress — except when
// queried by lat/lon, resolvedAddress just echoes the coordinates back
// rather than reverse-geocoding them, so that case is left empty rather
// than reporting a latitude as a city name.
func resolveCityName(reqCity, resolvedAddress string) string {
	if reqCity != "" {
		return reqCity
	}
	if looksLikeCoordinates(resolvedAddress) {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(resolvedAddress, ",", 2)[0])
}

// looksLikeCoordinates reports whether s contains nothing but digits and
// coordinate punctuation — real place names always contain letters.
func looksLikeCoordinates(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r == '.' || r == ',' || r == '-' || r == ' ') {
			return false
		}
	}
	return true
}

// get performs a GET request and returns the raw response body, treating any
// non-2xx status as an error.
func (p *Provider) get(ctx context.Context, reqURL string) ([]byte, error) {
	return providers.HTTPGet(ctx, p.client, reqURL, nil)
}

// mapCondition normalises Visual Crossing's free-text "conditions" field
// (e.g. "Rain, Partially cloudy") into our shared WeatherCondition enum.
func mapCondition(text string) models.WeatherCondition {
	return mapConditions(text, nil)
}

// mapConditions uses the explicit preciptype array when present (rain, snow,
// freezingrain, ice) to avoid keyword ambiguities around wintry mixtures.
func mapConditions(text string, precipTypes []string) models.WeatherCondition {
	t := strings.ToLower(text)
	if strings.Contains(t, "thunder") {
		return models.ConditionThunder
	}
	hasRain, hasSnow, hasFreezing := false, false, false
	for _, pt := range precipTypes {
		switch strings.ToLower(pt) {
		case "rain":
			hasRain = true
		case "snow":
			hasSnow = true
		case "freezingrain", "ice", "sleet":
			hasFreezing = true
		}
	}
	switch {
	case hasFreezing, strings.Contains(t, "freezing"), strings.Contains(t, "sleet"),
		strings.Contains(t, "ice"), strings.Contains(t, "wintry"):
		return models.ConditionSleet
	case (hasRain && hasSnow) || strings.Contains(t, "mix"):
		return models.ConditionSleet
	case hasSnow || strings.Contains(t, "snow"), strings.Contains(t, "blizzard"):
		return models.ConditionSnow
	case hasRain || strings.Contains(t, "rain"), strings.Contains(t, "drizzle"),
		strings.Contains(t, "shower"):
		return models.ConditionRain
	case strings.Contains(t, "fog"), strings.Contains(t, "mist"), strings.Contains(t, "haze"):
		return models.ConditionFog
	case strings.Contains(t, "overcast"), strings.Contains(t, "cloud"):
		return models.ConditionCloudy
	case strings.Contains(t, "clear"):
		return models.ConditionClear
	default:
		return models.ConditionUnknown
	}
}

func scaleKPH(v *float64) *float64 {
	if v == nil {
		return nil
	}
	return providers.FloatPtr(*v / 3.6)
}

// isDayFromSun derives day/night from the observation time against that
// day's sunrise/sunset — Visual Crossing's icon field only distinguishes
// day/night for a couple of conditions (clear, partly-cloudy), so the raw
// sun times are the reliable signal.
func isDayFromSun(observedAt, sunrise, sunset int64) *bool {
	if sunrise == 0 && sunset == 0 {
		return nil
	}
	isDay := observedAt >= sunrise && observedAt < sunset
	return &isDay
}

// hourlyResponse mirrors the Timeline API's response shape with
// include=hours: hourly readings nested inside each day.
type hourlyResponse struct {
	ResolvedAddress string  `json:"resolvedAddress"`
	Tzoffset        float64 `json:"tzoffset"`
	Days            []struct {
		Hours []hourEntry `json:"hours"`
	} `json:"days"`
}

type hourEntry struct {
	DatetimeEpoch int64    `json:"datetimeEpoch"`
	Temp          float64  `json:"temp"`
	PrecipProb    float64  `json:"precipprob"`
	PrecipType    []string `json:"preciptype"`
	Conditions    string   `json:"conditions"`
}

// FetchHourly retrieves hourly data for the default forecast window (Visual
// Crossing nests hours inside each day; this flattens them into one list).
func (p *Provider) FetchHourly(ctx context.Context, req models.WeatherRequest) (*models.ProviderHourlyForecast, error) {
	raw, err := p.get(ctx, p.buildURL(req, "hours"))
	if err != nil {
		return nil, fmt.Errorf("visualcrossing: fetch hourly: %w", err)
	}

	var parsed hourlyResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("visualcrossing: decode hourly response: %w", err)
	}

	offsetSeconds := int(parsed.Tzoffset * 3600)
	hourly := &models.ProviderHourlyForecast{
		Location:         models.Location{City: resolveCityName(req.City, parsed.ResolvedAddress)},
		Provider:         providerName,
		RawResponse:      raw,
		FetchedAt:        time.Now().UTC(),
		UTCOffsetSeconds: &offsetSeconds,
	}
	for _, d := range parsed.Days {
		for _, h := range d.Hours {
			hourly.Hours = append(hourly.Hours, models.HourlyForecast{
				Time:        time.Unix(h.DatetimeEpoch, 0).UTC(),
				Temperature: h.Temp,
				PrecipProb:  h.PrecipProb / 100,
				Condition:   mapConditions(h.Conditions, h.PrecipType),
				Description: h.Conditions,
			})
		}
	}
	return hourly, nil
}

func (p *Provider) Configured() bool {
	return p.apiKey != ""
}
