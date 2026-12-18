package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/internal/cache/memory"
	"github.com/amirhosein/weather-fusion/internal/config"
	"github.com/amirhosein/weather-fusion/internal/geocoding"
	"github.com/amirhosein/weather-fusion/internal/llm"
	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/providers"
)

func init() { gin.SetMode(gin.TestMode) }

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testConfig() *config.Config {
	return &config.Config{
		AppName:                      "weather-fusion",
		AppEnv:                       "test",
		AppPort:                      "8080",
		AppVersion:                   "test",
		CacheTTL:                     5 * time.Minute,
		CORSAllowedOrigins:           "http://localhost:3000",
		TrustedProxies:               "127.0.0.1,::1",
		RateLimitNewLocationsPerHour: 5,
		RateLimitSearchesPerHour:     120,
		LogLevel:                     "error",
		LogFormat:                    "text",
	}
}

type fakeProvider struct {
	name      string
	currentFn func(context.Context, models.WeatherRequest) (*models.WeatherObservation, error)
	dailyFn   func(context.Context, models.WeatherRequest) (*models.ProviderForecast, error)
	hourlyFn  func(context.Context, models.WeatherRequest) (*models.ProviderHourlyForecast, error)

	mu           sync.Mutex
	currentCalls int
	dailyCalls   int
	hourlyCalls  int
	lastReqs     []models.WeatherRequest
}

func (p *fakeProvider) Name() string     { return p.name }
func (p *fakeProvider) Configured() bool { return true }
func (p *fakeProvider) record(req models.WeatherRequest) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastReqs = append(p.lastReqs, req)
}

func (p *fakeProvider) FetchCurrent(ctx context.Context, req models.WeatherRequest) (*models.WeatherObservation, error) {
	p.mu.Lock()
	p.currentCalls++
	p.mu.Unlock()
	p.record(req)
	if p.currentFn != nil {
		return p.currentFn(ctx, req)
	}
	return defaultObservation(p.name, 20), nil
}

func (p *fakeProvider) FetchForecast(ctx context.Context, req models.WeatherRequest) (*models.ProviderForecast, error) {
	p.mu.Lock()
	p.dailyCalls++
	p.mu.Unlock()
	p.record(req)
	if p.dailyFn != nil {
		return p.dailyFn(ctx, req)
	}
	now := time.Now().UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return &models.ProviderForecast{
		Provider: p.name,
		Days: []models.DailyForecast{{
			Date: day, TempMin: 10, TempMax: 20, Humidity: 50, WindSpeed: 3, PrecipProb: 0.2, Condition: models.ConditionClear, Description: "clear",
		}},
	}, nil
}

func (p *fakeProvider) FetchHourly(ctx context.Context, req models.WeatherRequest) (*models.ProviderHourlyForecast, error) {
	p.mu.Lock()
	p.hourlyCalls++
	p.mu.Unlock()
	p.record(req)
	if p.hourlyFn != nil {
		return p.hourlyFn(ctx, req)
	}
	hour := time.Now().UTC().Truncate(time.Hour).Add(time.Hour)
	return &models.ProviderHourlyForecast{
		Provider: p.name,
		Hours:    []models.HourlyForecast{{Time: hour, Temperature: 15, PrecipProb: 0.1, Condition: models.ConditionClear, Description: "clear"}},
	}, nil
}

func (p *fakeProvider) currentCallCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.currentCalls
}
func (p *fakeProvider) dailyCallCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dailyCalls
}
func (p *fakeProvider) hourlyCallCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.hourlyCalls
}
func (p *fakeProvider) requests() []models.WeatherRequest {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]models.WeatherRequest, len(p.lastReqs))
	copy(out, p.lastReqs)
	return out
}

func defaultObservation(provider string, temp float64) *models.WeatherObservation {
	return &models.WeatherObservation{
		Provider:     provider,
		Temperature:  temp,
		FeelsLike:    temp - 1,
		HasFeelsLike: true,
		Humidity:     50,
		WindSpeed:    3,
		Condition:    models.ConditionClear,
		Description:  "clear",
		ObservedAt:   time.Now().UTC(),
		FetchedAt:    time.Now().UTC(),
	}
}

type fakeGeocoder struct {
	mu      sync.Mutex
	matches []geocoding.LocationMatch
	err     error
	calls   int
}

