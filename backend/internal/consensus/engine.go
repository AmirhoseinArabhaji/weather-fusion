// Package consensus merges results from multiple WeatherProviders into a single
// agreed-upon observation using configurable strategies.
package consensus

import (
	"math"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
)

// Merge combines individually-fetched provider observations into a ConsensusResult.
// totalProviders is the number of providers that were attempted (healthy + unhealthy),
// used for the response-ratio part of the confidence score. Exported so callers that
// fetch observations themselves (e.g. a streaming handler fanning out concurrently)
// can reuse the same averaging/confidence logic instead of duplicating it.
func Merge(observations []*models.WeatherObservation, totalProviders int) *models.ConsensusResult {
	if len(observations) == 0 {
		return nil
	}

	avgTemp, stdDev := temperatureStats(observations)
	avgFeelsLike := avgOptional(observations, func(o *models.WeatherObservation) (float64, bool) {
		return o.FeelsLike, o.HasFeelsLike
	})
	if !hasAny(observations, func(o *models.WeatherObservation) bool { return o.HasFeelsLike }) {
		avgFeelsLike = avgTemp
	}
	avgHumidity := avgField(observations, func(o *models.WeatherObservation) float64 { return float64(o.Humidity) })
	avgWind := avgField(observations, func(o *models.WeatherObservation) float64 { return o.WindSpeed })
	avgGust := avgPtr(observations, func(o *models.WeatherObservation) *float64 { return o.WindGust })
	avgCloud := avgPtr(observations, func(o *models.WeatherObservation) *float64 { return o.CloudCover })
	avgDew := avgPtr(observations, func(o *models.WeatherObservation) *float64 { return o.DewPoint })
	avgUV := avgPtr(observations, func(o *models.WeatherObservation) *float64 { return o.UVIndex })
	avgPressure := avgPressure(observations)
	avgPrecip := avgPrecipProb(observations)
	condition := majorityCondition(observations)
	confidence := confidenceScore(len(observations), totalProviders, stdDev)

	return &models.ConsensusResult{
		Location:    bestLocation(observations),
		Temperature: avgTemp,
		FeelsLike:   avgFeelsLike,
		TempStdDev:  stdDev,
		Humidity:    avgHumidity,
		WindSpeed:   avgWind,
		WindGust:    avgGust,
		CloudCover:  avgCloud,
		DewPoint:    avgDew,
		Pressure:    avgPressure,
		UVIndex:     avgUV,
		PrecipProb:  avgPrecip,
		Condition:   condition,
		IsDay:       majorityIsDay(observations),
		Confidence:  confidence,
		Providers:   dereferenceAll(observations),
		GeneratedAt: time.Now().UTC(),
	}
}

// avgPtr averages an optional pointer field across providers, returning nil
// when no provider supplied a value.
func avgPtr(obs []*models.WeatherObservation, get func(*models.WeatherObservation) *float64) *float64 {
	var sum float64
	var n int
	for _, o := range obs {
		v := get(o)
		if v == nil {
			continue
		}
		sum += *v
		n++
	}
	if n == 0 {
		return nil
	}
	v := sum / float64(n)
	return &v
}

// avgPressure averages sea-level pressure readings, ignoring missing/zero values.
func avgPressure(obs []*models.WeatherObservation) *float64 {
	var sum float64
	var n int
	for _, o := range obs {
		if o.Pressure <= 0 {
			continue
		}
		sum += o.Pressure
		n++
	}
	if n == 0 {
		return nil
	}
	v := sum / float64(n)
	return &v
}

