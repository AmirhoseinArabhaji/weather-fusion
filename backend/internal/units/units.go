// Package units converts canonical metric values (°C, m/s, km) to the display
// units requested by API clients.
package units

const (
	Metric   = "metric"
	Imperial = "imperial"
)

// Normalize returns "imperial" for imperial requests and "metric" otherwise.
func Normalize(u string) string {
	if u == Imperial {
		return Imperial
	}
	return Metric
}

// Temp converts a Celsius temperature to the requested unit.
func Temp(c float64, u string) float64 {
	if u == Imperial {
		return c*9/5 + 32
	}
	return c
}

// TempDelta converts a Celsius temperature difference (no +32 offset).
func TempDelta(c float64, u string) float64 {
	if u == Imperial {
		return c * 9 / 5
	}
	return c
}

// Wind converts metres/second to the requested unit.
func Wind(ms float64, u string) float64 {
	if u == Imperial {
		return ms * 2.236936
	}
	return ms
}

// Distance converts kilometres to the requested unit.
func Distance(km float64, u string) float64 {
	if u == Imperial {
		return km * 0.621371
	}
	return km
}