func (g *fakeGeocoder) Search(context.Context, string, int) ([]geocoding.LocationMatch, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls++
	if g.err != nil {
		return nil, g.err
	}
	return g.matches, nil
}
func (g *fakeGeocoder) callCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.calls
}

type fakeLLM struct {
	mu     sync.Mutex
	req    llm.SummarizeRequest
	reply  string
	err    error
	active bool
}

func (l *fakeLLM) Summarize(_ context.Context, req llm.SummarizeRequest) (*llm.LLMResponse, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.req = req
	if l.err != nil {
		return nil, l.err
	}
	return &llm.LLMResponse{Content: l.reply, Model: "fake"}, nil
}
func (l *fakeLLM) ModelName() string { return "fake" }
func (l *fakeLLM) Enabled() bool     { return l.active }
func (l *fakeLLM) captured() llm.SummarizeRequest {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.req
}

type sseEvent struct {
	Name string
	Data string
}

func parseSSE(t *testing.T, body string) []sseEvent {
	t.Helper()
	var events []sseEvent
	for _, frame := range strings.Split(body, "\n\n") {
		if strings.TrimSpace(frame) == "" {
			continue
		}
		var name, data string
		for _, line := range strings.Split(frame, "\n") {
			line = strings.TrimSuffix(line, "\r")
			if strings.HasPrefix(line, "event:") {
				name = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			} else if strings.HasPrefix(line, "data:") {
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			}
		}
		if name != "" || data != "" {
			events = append(events, sseEvent{Name: name, Data: data})
		}
	}
	return events
}

func eventNames(events []sseEvent) []string {
	names := make([]string, len(events))
	for i, ev := range events {
		names[i] = ev.Name
	}
	return names
}

func hasEvent(events []sseEvent, name string) bool {
	for _, ev := range events {
		if ev.Name == name {
			return true
		}
	}
	return false
}

func eventData(events []sseEvent, name string) string {
	for _, ev := range events {
		if ev.Name == name {
			return ev.Data
		}
	}
	return ""
}

func newTestServer(t *testing.T, cfg *config.Config, provs []providers.WeatherProvider, llmSvc llm.LLMService, geocoder geocoding.LocationSearch, cacheClient cache.Cache) *httptest.Server {
	t.Helper()
	if cfg == nil {
		cfg = testConfig()
	}
	if cacheClient == nil {
		cacheClient = memory.New()
	}
	router := NewRouter(cfg, testLogger(), provs, llmSvc, geocoder, cacheClient)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return srv
}

func getBody(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s failed: %v", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body failed: %v", err)
	}
	return resp, string(body)
}