// bestLocation merges city/country/timezone independently across observations:
// providers race concurrently and not every provider reverse-geocodes a city,
// reports a timezone, or reports a country, so taking one observation wholesale
// can drop fields another provider in the same batch supplied.
func bestLocation(obs []*models.WeatherObservation) models.Location {
	var loc models.Location
	for _, o := range obs {
		if loc.City == "" && o.Location.City != "" {
			loc.City = o.Location.City
		}
		if loc.Country == "" && o.Location.Country != "" {
			loc.Country = o.Location.Country
		}
		if loc.Timezone == "" && o.Location.Timezone != "" {
			loc.Timezone = o.Location.Timezone
		}
		if loc.Latitude == 0 && loc.Longitude == 0 && (o.Location.Latitude != 0 || o.Location.Longitude != 0) {
			loc.Latitude = o.Location.Latitude
			loc.Longitude = o.Location.Longitude
		}
	}
	if loc.Latitude == 0 && loc.Longitude == 0 {
		loc.Latitude = obs[0].Location.Latitude
		loc.Longitude = obs[0].Location.Longitude
	}
	return loc
}

func temperatureStats(obs []*models.WeatherObservation) (avg, stdDev float64) {
	n := float64(len(obs))
	for _, o := range obs {
		avg += o.Temperature
	}
	avg /= n
	for _, o := range obs {
		diff := o.Temperature - avg
		stdDev += diff * diff
	}
	stdDev = math.Sqrt(stdDev / n)
	return
}

func avgField(obs []*models.WeatherObservation, get func(*models.WeatherObservation) float64) float64 {
	var sum float64
	for _, o := range obs {
		sum += get(o)
	}
	return sum / float64(len(obs))
}

func hasAny(obs []*models.WeatherObservation, pred func(*models.WeatherObservation) bool) bool {
	for _, o := range obs {
		if pred(o) {
			return true
		}
	}
	return false
}

func avgOptional(obs []*models.WeatherObservation, get func(*models.WeatherObservation) (float64, bool)) float64 {
	var sum float64
	var n int
	for _, o := range obs {
		v, ok := get(o)
		if !ok {
			continue
		}
		sum += v
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// avgPrecipProb averages real, graduated precipitation probabilities across
// providers. Providers that don't expose a current probability (nil) and
// binary heuristics (PrecipProbIsBinary, e.g. MET Norway's 0/1 amount flag)
// are excluded. Returns nil when no provider has a usable probability.
func avgPrecipProb(obs []*models.WeatherObservation) *float64 {
	var sum float64
	var n int
	for _, o := range obs {
		if o.PrecipProb == nil || o.PrecipProbIsBinary {
			continue
		}
		sum += *o.PrecipProb
		n++
	}
	if n == 0 {
		return nil
	}
	v := sum / float64(n)
	return &v
}

// majorityCondition picks the most frequently reported condition across providers,
// deterministically breaking ties by condition name.
func majorityCondition(obs []*models.WeatherObservation) models.WeatherCondition {
	counts := make(map[models.WeatherCondition]int)
	for _, o := range obs {
		counts[o.Condition]++
	}
	return majorityOf(counts)
}

// majorityIsDay votes among providers that report a day/night signal (not
// all do — see each provider's IsDay comment). Defaults to true when none do,
// since a "day" icon is the more common/expected default.
func majorityIsDay(obs []*models.WeatherObservation) bool {
	var day, night int
	for _, o := range obs {
		if o.IsDay == nil {
			continue
		}
		if *o.IsDay {
			day++
		} else {
			night++
		}
	}
	return night <= day
}

// confidenceScore combines provider response ratio with temperature agreement.
// High stdDev = low confidence even if all providers responded.
func confidenceScore(responded, total int, tempStdDev float64) float64 {
	if total == 0 {
		return 0
	}
	responsePart := float64(responded) / float64(total)
	// penalise: stdDev > 5°C starts to significantly reduce confidence
	agreementPart := math.Max(0, 1.0-(tempStdDev/5.0))
	return math.Min(1.0, (responsePart+agreementPart)/2.0)
}

func dereferenceAll(obs []*models.WeatherObservation) []models.WeatherObservation {
	out := make([]models.WeatherObservation, len(obs))
	for i, o := range obs {
		out[i] = *o
	}
	return out
}
