package providers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
)

const defaultTimeout = 10 * time.Second

// maxResponseBytes bounds provider response reads to protect the server from
// oversized/malformed upstream responses.
const maxResponseBytes = 2 << 20 // 2 MiB

// NewHTTPClient returns the http.Client every provider constructs itself with.
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: defaultTimeout}
}

// StatusError is returned by HTTPGet for a non-2xx response, carrying the
// response body so callers that need to parse a provider-specific error
// shape out of it (e.g. weatherapi) still can.
type StatusError struct {
	Code int
	Body []byte
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d: %s", e.Code, string(e.Body))
}

// HTTPGet issues a GET request and returns the response body. Non-2xx
// responses return a *StatusError alongside the body.
func HTTPGet(ctx context.Context, client *http.Client, reqURL string, headers map[string]string) ([]byte, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	for k, v := range headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxResponseBytes)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return body, &StatusError{Code: resp.StatusCode, Body: body}
	}

	return body, nil
}

// BoolPtr returns a pointer to b, for building the optional *bool fields
// (e.g. WeatherObservation.IsDay) a provider only sometimes reports.
func BoolPtr(b bool) *bool { return &b }

// FloatPtr returns a pointer to f, for building optional *float64 fields
// (e.g. WeatherObservation.PrecipProb).
func FloatPtr(f float64) *float64 { return &f }

// TrimHourly drops hours before the current UTC hour and caps the result to at
// most max hours, keeping responses from carrying multi-day hourly payloads
// when the UI only needs the near-term window.
func TrimHourly(hours []models.HourlyForecast, max int) []models.HourlyForecast {
	cutoff := time.Now().UTC().Truncate(time.Hour)
	out := make([]models.HourlyForecast, 0, min(len(hours), max))
	for _, h := range hours {
		if h.Time.Before(cutoff) {
			continue
		}
		out = append(out, h)
		if len(out) == max {
			break
		}
	}
	return out
}
