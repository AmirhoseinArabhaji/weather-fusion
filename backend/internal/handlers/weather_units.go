package handlers

import (
	"github.com/amirhosein/weather-fusion/internal/llm"
	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/units"
)

// All provider data is fetched and consensus math is performed in canonical
// metric units. These helpers convert copies at the API edge for imperial
// requests so the stored/canonical data is never mutated.

func convertObservation(o *models.WeatherObservation, u string) *models.WeatherObservation {
	if o == nil || units.Normalize(u) == units.Metric {
		return o
	}
	cp := *o
	cp.Temperature = units.Temp(o.Temperature, u)
	cp.FeelsLike = units.Temp(o.FeelsLike, u)
	cp.WindSpeed = units.Wind(o.WindSpeed, u)
	if o.WindGust != nil {
		cp.WindGust = providersFloatPtr(units.Wind(*o.WindGust, u))
	}
	if o.DewPoint != nil {
		cp.DewPoint = providersFloatPtr(units.Temp(*o.DewPoint, u))
	}
	cp.Visibility = units.Distance(o.Visibility, u)
	return &cp
}

func convertDaily(days []models.DailyForecast, u string) []models.DailyForecast {
	if units.Normalize(u) == units.Metric || days == nil {
		return days
	}
	out := make([]models.DailyForecast, len(days))
	for i, d := range days {
		d.TempMin = units.Temp(d.TempMin, u)
		d.TempMax = units.Temp(d.TempMax, u)
		d.TempSpread = units.TempDelta(d.TempSpread, u)
		d.WindSpeed = units.Wind(d.WindSpeed, u)
		out[i] = d
	}
	return out
}

func convertProviderForecast(f *models.ProviderForecast, u string) *models.ProviderForecast {
	if f == nil || units.Normalize(u) == units.Metric {
		return f
	}
	cp := *f
	cp.Days = convertDaily(f.Days, u)
	return &cp
}

func convertProviderHourly(h *models.ProviderHourlyForecast, u string) *models.ProviderHourlyForecast {
	if h == nil || units.Normalize(u) == units.Metric {
		return h
	}
	cp := *h
	cp.Hours = make([]models.HourlyForecast, len(h.Hours))
	for i, hour := range h.Hours {
		hour.Temperature = units.Temp(hour.Temperature, u)
		cp.Hours[i] = hour
	}
	return &cp
}

func convertConsensus(r *models.ConsensusResult, u string) *models.ConsensusResult {
	if r == nil || units.Normalize(u) == units.Metric {
		return r
	}
	cp := *r
	cp.Temperature = units.Temp(r.Temperature, u)
	cp.FeelsLike = units.Temp(r.FeelsLike, u)
	cp.TempStdDev = units.TempDelta(r.TempStdDev, u)
	cp.WindSpeed = units.Wind(r.WindSpeed, u)
	if r.WindGust != nil {
		cp.WindGust = providersFloatPtr(units.Wind(*r.WindGust, u))
	}
	if r.DewPoint != nil {
		cp.DewPoint = providersFloatPtr(units.Temp(*r.DewPoint, u))
	}
	return &cp
}

func convertHourlyConsensus(hours []models.ConsensusHourly, u string) []models.ConsensusHourly {
	if units.Normalize(u) == units.Metric || hours == nil {
		return hours
	}
	out := make([]models.ConsensusHourly, len(hours))
	for i, h := range hours {
		h.Temperature = units.Temp(h.Temperature, u)
		h.TempMin = units.Temp(h.TempMin, u)
		h.TempMax = units.Temp(h.TempMax, u)
		out[i] = h
	}
	return out
}

func convertSummarizeRequest(req llm.SummarizeRequest, u string) llm.SummarizeRequest {
	if units.Normalize(u) == units.Metric {
		req.Units = units.Metric
		return req
	}
	req.Units = units.Imperial
	req.Temperature = units.Temp(req.Temperature, u)
	req.FeelsLike = units.Temp(req.FeelsLike, u)
	req.TempMin = units.Temp(req.TempMin, u)
	req.TempMax = units.Temp(req.TempMax, u)
	req.TempSpread = units.TempDelta(req.TempSpread, u)
	req.TempStdDev = units.TempDelta(req.TempStdDev, u)
	req.WindSpeed = units.Wind(req.WindSpeed, u)
	for i := range req.Providers {
		req.Providers[i].Temperature = units.Temp(req.Providers[i].Temperature, u)
	}
	return req
}

func providersFloatPtr(v float64) *float64 { return &v }