func TestCurrentStreamSlimPayloadAndCacheHit(t *testing.T) {
	pA := &fakeProvider{name: "alpha", currentFn: func(context.Context, models.WeatherRequest) (*models.WeatherObservation, error) {
		obs := defaultObservation("alpha", 20)
		obs.Location = models.Location{Timezone: "Europe/Rome"}
		obs.RawResponse = json.RawMessage(`{"secret":"should-not-leak"}`)
		return obs, nil
	}}
	pB := &fakeProvider{name: "beta", currentFn: func(context.Context, models.WeatherRequest) (*models.WeatherObservation, error) {
		obs := defaultObservation("beta", 22)
		obs.Location = models.Location{City: "Padova", Country: "Italy"}
		obs.RawResponse = json.RawMessage(`{"raw":"hidden"}`)
		return obs, nil
	}}
	geocoder := &fakeGeocoder{}
	srv := newTestServer(t, nil, []providers.WeatherProvider{pA, pB}, nil, geocoder, nil)

	url := srv.URL + "/api/v1/weather/current?lat=45.4&lon=11.9"
	resp, body := getBody(t, url)
	if resp.Header.Get("X-Cache") != "MISS" {
		t.Errorf("expected X-Cache MISS, got %q", resp.Header.Get("X-Cache"))
	}
	if strings.Contains(body, "should-not-leak") || strings.Contains(body, "raw_response") || strings.Contains(body, `"raw":"hidden"`) {
		t.Errorf("raw provider response leaked into SSE body: %s", body)
	}
	events := parseSSE(t, body)
	names := eventNames(events)
	if len(events) < 5 || names[0] != "provider" || !hasEvent(events, "consensus") || !hasEvent(events, "summary") || names[len(names)-1] != "done" {
		t.Fatalf("unexpected event sequence: %v", names)
	}
	if names[len(names)-2] != "summary" {
		t.Errorf("expected summary right before done, got %v", names)
	}

	var consensus models.ConsensusResult
	if err := json.Unmarshal([]byte(eventData(events, "consensus")), &consensus); err != nil {
		t.Fatalf("decode consensus: %v", err)
	}
	if consensus.Location.City != "Padova" || consensus.Location.Country != "Italy" || consensus.Location.Timezone != "Europe/Rome" {
		t.Errorf("expected merged location, got %+v", consensus.Location)
	}
	if consensus.Temperature != 21 {
		t.Errorf("expected consensus temp 21, got %v", consensus.Temperature)
	}
	if !strings.Contains(eventData(events, "consensus"), `"temperature":21`) {
		t.Errorf("consensus payload unexpected: %s", eventData(events, "consensus"))
	}
	if strings.Contains(eventData(events, "consensus"), `"providers"`) {
		t.Errorf("consensus payload should not include duplicated providers: %s", eventData(events, "consensus"))
	}
	var summary struct {
		Summary  string `json:"summary"`
		Fallback bool   `json:"fallback"`
	}
	if err := json.Unmarshal([]byte(eventData(events, "summary")), &summary); err != nil {
		t.Fatal(err)
	}
	if !summary.Fallback || summary.Summary == "" {
		t.Errorf("expected deterministic fallback summary, got %+v", summary)
	}
	if geocoder.callCount() != 0 {
		t.Errorf("coordinates request should not call geocoder, got %d calls", geocoder.callCount())
	}

	// Second request is served from cache without hitting providers.
	resp2, body2 := getBody(t, url)
	if resp2.Header.Get("X-Cache") != "HIT" {
		t.Errorf("expected X-Cache HIT, got %q", resp2.Header.Get("X-Cache"))
	}
	if pA.currentCallCount() != 1 || pB.currentCallCount() != 1 {
		t.Errorf("cache hit should not call providers, got %d/%d", pA.currentCallCount(), pB.currentCallCount())
	}
	events2 := parseSSE(t, body2)
	if !hasEvent(events2, "consensus") || !hasEvent(events2, "done") {
		t.Errorf("cached replay missing events: %v", eventNames(events2))
	}
}

func TestCityResolvedOnceAndSharedAcrossEndpoints(t *testing.T) {
	pA := &fakeProvider{name: "alpha"}
	pB := &fakeProvider{name: "beta"}
	geocoder := &fakeGeocoder{matches: []geocoding.LocationMatch{{Name: "Padua", Country: "Italy", Lat: 45.4, Lon: 11.9}}}
	srv := newTestServer(t, nil, []providers.WeatherProvider{pA, pB}, nil, geocoder, nil)

	_, body := getBody(t, srv.URL+"/api/v1/weather/current?city=Padua")
	events := parseSSE(t, body)
	if !hasEvent(events, "consensus") {
		t.Fatalf("expected consensus, got %v", eventNames(events))
	}
	if geocoder.callCount() != 1 {
		t.Errorf("expected one geocode call, got %d", geocoder.callCount())
	}
	for _, p := range []*fakeProvider{pA, pB} {
		reqs := p.requests()
		if len(reqs) == 0 {
			t.Fatalf("provider %s was not called", p.name)
		}
		for _, r := range reqs {
			if !r.HasCoordinates() || r.LatVal() != 45.4 || r.LonVal() != 11.9 || r.City != "Padua" {
				t.Errorf("provider %s got unresolved request: %+v", p.name, r)
			}
		}
	}

	// Forecast for the same city reuses the cached geocode and emits done.
	_, fbody := getBody(t, srv.URL+"/api/v1/weather/forecast?city=Padua&days=5")
	fevents := parseSSE(t, fbody)
	if !hasEvent(fevents, "daily") || !hasEvent(fevents, "hourly") || !hasEvent(fevents, "done") {
		t.Errorf("forecast missing events: %v", eventNames(fevents))
	}
	if geocoder.callCount() != 1 {
		t.Errorf("expected geocoder cached across endpoints, got %d calls", geocoder.callCount())
	}
}

