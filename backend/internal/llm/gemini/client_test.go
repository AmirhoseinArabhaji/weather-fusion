package gemini

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amirhosein/weather-fusion/internal/llm"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSummarizeUsesHeaderAuthAndParsesResponse(t *testing.T) {
	var gotPath, gotHeader, gotQueryKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotHeader = r.Header.Get("x-goog-api-key")
		gotQueryKey = r.URL.Query().Get("key")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{{
				"content":      map[string]any{"parts": []map[string]any{{"text": "Clear consensus."}}},
				"finishReason": "STOP",
			}},
			"usageMetadata": map[string]any{"totalTokenCount": 42},
		})
	}))
	defer srv.Close()

	c := &Client{
		apiKey:    "secret-key",
		model:     "gemini-test",
		baseURL:   srv.URL,
		maxTokens: 128,
		client:    srv.Client(),
		log:       discardLogger(),
	}
	resp, err := c.Summarize(context.Background(), llm.SummarizeRequest{City: "Rome", Temperature: 20, Condition: "clear"})
	if err != nil {
		t.Fatalf("summarize failed: %v", err)
	}
	if resp.Content != "Clear consensus." || resp.TokensUsed != 42 || resp.Model != "gemini-test" {
		t.Errorf("unexpected response: %+v", resp)
	}
	if gotHeader != "secret-key" {
		t.Errorf("expected x-goog-api-key header, got %q", gotHeader)
	}
	if gotQueryKey != "" {
		t.Errorf("API key must not be in URL query, got %q", gotQueryKey)
	}
	if gotPath != "/models/gemini-test:generateContent" {
		t.Errorf("unexpected path %q", gotPath)
	}
	if !c.Enabled() {
		t.Errorf("expected client enabled with key")
	}
	if (&Client{}).Enabled() {
		t.Errorf("expected client disabled without key")
	}
}

func TestSummarizeErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":400,"message":"bad key","status":"INVALID_ARGUMENT"}}`))
	}))
	defer srv.Close()

	c := &Client{apiKey: "k", model: "m", baseURL: srv.URL, client: srv.Client(), log: discardLogger()}
	if _, err := c.Summarize(context.Background(), llm.SummarizeRequest{City: "Rome"}); err == nil || !contains(err.Error(), "bad key") {
		t.Fatalf("expected error containing bad key, got %v", err)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
