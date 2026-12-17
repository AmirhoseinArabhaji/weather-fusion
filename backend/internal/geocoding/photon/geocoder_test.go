package photon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchFiltersDedupesAndSwapsCoordinates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("lang") != "en" {
			t.Errorf("expected lang=en, got %q", r.URL.Query().Get("lang"))
		}
		if r.URL.Query().Get("q") != "Pad" {
			t.Errorf("expected q=Pad, got %q", r.URL.Query().Get("q"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"features": []map[string]any{
				{
					"properties": map[string]any{"osm_key": "amenity", "name": "Padova Cafe", "state": "Veneto", "country": "Italy"},
					"geometry":   map[string]any{"coordinates": []float64{11.0, 45.0}},
				},
				{
					"properties": map[string]any{"osm_key": "place", "name": "تهران", "state": "Tehran", "country": "Iran"},
					"geometry":   map[string]any{"coordinates": []float64{51.4, 35.7}},
				},
				{
					"properties": map[string]any{"osm_key": "place", "name": "Padova", "state": "Veneto", "country": "Italy"},
					"geometry":   map[string]any{"coordinates": []float64{11.8768, 45.4064}},
				},
				{
					"properties": map[string]any{"osm_key": "place", "name": "Padova", "state": "Veneto", "country": "Italy"},
					"geometry":   map[string]any{"coordinates": []float64{11.9, 45.4}},
				},
				{
					"properties": map[string]any{"osm_key": "place", "name": "Padua", "state": "Ohio", "country": "United States"},
					"geometry":   map[string]any{"coordinates": []float64{-81.85, 41.2}},
				},
			},
		})
	}))
	defer srv.Close()

	g := &Geocoder{baseURL: srv.URL, client: srv.Client()}
	matches, err := g.Search(context.Background(), "Pad", 5)
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 deduped place matches, got %d: %+v", len(matches), matches)
	}
	first := matches[0]
	if first.Name != "Padova" || first.Lat != 45.4064 || first.Lon != 11.8768 {
		t.Errorf("expected lat/lon swapped from GeoJSON order, got %+v", first)
	}
}

func TestSearchRespectsLimitAndHTTPErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "fail" {
			http.Error(w, "boom", http.StatusBadGateway)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"features": []map[string]any{
				{"properties": map[string]any{"osm_key": "place", "name": "A", "state": "S", "country": "C"}, "geometry": map[string]any{"coordinates": []float64{1, 2}}},
				{"properties": map[string]any{"osm_key": "place", "name": "B", "state": "S", "country": "C"}, "geometry": map[string]any{"coordinates": []float64{3, 4}}},
			},
		})
	}))
	defer srv.Close()

	g := &Geocoder{baseURL: srv.URL, client: srv.Client()}
	matches, err := g.Search(context.Background(), "A", 1)
	if err != nil || len(matches) != 1 {
		t.Fatalf("expected limit 1, got %d err=%v", len(matches), err)
	}
	if _, err := g.Search(context.Background(), "fail", 1); err == nil {
		t.Fatal("expected error on non-2xx response")
	}
}

func TestIsLatinScript(t *testing.T) {
	if !isLatinScript("São Paulo") {
		t.Errorf("expected Latin name accepted")
	}
	if isLatinScript("تهران") {
		t.Errorf("expected Persian name rejected")
	}
}
