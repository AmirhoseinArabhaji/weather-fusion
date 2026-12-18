package llm

import (
	"fmt"
	"strings"
)

// SummarizeSystemPrompt keeps the model firmly in "interpreter" mode.
const SummarizeSystemPrompt = `You are an expert weather consensus data interpreter, not a forecaster. ` +
	`Explain the current weather consensus and cross-provider agreement in concise, natural language. ` +
	`Clearly convey the average temperature, the observed range/spread across providers, and whether ` +
	`the reporting providers strongly agree or show notable variance. Do not invent data or predict beyond what is provided. ` +
	`Keep your summary to 2-3 sentences.`

func unitLabels(units string) (temp, wind string) {
	if strings.EqualFold(units, "imperial") {
		return "°F", "mph"
	}
	return "°C", "m/s"
}

// FormatSummarizePrompt builds a structured prompt for the LLM summarizer.
func FormatSummarizePrompt(req SummarizeRequest) string {
	tempUnit, windUnit := unitLabels(req.Units)
	loc := strings.ReplaceAll(strings.ReplaceAll(req.City, "\r", " "), "\n", " ")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Location: %s\n", loc))
	sb.WriteString(fmt.Sprintf("Units: temperature %s, wind %s\n", tempUnit, windUnit))
	sb.WriteString(fmt.Sprintf("Consensus Temperature: %.1f%s (Range: %.1f%s to %.1f%s, Spread: %.1f%s, StdDev: %.1f%s)\n",
		req.Temperature, tempUnit, req.TempMin, tempUnit, req.TempMax, tempUnit, req.TempSpread, tempUnit, req.TempStdDev, tempUnit))
	sb.WriteString(fmt.Sprintf("Feels Like: %.1f%s\n", req.FeelsLike, tempUnit))
	sb.WriteString(fmt.Sprintf("Condition: %s\n", req.Condition))
	sb.WriteString(fmt.Sprintf("Humidity: %.0f%%\n", req.Humidity))
	sb.WriteString(fmt.Sprintf("Wind Speed: %.1f %s\n", req.WindSpeed, windUnit))
	if req.PrecipProb != nil {
		sb.WriteString(fmt.Sprintf("Precipitation Probability (Rain/Snow Risk): %.0f%%\n", *req.PrecipProb*100))
	}
	sb.WriteString(fmt.Sprintf("Confidence Score: %.0f%%\n", req.Confidence*100))

	if len(req.Providers) > 0 {
		sb.WriteString(fmt.Sprintf("Provider Readings (%d providers):\n", len(req.Providers)))
		for _, p := range req.Providers {
			sb.WriteString(fmt.Sprintf("- %s: %.1f%s, %s, humidity %d%%\n", p.Provider, p.Temperature, tempUnit, p.Condition, p.Humidity))
		}
	}
	return sb.String()
}

// FallbackSummary produces a deterministic, plain-language consensus summary
// used when no LLM is configured or the LLM call fails.
func FallbackSummary(req SummarizeRequest) string {
	tempUnit, windUnit := unitLabels(req.Units)
	location := strings.TrimSpace(req.City)
	if location == "" {
		location = "This location"
	}
	condition := req.Condition
	if condition == "" {
		condition = "unknown"
	}
	providerCount := len(req.Providers)

	agreement := "providers show notable disagreement"
	switch {
	case req.TempStdDev < 0.6:
		agreement = "providers strongly agree"
	case req.TempStdDev < 1.5:
		agreement = "providers moderately agree"
	}

	total := fmt.Sprintf("%s is currently %s with a consensus temperature of %.1f%s (feels like %.1f%s), and %s across the %.1f%s spread between reporting providers.",
		location, condition, req.Temperature, tempUnit, req.FeelsLike, tempUnit, agreement, req.TempSpread, tempUnit)

	if providerCount > 0 {
		total += fmt.Sprintf(" This reading combines %d provider%s with winds around %.1f %s and %s at %.0f%% humidity.",
			providerCount, plural(providerCount), req.WindSpeed, windUnit, condition, req.Humidity)
	} else {
		total += fmt.Sprintf(" Winds are around %.1f %s and humidity is %.0f%%.", req.WindSpeed, windUnit, req.Humidity)
	}
	if req.PrecipProb != nil {
		total += fmt.Sprintf(" Precipitation probability is about %.0f%%.", *req.PrecipProb*100)
	}
	return total
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
