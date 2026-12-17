package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/amirhosein/weather-fusion/internal/models"
)

func TestStatusErrorAndBodyLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/error":
			w.WriteHeader(http.StatusTeapot)
			_, _ = w.Write([]byte("nope"))
		case "/ok":
			_, _ = w.Write([]byte("ok"))
		case "/huge":
			_, _ = w.Write(make([]byte, maxResponseBytes+10))
		}
	}))
	defer srv.Close()

	client := srv.Client()
	if _, err := HTTPGet(context.Background(), client, srv.URL+"/error", nil); err == nil {
		t.Fatal("expected error status")
	} else if se, ok := err.(*StatusError); !ok || se.Code != http.StatusTeapot {
		t.Fatalf("expected StatusError 418, got %v", err)
	}
	if body, err := HTTPGet(context.Background(), client, srv.URL+"/ok", nil); err != nil || string(body) != "ok" {
		t.Fatalf("unexpected success response %q err=%v", body, err)
	}
	if _, err := HTTPGet(context.Background(), client, srv.URL+"/huge", nil); err == nil {
		t.Fatal("expected body-size error")
	}
}

func TestTrimHourly(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Hour)
	hours := []models.HourlyForecast{
		{Time: now.Add(-2 * time.Hour)},
		{Time: now},
		{Time: now.Add(time.Hour)},
		{Time: now.Add(2 * time.Hour)},
	}
	trimmed := TrimHourly(hours, 2)
	if len(trimmed) != 2 {
		t.Fatalf("expected 2 future hours, got %d", len(trimmed))
	}
	if !trimmed[0].Time.Equal(now) || !trimmed[1].Time.Equal(now.Add(time.Hour)) {
		t.Errorf("unexpected trimmed hours: %+v", trimmed)
	}
}
