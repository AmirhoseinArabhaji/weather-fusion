// Package metno implements the WeatherProvider interface for MET Norway's
// Locationforecast API, a free weather API that requires no API key.
package metno

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/providers"
	"github.com/amirhosein/weather-fusion/internal/providers/geocode"
)

const providerName = "met.no"

// Provider is the MET Norway implementation of providers.WeatherProvider.
// Uses the "compact" Locationforecast variant (no separate daily/hourly
// endpoints — one timeseries covers both, at 1h resolution for the first
// ~2.5 days then 6h resolution out to ~9 days).
type Provider struct {
	baseURL   string
	userAgent string
	client    *http.Client
}

// New creates a new MET Norway provider. MET Norway needs no key, only an
// identifying User-Agent (required by their terms of service, or requests get
// a 403).
func New(baseURL, userAgent string) providers.WeatherProvider {
	return &Provider{
		baseURL:   baseURL,
		userAgent: userAgent,
		client:    providers.NewHTTPClient(),
	}
}

func (p *Provider) Name() string { return providerName }

type forecastResponse struct {
	Properties struct {
		Timeseries []timeseriesEntry `json:"timeseries"`
	} `json:"properties"`
}

type timeseriesEntry struct {
	Time string `json:"time"`
	Data struct {
		Instant struct {
			Details instantDetails `json:"details"`
		} `json:"instant"`
		Next1Hours  *periodForecast `json:"next_1_hours"`
		Next6Hours  *periodForecast `json:"next_6_hours"`
		Next12Hours *periodForecast `json:"next_12_hours"`
	} `json:"data"`
}

type instantDetails struct {
	AirTemperature         float64  `json:"air_temperature"`
	ApparentAirTemperature *float64 `json:"apparent_air_temperature"`
	RelativeHumidity       float64  `json:"relative_humidity"`
	WindSpeed              float64  `json:"wind_speed"`
	WindSpeedOfGust        *float64 `json:"wind_speed_of_gust"`
	WindFromDirection      float64  `json:"wind_from_direction"`
	AirPressureAtSeaLevel  float64  `json:"air_pressure_at_sea_level"`
	CloudAreaFraction      float64  `json:"cloud_area_fraction"`
	DewPointTemperature    *float64 `json:"dew_point_temperature"`
}

type periodForecast struct {
	Summary struct {
		SymbolCode       string `json:"symbol_code"`
		SymbolConfidence string `json:"symbol_confidence"`
	} `json:"summary"`
	Details struct {
		PrecipitationAmount        float64  `json:"precipitation_amount"`
		PrecipitationAmountMin     *float64 `json:"precipitation_amount_min"`
		PrecipitationAmountMax     *float64 `json:"precipitation_amount_max"`
		ProbabilityOfPrecipitation *float64 `json:"probability_of_precipitation"`
		ProbabilityOfThunder       *float64 `json:"probability_of_thunder"`
		AirTemperatureMax          *float64 `json:"air_temperature_max"`
		AirTemperatureMin          *float64 `json:"air_temperature_min"`
	} `json:"details"`
}

// symbolCode returns whichever period summary is present, preferring the
// shortest window (most specific to "now").
func (e timeseriesEntry) symbolCode() string {
	for _, p := range []*periodForecast{e.Data.Next1Hours, e.Data.Next6Hours, e.Data.Next12Hours} {
		if p != nil && p.Summary.SymbolCode != "" {
			return p.Summary.SymbolCode
		}
	}
	return ""
}

// precipAmount returns the forecast precipitation for the shortest available
// window (mm).
func (e timeseriesEntry) precipAmount() float64 {
	for _, p := range []*periodForecast{e.Data.Next1Hours, e.Data.Next6Hours, e.Data.Next12Hours} {
		if p != nil {
			return p.Details.PrecipitationAmount
		}
	}
	return 0
}

// probOfPrecip returns the provider-reported precipitation probability (0-1)
// from the shortest available period, when present. The complete endpoint
// exposes real probabilities; compact-style responses fall back to ok=false.
func (e timeseriesEntry) probOfPrecip() (float64, bool) {
	for _, p := range []*periodForecast{e.Data.Next1Hours, e.Data.Next6Hours, e.Data.Next12Hours} {
		if p != nil && p.Details.ProbabilityOfPrecipitation != nil {
			return *p.Details.ProbabilityOfPrecipitation / 100, true
		}
	}
	return 0, false
}

