// Package models defines the core domain types shared across all layers.
package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// WeatherCondition is a normalised sky-state code shared across all providers.
type WeatherCondition string

const (
	ConditionClear   WeatherCondition = "clear"
	ConditionCloudy  WeatherCondition = "cloudy"
	ConditionRain    WeatherCondition = "rain"
	ConditionSnow    WeatherCondition = "snow"
	ConditionSleet   WeatherCondition = "sleet" // freezing rain / ice pellets / rain-snow mix
	ConditionThunder WeatherCondition = "thunder"
	ConditionFog     WeatherCondition = "fog"
	ConditionUnknown WeatherCondition = "unknown"
)

// ConditionPriority returns a severity-style ranking used only for
// deterministic tie-breaking in consensus votes: significant weather wins
// over fair weather when provider counts tie.
func ConditionPriority(c WeatherCondition) int {
	switch c {
	case ConditionThunder:
		return 7
	case ConditionSnow:
		return 6
	case ConditionSleet:
		return 5
	case ConditionRain:
		return 4
	case ConditionFog:
		return 3
	case ConditionCloudy:
		return 2
	case ConditionClear:
		return 1
	default:
		return 0
	}
}

// Location is a geographic point resolved from a city name or coordinates.
type Location struct {
	City      string  `json:"city"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// WeatherObservation is a single normalised point-in-time reading from one
// provider. All values are stored in canonical units (°C, m/s, km, hPa,
// percent, 0–1 probability). RawResponse is retained for optional future
// persistence/auditing but is never serialized over the API.
type WeatherObservation struct {
	Location    Location `json:"location"`
	Provider    string   `json:"provider"`    // "weatherapi", "openweather", …
	Temperature float64  `json:"temperature"` // °C
	FeelsLike   float64  `json:"feels_like"`  // °C
	// HasFeelsLike is false when a provider has no real apparent-temperature
	// reading (e.g. MET Norway), so consensus averaging can skip it.
	HasFeelsLike bool     `json:"-"`
	Humidity     int      `json:"humidity"`              // percent
	Pressure     float64  `json:"pressure"`              // hPa (mean sea level)
	WindSpeed    float64  `json:"wind_speed"`            // m/s
	WindDir      int      `json:"wind_dir"`              // degrees
	Visibility   float64  `json:"visibility"`            // km
	WindGust     *float64 `json:"wind_gust,omitempty"`   // m/s
	CloudCover   *float64 `json:"cloud_cover,omitempty"` // percent
	DewPoint     *float64 `json:"dew_point,omitempty"`   // °C
	UVIndex      *float64 `json:"uv_index,omitempty"`
	// PrecipProb is nil when the provider/endpoint does not expose a real
	// precipitation probability. PrecipProbIsBinary marks a heuristic 0/1
	// value that must not be mixed with graduated probabilities.
	PrecipProb         *float64         `json:"precip_prob"`
	PrecipProbIsBinary bool             `json:"precip_prob_is_binary,omitempty"`
	Condition          WeatherCondition `json:"condition"`
	// IsDay is nil when the provider exposes no day/night signal at all (not
	// every provider does — see each provider's comment on how it derives this).
	IsDay       *bool           `json:"is_day,omitempty"`
	Description string          `json:"description"`
	RawResponse json.RawMessage `json:"-"` // original API JSON, not exposed
	ObservedAt  time.Time       `json:"observed_at"`
	FetchedAt   time.Time       `json:"fetched_at"`
}

// DailyForecast holds the predicted conditions for a single day from one provider.
// TempSpread is only populated by consensus.MergeDaily (0 on a single
// provider's raw entry) — how much providers disagree on this day's range,
// not the day's own temperature range.
type DailyForecast struct {
	Date time.Time `json:"date"`
	// LocalDate is the provider's local calendar date (YYYY-MM-DD). It is used
	// for cross-provider daily alignment and is not serialized, since Date
	// already carries the corresponding local-midnight instant.
	LocalDate   string           `json:"-"`
	TempMin     float64          `json:"temp_min"`    // °C
	TempMax     float64          `json:"temp_max"`    // °C
	TempSpread  float64          `json:"temp_spread"` // °C, cross-provider disagreement — see comment above
	Humidity    int              `json:"humidity"`    // percent
	WindSpeed   float64          `json:"wind_speed"`  // m/s
	PrecipProb  float64          `json:"precip_prob"` // 0–1
	Condition   WeatherCondition `json:"condition"`
	Description string           `json:"description"`
}

// ProviderForecast is a full forecast response from a single provider.
// All values are in canonical units (°C, m/s, 0–1 probability).
type ProviderForecast struct {
	Location    Location        `json:"location"`
	Provider    string          `json:"provider"`
	Days        []DailyForecast `json:"days"`
	RawResponse json.RawMessage `json:"-"` // original API JSON, not exposed
	FetchedAt   time.Time       `json:"fetched_at"`
	// UTCOffsetSeconds is the query location's UTC offset, when the provider's
	// own response exposes one — used by consensus.MergeDaily to bucket by the
	// location's actual local calendar day instead of guessing. Nil when the
	// provider doesn't report it (its own Date values are still valid absolute
	// instants either way).
	UTCOffsetSeconds *int `json:"utc_offset_seconds,omitempty"`
	// PrecipProbIsBinary marks providers whose precipitation probability is
	// a binary heuristic rather than a graduated forecast probability.
	PrecipProbIsBinary bool `json:"precip_prob_is_binary,omitempty"`
}

// HourlyForecast holds the predicted conditions for a single hour from one provider.
type HourlyForecast struct {
	Time        time.Time        `json:"time"`
	Temperature float64          `json:"temperature"` // °C
	PrecipProb  float64          `json:"precip_prob"` // 0–1
	Condition   WeatherCondition `json:"condition"`
	Description string           `json:"description"`
}

// ProviderHourlyForecast is a full hourly forecast response from a single provider.
type ProviderHourlyForecast struct {
	Location           Location         `json:"location"`
	Provider           string           `json:"provider"`
	Hours              []HourlyForecast `json:"hours"`
	RawResponse        json.RawMessage  `json:"-"` // original API JSON, not exposed
	FetchedAt          time.Time        `json:"fetched_at"`
	UTCOffsetSeconds   *int             `json:"utc_offset_seconds,omitempty"`
	PrecipProbIsBinary bool             `json:"precip_prob_is_binary,omitempty"`
}

// ConsensusHourly is the merged hourly forecast across providers for one hour.
// Unlike ConsensusResult (averaged from many observations of the *same* current
// moment), each provider only reports one value per hour here — so TempMin/TempMax
// represent how much providers disagree on that hour, the same role TempStdDev
// plays for current weather.
type ConsensusHourly struct {
	Time        time.Time        `json:"time"`
	Temperature float64          `json:"temperature"` // average °C
	TempMin     float64          `json:"temp_min"`    // lowest provider reading this hour
	TempMax     float64          `json:"temp_max"`    // highest provider reading this hour
	PrecipProb  float64          `json:"precip_prob"` // average 0–1
	Condition   WeatherCondition `json:"condition"`   // majority vote
}

// ConsensusResult is the merged output of all provider observations for one location.
// This is what the consensus engine produces and what the API returns to the client.
type ConsensusResult struct {
	Location    Location `json:"location"`
	Temperature float64  `json:"temperature"`           // average °C
	FeelsLike   float64  `json:"feels_like"`            // average °C
	TempStdDev  float64  `json:"temp_std_dev"`          // spread between providers
	Humidity    float64  `json:"humidity"`              // average percent
	WindSpeed   float64  `json:"wind_speed"`            // average m/s
	WindGust    *float64 `json:"wind_gust,omitempty"`   // average m/s
	CloudCover  *float64 `json:"cloud_cover,omitempty"` // average percent
	DewPoint    *float64 `json:"dew_point,omitempty"`   // average °C
	Pressure    *float64 `json:"pressure,omitempty"`    // average sea-level hPa
	UVIndex     *float64 `json:"uv_index,omitempty"`    // average index
	// PrecipProb is nil when no provider reported a real (non-binary)
	// precipitation probability for the current conditions.
	PrecipProb  *float64             `json:"precip_prob,omitempty"` // average 0–1
	Condition   WeatherCondition     `json:"condition"`             // majority vote
	IsDay       bool                 `json:"is_day"`
	Confidence  float64              `json:"confidence"` // 0–1 based on agreement
	Providers   []WeatherObservation `json:"-"`          // internal per-provider readings
	GeneratedAt time.Time            `json:"generated_at"`
}

// WeatherRequest carries the inbound query parameters plus resolved location
// metadata populated by the handler after geocoding.
type WeatherRequest struct {
	City  string   `form:"city"`
	Lat   *float64 `form:"lat"`
	Lon   *float64 `form:"lon"`
	Days  int      `form:"days"`
	Units string   `form:"units"`

	// Resolved metadata (not bound from query params):
	Timezone  string   `form:"-"`
	Elevation *float64 `form:"-"`
}

// Normalize trims and lowercases request fields. Call before Validate.
func (r *WeatherRequest) Normalize() {
	r.City = strings.TrimSpace(r.City)
	r.Units = strings.ToLower(strings.TrimSpace(r.Units))
	if r.Units == "" {
		r.Units = "metric"
	}
}

// Validate returns per-field validation errors keyed by request field name.
func (r WeatherRequest) Validate() map[string]string {
	errs := map[string]string{}

	if len([]rune(r.City)) > 100 {
		errs["City"] = "must be at most 100 characters"
	}
	for _, c := range r.City {
		if unicode.IsControl(c) {
			errs["City"] = "must not contain control characters"
			break
		}
	}

	hasLat, hasLon := r.Lat != nil, r.Lon != nil
	if hasLat != hasLon {
		if !hasLat {
			errs["Lat"] = "lat and lon must be provided together"
		}
		if !hasLon {
			errs["Lon"] = "lat and lon must be provided together"
		}
	} else if !hasLat && r.City == "" {
		errs["City"] = "city or lat/lon is required"
	}

	if hasLat && (*r.Lat < -90 || *r.Lat > 90) {
		errs["Lat"] = "must be between -90 and 90"
	}
	if hasLon && (*r.Lon < -180 || *r.Lon > 180) {
		errs["Lon"] = "must be between -180 and 180"
	}
	if r.Days < 0 {
		errs["Days"] = "must be between 1 and 14"
	} else if r.Days > 14 {
		errs["Days"] = "must be between 1 and 14"
	}
	if r.Units != "metric" && r.Units != "imperial" {
		errs["Units"] = "must be one of: metric, imperial"
	}
	return errs
}

// HasCoordinates reports whether both latitude and longitude are provided.
func (r WeatherRequest) HasCoordinates() bool {
	return r.Lat != nil && r.Lon != nil
}

// LatVal returns latitude or 0 if nil.
func (r WeatherRequest) LatVal() float64 {
	if r.Lat != nil {
		return *r.Lat
	}
	return 0
}

// LonVal returns longitude or 0 if nil.
func (r WeatherRequest) LonVal() float64 {
	if r.Lon != nil {
		return *r.Lon
	}
	return 0
}

// String returns a compact description for logs/tests.
func (r WeatherRequest) String() string {
	if r.HasCoordinates() {
		return fmt.Sprintf("lat=%.4f,lon=%.4f", r.LatVal(), r.LonVal())
	}
	return fmt.Sprintf("city=%q", r.City)
}