func TestResolveErrors(t *testing.T) {
	p := &fakeProvider{name: "alpha"}

	geocoder := &fakeGeocoder{}
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, nil, geocoder, nil)
	resp, body := getBody(t, srv.URL+"/api/v1/weather/current?city=Nowhere")
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(body, "LOCATION_NOT_FOUND") {
		t.Errorf("expected 404 LOCATION_NOT_FOUND, got %d %s", resp.StatusCode, body)
	}

	geocoderErr := &fakeGeocoder{err: errors.New("photon down")}
	srv2 := newTestServer(t, nil, []providers.WeatherProvider{p}, nil, geocoderErr, nil)
	resp2, body2 := getBody(t, srv2.URL+"/api/v1/weather/current?city=Padua")
	if resp2.StatusCode != http.StatusBadGateway || !strings.Contains(body2, "GEOCODER_ERROR") {
		t.Errorf("expected 502 GEOCODER_ERROR, got %d %s", resp2.StatusCode, body2)
	}
	if p.currentCallCount() != 0 {
		t.Errorf("providers should not be called when geocoding fails")
	}
}

func TestValidationErrors(t *testing.T) {
	p := &fakeProvider{name: "alpha"}
	geocoder := &fakeGeocoder{matches: []geocoding.LocationMatch{{Name: "London", Lat: 51.5, Lon: -0.1}}}
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, nil, geocoder, nil)

	tests := []struct {
		query string
		field string
	}{
		{"lat=10", "Lon"},
		{"lon=10", "Lat"},
		{"", "City"},
		{"lat=95&lon=10", "Lat"},
		{"lat=10&lon=181", "Lon"},
		{"city=London&units=standard", "Units"},
		{"city=London&days=15", "Days"},
	}
	for _, tc := range tests {
		resp, body := getBody(t, srv.URL+"/api/v1/weather/current?"+tc.query)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("query %q: expected 400, got %d %s", tc.query, resp.StatusCode, body)
			continue
		}
		var env struct {
			Success bool `json:"success"`
			Error   struct {
				Code    string            `json:"code"`
				Details map[string]string `json:"details"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(body), &env); err != nil {
			t.Fatalf("decode error envelope: %v", err)
		}
		if env.Error.Code != "VALIDATION_ERROR" || env.Error.Details[tc.field] == "" {
			t.Errorf("query %q: expected details for %s, got %+v", tc.query, tc.field, env.Error)
		}
	}
	if p.currentCallCount() != 0 || geocoder.callCount() != 0 {
		t.Errorf("invalid requests must not call providers or geocoder")
	}
}

func TestRateLimitCountsLocationsOnceAndReleasesFailures(t *testing.T) {
	cfg := testConfig()
	cfg.RateLimitNewLocationsPerHour = 1

	p := &fakeProvider{name: "alpha", currentFn: func(_ context.Context, req models.WeatherRequest) (*models.WeatherObservation, error) {
		if req.LatVal() == 2 {
			return nil, errors.New("boom")
		}
		return defaultObservation("alpha", 20), nil
	}}
	srv := newTestServer(t, cfg, []providers.WeatherProvider{p}, nil, &fakeGeocoder{}, nil)

	// Current + forecast for the same location share one slot.
	_, body1 := getBody(t, srv.URL+"/api/v1/weather/current?lat=1&lon=1")
	if !hasEvent(parseSSE(t, body1), "consensus") {
		t.Fatalf("first location should succeed")
	}
	_, body2 := getBody(t, srv.URL+"/api/v1/weather/forecast?lat=1&lon=1")
	if !hasEvent(parseSSE(t, body2), "daily") {
		t.Fatalf("forecast for same location should share the slot: %s", body2)
	}

	// A new location is denied; retry stays denied.
	resp3, body3 := getBody(t, srv.URL+"/api/v1/weather/current?lat=2&lon=2")
	if resp3.StatusCode != http.StatusTooManyRequests || !strings.Contains(body3, "RATE_LIMITED") {
		t.Fatalf("expected 429, got %d %s", resp3.StatusCode, body3)
	}
	if resp3.Header.Get("Retry-After") == "" {
		t.Errorf("expected Retry-After header")
	}
	resp4, _ := getBody(t, srv.URL+"/api/v1/weather/current?lat=2&lon=2")
	if resp4.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected retry to remain 429, got %d", resp4.StatusCode)
	}

	// All-provider failure releases the counted slot, so a later location works.
	cfg2 := testConfig()
	cfg2.RateLimitNewLocationsPerHour = 1
	p2 := &fakeProvider{name: "alpha", currentFn: func(_ context.Context, req models.WeatherRequest) (*models.WeatherObservation, error) {
		if req.LatVal() == 5 {
			return nil, errors.New("boom")
		}
		return defaultObservation("alpha", 20), nil
	}}
	srv2 := newTestServer(t, cfg2, []providers.WeatherProvider{p2}, nil, &fakeGeocoder{}, nil)
	_, failBody := getBody(t, srv2.URL+"/api/v1/weather/current?lat=5&lon=5")
	if !hasEvent(parseSSE(t, failBody), "error") {
		t.Fatalf("expected NO_DATA error stream, got %s", failBody)
	}
	_, okBody := getBody(t, srv2.URL+"/api/v1/weather/current?lat=6&lon=6")
	if !hasEvent(parseSSE(t, okBody), "consensus") {
		t.Fatalf("failed location should not consume slot: %s", okBody)
	}
}

func TestClientCancellationDoesNotPoisonCache(t *testing.T) {
	p := &fakeProvider{name: "slow", currentFn: func(ctx context.Context, _ models.WeatherRequest) (*models.WeatherObservation, error) {
		select {
		case <-time.After(120 * time.Millisecond):
			return defaultObservation("slow", 20), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}}
	cacheClient := memory.New()
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, nil, &fakeGeocoder{}, cacheClient)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/weather/current?lat=10&lon=20", nil)
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}

	// Let the detached fetch + cache write finish.
	time.Sleep(350 * time.Millisecond)

	resp2, body2 := getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20")
	if resp2.Header.Get("X-Cache") != "HIT" {
		t.Fatalf("expected cancelled request to still populate valid cache, got X-Cache=%q body=%s", resp2.Header.Get("X-Cache"), body2)
	}
	events := parseSSE(t, body2)
	if !hasEvent(events, "consensus") {
		t.Fatalf("cached response missing consensus: %v", eventNames(events))
	}
	if p.currentCallCount() != 1 {
		t.Errorf("expected provider called once, got %d", p.currentCallCount())
	}
}

func TestImperialUnitConversionAndLLMRequest(t *testing.T) {
	p := &fakeProvider{
		name: "alpha",
		currentFn: func(context.Context, models.WeatherRequest) (*models.WeatherObservation, error) {
			obs := defaultObservation("alpha", 20)
			obs.FeelsLike = 18
			obs.WindSpeed = 5
			return obs, nil
		},
		dailyFn: func(context.Context, models.WeatherRequest) (*models.ProviderForecast, error) {
			day := time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC)
			return &models.ProviderForecast{Provider: "alpha", Days: []models.DailyForecast{{
				Date: day, TempMin: 10, TempMax: 20, Humidity: 50, WindSpeed: 4, PrecipProb: 0.2, Condition: models.ConditionClear,
			}}}, nil
		},
		hourlyFn: func(context.Context, models.WeatherRequest) (*models.ProviderHourlyForecast, error) {
			hour := time.Now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
			return &models.ProviderHourlyForecast{Provider: "alpha", Hours: []models.HourlyForecast{{
				Time: hour, Temperature: 15, PrecipProb: 0.1, Condition: models.ConditionClear,
			}}}, nil
		},
	}
	llmSvc := &fakeLLM{active: true, reply: "AI consensus summary"}
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, llmSvc, &fakeGeocoder{}, nil)

	_, body := getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20&units=imperial")
	events := parseSSE(t, body)
	if strings.Contains(body, "fallback") {
		t.Errorf("expected LLM summary, got fallback: %s", body)
	}
	providerData := eventData(events, "provider")
	if !strings.Contains(providerData, `"temperature":68`) || !strings.Contains(providerData, `"wind_speed":11.18468`) {
		t.Errorf("provider event not converted to imperial: %s", providerData)
	}
	consensusData := eventData(events, "consensus")
	if !strings.Contains(consensusData, `"temperature":68`) || !strings.Contains(consensusData, `"feels_like":64.4`) {
		t.Errorf("consensus not converted to imperial: %s", consensusData)
	}
	var summary struct {
		Summary string `json:"summary"`
	}
	_ = json.Unmarshal([]byte(eventData(events, "summary")), &summary)
	if summary.Summary != "AI consensus summary" {
		t.Errorf("expected LLM summary, got %q", summary.Summary)
	}
	captured := llmSvc.captured()
	if captured.Units != "imperial" || captured.Temperature != 68 || captured.FeelsLike != 64.4 || captured.WindSpeed != 11.18468 {
		t.Errorf("LLM request not converted to imperial: %+v", captured)
	}

	_, fbody := getBody(t, srv.URL+"/api/v1/weather/forecast?lat=10&lon=20&units=imperial")
	fevents := parseSSE(t, fbody)
	dailyData := eventData(fevents, "daily")
	if !strings.Contains(dailyData, `"temp_max":68`) || !strings.Contains(dailyData, `"temp_min":50`) {
		t.Errorf("daily consensus not converted to imperial: %s", dailyData)
	}
	hourlyData := eventData(fevents, "hourly")
	if !strings.Contains(hourlyData, `"temperature":59`) {
		t.Errorf("hourly consensus not converted to imperial: %s", hourlyData)
	}
	providerDaily := eventData(fevents, "provider_daily")
	if !strings.Contains(providerDaily, `"temp_max":68`) || !strings.Contains(providerDaily, `"wind_speed":8.947744`) {
		t.Errorf("provider_daily not converted to imperial: %s", providerDaily)
	}
	if !hasEvent(fevents, "done") {
		t.Errorf("forecast missing done event: %v", eventNames(fevents))
	}
}

func TestFallbackWhenLLMFails(t *testing.T) {
	p := &fakeProvider{name: "alpha"}
	llmSvc := &fakeLLM{active: true, err: errors.New("upstream down")}
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, llmSvc, &fakeGeocoder{}, nil)

	_, body := getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20")
	events := parseSSE(t, body)
	var summary struct {
		Summary  string `json:"summary"`
		Fallback bool   `json:"fallback"`
	}
	if err := json.Unmarshal([]byte(eventData(events, "summary")), &summary); err != nil {
		t.Fatal(err)
	}
	if !summary.Fallback || summary.Summary == "" {
		t.Errorf("expected fallback summary on LLM failure, got %+v", summary)
	}
	if strings.Contains(body, "upstream down") {
		t.Errorf("LLM upstream error leaked to client: %s", body)
	}
}

func TestLocationSearchCacheValidationAndRateLimit(t *testing.T) {
	geocoder := &fakeGeocoder{matches: []geocoding.LocationMatch{{Name: "Padua", Admin1: "Veneto", Country: "Italy", Lat: 45.4, Lon: 11.9}}}
	cfg := testConfig()
	cfg.RateLimitSearchesPerHour = 2
	cacheClient := memory.New()
	srv := newTestServer(t, cfg, nil, nil, geocoder, cacheClient)

	resp, body := getBody(t, srv.URL+"/api/v1/locations/search?q=Pa")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "Padua") {
		t.Fatalf("unexpected search response: %d %s", resp.StatusCode, body)
	}
	// Same query is served from cache (geocoder still called once).
	_, _ = getBody(t, srv.URL+"/api/v1/locations/search?q=pa")
	if geocoder.callCount() != 1 {
		t.Errorf("expected cached search, geocoder calls=%d", geocoder.callCount())
	}

	// Short query returns empty array without geocoding.
	_, shortBody := getBody(t, srv.URL+"/api/v1/locations/search?q=a")
	if !strings.Contains(shortBody, `"data":[]`) {
		t.Errorf("expected empty array for short query, got %s", shortBody)
	}

	// Overlong query rejected.
	longQ := strings.Repeat("x", 101)
	respLong, longBody := getBody(t, srv.URL+"/api/v1/locations/search?q="+longQ)
	if respLong.StatusCode != http.StatusBadRequest || !strings.Contains(longBody, "VALIDATION_ERROR") {
		t.Errorf("expected 400 for overlong query, got %d %s", respLong.StatusCode, longBody)
	}

	// Third request in the window is rate-limited (first search consumed 1; cached repeat consumed 1 too).
	respLimited, limitedBody := getBody(t, srv.URL+"/api/v1/locations/search?q=Rome")
	if respLimited.StatusCode != http.StatusTooManyRequests || !strings.Contains(limitedBody, "RATE_LIMITED") {
		t.Errorf("expected 429 search rate limit, got %d %s", respLimited.StatusCode, limitedBody)
	}

	// Geocoder failure maps to 502.
	errGeocoder := &fakeGeocoder{err: errors.New("boom")}
	srvErr := newTestServer(t, cfg, nil, nil, errGeocoder, memory.New())
	respErr, errBody := getBody(t, srvErr.URL+"/api/v1/locations/search?q=Padua")
	if respErr.StatusCode != http.StatusBadGateway || !strings.Contains(errBody, "GEOCODER_ERROR") {
		t.Errorf("expected 502 GEOCODER_ERROR, got %d %s", respErr.StatusCode, errBody)
	}
}

type failingPingCache struct{ cache.Cache }

func (failingPingCache) Ping(context.Context) error { return errors.New("down") }

func TestHealthReadinessAndErrorEnvelopes(t *testing.T) {
	cacheClient := memory.New()
	srv := newTestServer(t, nil, nil, nil, &fakeGeocoder{}, cacheClient)

	resp, body := getBody(t, srv.URL+"/health")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"status":"ok"`) {
		t.Errorf("unexpected health response: %d %s", resp.StatusCode, body)
	}
	if strings.Contains(body, "go_version") {
		t.Errorf("health should not leak go_version: %s", body)
	}
	if resp.Header.Get("X-Request-ID") == "" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing security/request-id headers: %v", resp.Header)
	}
	if resp2, body2 := getBody(t, srv.URL+"/health/ready"); resp2.StatusCode != http.StatusOK || !strings.Contains(body2, `"status":"ready"`) {
		t.Errorf("unexpected ready response: %d %s", resp2.StatusCode, body2)
	}

	srvFail := newTestServer(t, nil, nil, nil, &fakeGeocoder{}, failingPingCache{cacheClient})
	if resp3, body3 := getBody(t, srvFail.URL+"/health/ready"); resp3.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body3, "NOT_READY") {
		t.Errorf("expected 503 NOT_READY, got %d %s", resp3.StatusCode, body3)
	}

	if resp4, body4 := getBody(t, srv.URL+"/api/v1/nope"); resp4.StatusCode != http.StatusNotFound || !strings.Contains(body4, "NOT_FOUND") {
		t.Errorf("expected JSON 404, got %d %s", resp4.StatusCode, body4)
	}
	postResp, err := http.Post(srv.URL+"/health", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer postResp.Body.Close()
	postBody, _ := io.ReadAll(postResp.Body)
	if postResp.StatusCode != http.StatusMethodNotAllowed || !strings.Contains(string(postBody), "METHOD_NOT_ALLOWED") {
		t.Errorf("expected JSON 405, got %d %s", postResp.StatusCode, postBody)
	}
}

