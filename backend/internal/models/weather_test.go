package models

import "testing"

func ptr(v float64) *float64 { return &v }

func TestWeatherRequestNormalizeAndValidate(t *testing.T) {
	tests := []struct {
		name     string
		req      WeatherRequest
		wantErrs []string
	}{
		{name: "city only", req: WeatherRequest{City: "  London  ", Units: " METRIC "}, wantErrs: nil},
		{name: "coords only", req: WeatherRequest{Lat: ptr(10), Lon: ptr(20), Units: "metric"}},
		{name: "city and coords", req: WeatherRequest{City: "London", Lat: ptr(51.5), Lon: ptr(-0.1), Units: "imperial"}},
		{name: "lat without lon", req: WeatherRequest{Lat: ptr(10), Units: "metric"}, wantErrs: []string{"Lon"}},
		{name: "lon without lat", req: WeatherRequest{Lon: ptr(10), Units: "metric"}, wantErrs: []string{"Lat"}},
		{name: "nothing provided", req: WeatherRequest{Units: "metric"}, wantErrs: []string{"City"}},
		{name: "lat out of range", req: WeatherRequest{Lat: ptr(95), Lon: ptr(0), Units: "metric"}, wantErrs: []string{"Lat"}},
		{name: "lon out of range", req: WeatherRequest{Lat: ptr(0), Lon: ptr(181), Units: "metric"}, wantErrs: []string{"Lon"}},
		{name: "days too large", req: WeatherRequest{City: "X", Days: 15, Units: "metric"}, wantErrs: []string{"Days"}},
		{name: "negative days", req: WeatherRequest{City: "X", Days: -1, Units: "metric"}, wantErrs: []string{"Days"}},
		{name: "standard units removed", req: WeatherRequest{City: "X", Units: "standard"}, wantErrs: []string{"Units"}},
		{name: "control char city", req: WeatherRequest{City: "Lon\ndon", Units: "metric"}, wantErrs: []string{"City"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			req.Normalize()
			errs := req.Validate()
			if tc.wantErrs == nil {
				if len(errs) != 0 {
					t.Fatalf("expected no errors, got %v", errs)
				}
				return
			}
			for _, field := range tc.wantErrs {
				if errs[field] == "" {
					t.Errorf("expected error on %s, got %v", field, errs)
				}
			}
		})
	}
}

func TestWeatherRequestNormalizeDefaults(t *testing.T) {
	r := WeatherRequest{City: "   Tehran ", Units: ""}
	r.Normalize()
	if r.City != "Tehran" {
		t.Errorf("expected trimmed city, got %q", r.City)
	}
	if r.Units != "metric" {
		t.Errorf("expected default metric units, got %q", r.Units)
	}
}