// maxProb returns the highest reported precipitation probability across the
// available periods (used for daily precipitation probability aggregation).
func (e timeseriesEntry) maxProb() (float64, bool) {
	var best float64
	var ok bool
	for _, p := range []*periodForecast{e.Data.Next1Hours, e.Data.Next6Hours, e.Data.Next12Hours} {
		if p != nil && p.Details.ProbabilityOfPrecipitation != nil {
			v := *p.Details.ProbabilityOfPrecipitation / 100
			if !ok || v > best {
				best, ok = v, true
			}
		}
	}
	return best, ok
}

// probPtr returns a pointer to the real probability when present.
func (e timeseriesEntry) probPtr() *float64 {
	if p, ok := e.probOfPrecip(); ok {
		return providers.FloatPtr(p)
	}
	return nil
}

func (p *Provider) FetchCurrent(ctx context.Context, req models.WeatherRequest) (*models.WeatherObservation, error) {
	lat, lon, city, err := p.resolveLocation(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("metno: %w", err)
	}

	raw, err := p.get(ctx, p.buildURL(lat, lon, req.Elevation))
	if err != nil {
		return nil, fmt.Errorf("metno: fetch current: %w", err)
	}

	var parsed forecastResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("metno: decode response: %w", err)
	}
	if len(parsed.Properties.Timeseries) == 0 {
		return nil, fmt.Errorf("metno: empty timeseries")
	}
	entry := parsed.Properties.Timeseries[0]
	d := entry.Data.Instant.Details

	observedAt, err := time.Parse(time.RFC3339, entry.Time)
	if err != nil {
		observedAt = time.Now().UTC()
	}

	feelsLike := d.AirTemperature
	hasFeelsLike := false
	if d.ApparentAirTemperature != nil {
		feelsLike = *d.ApparentAirTemperature
		hasFeelsLike = true
	}

	return &models.WeatherObservation{
		Location: models.Location{
			City:      city,
			Latitude:  lat,
			Longitude: lon,
		},
		Provider:     providerName,
		Temperature:  d.AirTemperature,
		FeelsLike:    feelsLike,
		HasFeelsLike: hasFeelsLike,
		Humidity:     int(d.RelativeHumidity),
		Pressure:     d.AirPressureAtSeaLevel,
		WindSpeed:    d.WindSpeed,
		WindDir:      int(d.WindFromDirection),
		WindGust:     d.WindSpeedOfGust,
		CloudCover:   providers.FloatPtr(d.CloudAreaFraction),
		DewPoint:     d.DewPointTemperature,
		PrecipProb:   entry.probPtr(),
		Condition:    mapSymbolCode(entry.symbolCode()),
		IsDay:        symbolIsDay(entry.symbolCode()),
		Description:  describeSymbolCode(entry.symbolCode()),
		RawResponse:  raw,
		ObservedAt:   observedAt,
		FetchedAt:    time.Now().UTC(),
	}, nil
}