func TestNoProvidersConfigured(t *testing.T) {
	srv := newTestServer(t, nil, []providers.WeatherProvider{}, nil, &fakeGeocoder{}, nil)
	resp, body := getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20")
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body, "NO_PROVIDERS") {
		t.Errorf("expected 503 NO_PROVIDERS, got %d %s", resp.StatusCode, body)
	}
}

func TestProviderErrorIsSanitizedAndNotCached(t *testing.T) {
	p := &fakeProvider{name: "bad", currentFn: func(context.Context, models.WeatherRequest) (*models.WeatherObservation, error) {
		return nil, errors.New("upstream secret detail")
	}}
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, nil, &fakeGeocoder{}, nil)

	_, body := getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20")
	if strings.Contains(body, "upstream secret detail") {
		t.Errorf("provider error detail leaked to client: %s", body)
	}
	events := parseSSE(t, body)
	if !hasEvent(events, "error") || !hasEvent(events, "done") {
		t.Fatalf("expected error and done events, got %v", eventNames(events))
	}
	for _, ev := range events {
		if ev.Name == "provider" && !strings.Contains(ev.Data, `"error":"provider request failed"`) {
			t.Errorf("expected sanitized provider error, got %s", ev.Data)
		}
	}

	// Zero-observation responses are not cached: provider is called again.
	_, _ = getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20")
	if p.currentCallCount() != 2 {
		t.Errorf("expected retry to hit provider again (no negative cache), got %d calls", p.currentCallCount())
	}
}

func TestSpoofedForwardedForIgnoredWithoutTrustedProxy(t *testing.T) {
	cfg := testConfig()
	cfg.RateLimitNewLocationsPerHour = 1
	cfg.TrustedProxies = ""
	p := &fakeProvider{name: "alpha"}
	srv := newTestServer(t, cfg, []providers.WeatherProvider{p}, nil, &fakeGeocoder{}, nil)

	do := func(path, xff string) *http.Response {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+path, nil)
		req.Header.Set("X-Forwarded-For", xff)
		resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp
	}

	if resp := do("/api/v1/weather/current?lat=1&lon=1", "8.8.8.8"); resp.StatusCode != http.StatusOK {
		t.Fatalf("expected first location 200, got %d", resp.StatusCode)
	}
	if resp := do("/api/v1/weather/current?lat=2&lon=2", "9.9.9.9"); resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected spoofed XFF to be ignored (429), got %d", resp.StatusCode)
	}
}

func TestLocationMetaEnrichmentCachesTimezoneAndElevation(t *testing.T) {
	metaCalls := 0
	metaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metaCalls++
		_ = json.NewEncoder(w).Encode(map[string]any{"timezone": "Europe/Rome", "elevation": 123.4})
	}))
	defer metaSrv.Close()

	cfg := testConfig()
	cfg.OpenMeteoBaseURL = metaSrv.URL
	p := &fakeProvider{name: "alpha"}
	geocoder := &fakeGeocoder{matches: []geocoding.LocationMatch{{Name: "Padua", Country: "Italy", Lat: 45.4, Lon: 11.9}}}
	srv := newTestServer(t, cfg, []providers.WeatherProvider{p}, nil, geocoder, memory.New())

	_, body := getBody(t, srv.URL+"/api/v1/weather/current?city=Padua")
	events := parseSSE(t, body)
	if !hasEvent(events, "consensus") {
		t.Fatalf("expected consensus, got %v", eventNames(events))
	}
	consensusData := eventData(events, "consensus")
	if !strings.Contains(consensusData, `"timezone":"Europe/Rome"`) {
		t.Errorf("expected timezone fallback from meta enrichment, got %s", consensusData)
	}
	reqs := p.requests()
	if len(reqs) != 1 || reqs[0].Timezone != "Europe/Rome" || reqs[0].Elevation == nil || *reqs[0].Elevation != 123.4 {
		t.Errorf("expected provider request enriched with timezone/elevation, got %+v", reqs)
	}
	if metaCalls != 1 {
		t.Errorf("expected 1 meta call, got %d", metaCalls)
	}

	// Forecast for the same city reuses both the geocode and meta cache.
	_, fbody := getBody(t, srv.URL+"/api/v1/weather/forecast?city=Padua&days=5")
	if !hasEvent(parseSSE(t, fbody), "daily") {
		t.Errorf("expected forecast daily event")
	}
	if metaCalls != 1 {
		t.Errorf("expected cached meta lookup across endpoints, got %d calls", metaCalls)
	}
}