// FetchForecast derives a daily forecast by grouping the complete timeseries
// by local calendar date (using the resolved request timezone when known).
func (p *Provider) FetchForecast(ctx context.Context, req models.WeatherRequest) (*models.ProviderForecast, error) {
	lat, lon, city, err := p.resolveLocation(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("metno: %w", err)
	}

	raw, err := p.get(ctx, p.buildURL(lat, lon, req.Elevation))
	if err != nil {
		return nil, fmt.Errorf("metno: fetch forecast: %w", err)
	}

	var parsed forecastResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("metno: decode forecast response: %w", err)
	}

	loc := time.UTC
	if req.Timezone != "" {
		if l, err := time.LoadLocation(req.Timezone); err == nil {
			loc = l
		}
	}

	type dayAccum struct {
		date              time.Time
		localDate         string
		tempMin, tempMax  float64
		windMax           float64
		humiditySum       float64
		precipSum         float64
		precipProbMax     float64
		hasProb           bool
		count             int
		noonSymbol        string
		noonDistanceHours float64
	}
	days := map[string]*dayAccum{}
	var order []string

	for _, e := range parsed.Properties.Timeseries {
		t, err := time.Parse(time.RFC3339, e.Time)
		if err != nil {
			continue
		}
		local := t.In(loc)
		key := local.Format("2006-01-02")
		d := e.Data.Instant.Details
		acc, ok := days[key]
		if !ok {
			localMidnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
			acc = &dayAccum{
				date:              localMidnight.UTC(),
				localDate:         key,
				tempMin:           d.AirTemperature,
				tempMax:           d.AirTemperature,
				windMax:           d.WindSpeed,
				noonDistanceHours: 999,
			}
			days[key] = acc
			order = append(order, key)
		}
		if d.AirTemperature < acc.tempMin {
			acc.tempMin = d.AirTemperature
		}
		if d.AirTemperature > acc.tempMax {
			acc.tempMax = d.AirTemperature
		}
		// The complete endpoint includes 6-hour min/max temperatures; use them
		// so sparse medium-range entries don't miss daily extremes.
		if e.Data.Next6Hours != nil {
			if mx := e.Data.Next6Hours.Details.AirTemperatureMax; mx != nil && *mx > acc.tempMax {
				acc.tempMax = *mx
			}
			if mn := e.Data.Next6Hours.Details.AirTemperatureMin; mn != nil && *mn < acc.tempMin {
				acc.tempMin = *mn
			}
		}
		if d.WindSpeed > acc.windMax {
			acc.windMax = d.WindSpeed
		}
		acc.humiditySum += d.RelativeHumidity
		acc.precipSum += e.precipAmount()
		if prob, ok := e.maxProb(); ok {
			acc.hasProb = true
			if prob > acc.precipProbMax {
				acc.precipProbMax = prob
			}
		}
		acc.count++

		distFromNoon := absFloat(float64(local.Hour()) - 12)
		if code := e.symbolCode(); code != "" && distFromNoon < acc.noonDistanceHours {
			acc.noonSymbol = code
			acc.noonDistanceHours = distFromNoon
		}
	}

	sort.Strings(order)
	if req.Days > 0 && req.Days < len(order) {
		order = order[:req.Days]
	}

	anyProb := false
	for _, key := range order {
		if days[key].hasProb {
			anyProb = true
			break
		}
	}
	forecast := &models.ProviderForecast{
		Location:           models.Location{City: city},
		Provider:           providerName,
		RawResponse:        raw,
		FetchedAt:          time.Now().UTC(),
		PrecipProbIsBinary: !anyProb,
	}
	for _, key := range order {
		acc := days[key]
		precipProb := acc.precipProbMax
		if !anyProb {
			precipProb = boolToProb(acc.precipSum > 0)
		} else if !acc.hasProb {
			precipProb = boolToProb(acc.precipSum > 0)
		}
		forecast.Days = append(forecast.Days, models.DailyForecast{
			Date:        acc.date,
			LocalDate:   acc.localDate,
			TempMin:     acc.tempMin,
			TempMax:     acc.tempMax,
			Humidity:    int(acc.humiditySum / float64(acc.count)),
			WindSpeed:   acc.windMax,
			PrecipProb:  precipProb,
			Condition:   mapSymbolCode(acc.noonSymbol),
			Description: describeSymbolCode(acc.noonSymbol),
		})
	}
	return forecast, nil
}

func (p *Provider) FetchHourly(ctx context.Context, req models.WeatherRequest) (*models.ProviderHourlyForecast, error) {
	lat, lon, city, err := p.resolveLocation(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("metno: %w", err)
	}

	raw, err := p.get(ctx, p.buildURL(lat, lon, req.Elevation))
	if err != nil {
		return nil, fmt.Errorf("metno: fetch hourly: %w", err)
	}

	var parsed forecastResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("metno: decode hourly response: %w", err)
	}

	anyProb := false
	for _, e := range parsed.Properties.Timeseries {
		if _, ok := e.probOfPrecip(); ok {
			anyProb = true
			break
		}
	}
	hourly := &models.ProviderHourlyForecast{
		Location:           models.Location{City: city},
		Provider:           providerName,
		RawResponse:        raw,
		FetchedAt:          time.Now().UTC(),
		PrecipProbIsBinary: !anyProb,
	}
	for _, e := range parsed.Properties.Timeseries {
		t, err := time.Parse(time.RFC3339, e.Time)
		if err != nil {
			continue
		}
		prob, ok := e.probOfPrecip()
		if !ok {
			prob = boolToProb(e.precipAmount() > 0)
		}
		hourly.Hours = append(hourly.Hours, models.HourlyForecast{
			Time:        t,
			Temperature: e.Data.Instant.Details.AirTemperature,
			PrecipProb:  prob,
			Condition:   mapSymbolCode(e.symbolCode()),
			Description: describeSymbolCode(e.symbolCode()),
		})
	}
	return hourly, nil
}