func TestImperialConversionsIncludeNewOptionalFields(t *testing.T) {
	p := &fakeProvider{name: "alpha", currentFn: func(context.Context, models.WeatherRequest) (*models.WeatherObservation, error) {
		obs := defaultObservation("alpha", 20)
		gust, dew, cloud, uv := 6.0, 10.0, 55.0, 4.0
		obs.WindGust = &gust
		obs.DewPoint = &dew
		obs.CloudCover = &cloud
		obs.UVIndex = &uv
		obs.Pressure = 1015
		return obs, nil
	}}
	srv := newTestServer(t, nil, []providers.WeatherProvider{p}, nil, &fakeGeocoder{}, nil)
	_, body := getBody(t, srv.URL+"/api/v1/weather/current?lat=10&lon=20&units=imperial")
	consensusData := eventData(parseSSE(t, body), "consensus")
	if !strings.Contains(consensusData, `"wind_gust":13.421616`) || !strings.Contains(consensusData, `"dew_point":50`) {
		t.Errorf("expected imperial gust/dew conversion, got %s", consensusData)
	}
	if !strings.Contains(consensusData, `"cloud_cover":55`) || !strings.Contains(consensusData, `"pressure":1015`) || !strings.Contains(consensusData, `"uv_index":4`) {
		t.Errorf("expected unchanged cloud/pressure/uv fields, got %s", consensusData)
	}
}