// resolveLocation prefers req.Lat/Lon; falls back to geocoding req.City via
// the same free Open-Meteo endpoint the openmeteo provider uses.
func (p *Provider) resolveLocation(ctx context.Context, req models.WeatherRequest) (lat, lon float64, city string, err error) {
	if req.HasCoordinates() {
		return req.LatVal(), req.LonVal(), req.City, nil
	}
	if req.City == "" {
		return 0, 0, "", fmt.Errorf("city or lat/lon required")
	}

	r, err := geocode.Resolve(ctx, p.client, req.City)
	if err != nil {
		return 0, 0, "", err
	}
	return r.Lat, r.Lon, r.Name, nil
}

func (p *Provider) buildURL(lat, lon float64, altitude *float64) string {
	params := url.Values{}
	params.Set("lat", fmt.Sprintf("%.4f", lat))
	params.Set("lon", fmt.Sprintf("%.4f", lon))
	if altitude != nil {
		params.Set("altitude", fmt.Sprintf("%.0f", *altitude))
	}
	return fmt.Sprintf("%s/complete?%s", p.baseURL, params.Encode())
}

// get performs a GET request and returns the raw response body, treating any
// non-2xx status as an error. A custom User-Agent is mandatory — MET Norway
// returns 403 without one.
func (p *Provider) get(ctx context.Context, reqURL string) ([]byte, error) {
	return providers.HTTPGet(ctx, p.client, reqURL, map[string]string{"User-Agent": p.userAgent})
}

// mapSymbolCode normalises MET Norway's symbol_code (e.g. "clearsky_day",
// "lightrainshowersandthunder_night") into our shared WeatherCondition enum.
// Codes are suffixed with _day/_night/_polartwilight, so this matches on
// substrings rather than exact values.
func mapSymbolCode(code string) models.WeatherCondition {
	switch {
	case code == "":
		return models.ConditionUnknown
	case strings.Contains(code, "thunder"):
		return models.ConditionThunder
	case strings.Contains(code, "snow"):
		return models.ConditionSnow
	case strings.Contains(code, "sleet"):
		return models.ConditionSleet
	case strings.Contains(code, "rain"):
		return models.ConditionRain
	case strings.Contains(code, "fog"):
		return models.ConditionFog
	case strings.Contains(code, "cloudy"):
		return models.ConditionCloudy
	case strings.HasPrefix(code, "fair"):
		return models.ConditionClear // mostly clear, a few clouds
	case strings.HasPrefix(code, "clearsky"):
		return models.ConditionClear
	default:
		return models.ConditionUnknown
	}
}

// symbolIsDay reads the _day/_night suffix MET Norway attaches to symbol
// codes that visually differ by daylight (e.g. "clearsky_day" vs
// "clearsky_night"). Not every code has one — an overcast sky looks the same
// at any hour — so codes without either suffix return nil rather than
// guessing. _polartwilight (the sun near the horizon, common at high
// latitudes) is treated as day.
func symbolIsDay(code string) *bool {
	switch {
	case strings.HasSuffix(code, "_day"), strings.HasSuffix(code, "_polartwilight"):
		return providers.BoolPtr(true)
	case strings.HasSuffix(code, "_night"):
		return providers.BoolPtr(false)
	default:
		return nil
	}
}

// describeSymbolCode turns a symbol_code into a short human-readable label
// by dropping the _day/_night/_polartwilight suffix and underscores.
func describeSymbolCode(code string) string {
	if code == "" {
		return "unknown"
	}
	for _, suffix := range []string{"_day", "_night", "_polartwilight"} {
		code = strings.TrimSuffix(code, suffix)
	}
	return strings.ReplaceAll(code, "_", " ")
}

func absFloat(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

func boolToProb(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func (p *Provider) Configured() bool {
	return true
}
