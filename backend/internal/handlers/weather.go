package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/amirhosein/weather-fusion/internal/cache"
	"github.com/amirhosein/weather-fusion/internal/config"
	"github.com/amirhosein/weather-fusion/internal/consensus"
	"github.com/amirhosein/weather-fusion/internal/geocoding"
	"github.com/amirhosein/weather-fusion/internal/llm"
	"github.com/amirhosein/weather-fusion/internal/middleware"
	"github.com/amirhosein/weather-fusion/internal/models"
	"github.com/amirhosein/weather-fusion/internal/providers"
	"github.com/amirhosein/weather-fusion/internal/units"
	"github.com/amirhosein/weather-fusion/pkg/response"
)

const (
	// providerFetchTimeout caps how long consensus waits for slow providers.
	providerFetchTimeout = 6 * time.Second
	// llmTimeout caps the AI interpretation call (deterministic fallback is used on timeout).
	llmTimeout = 15 * time.Second
	// workTimeout is the detached budget for completing a fetch + cache write
	// even if the client disconnects mid-stream.
	workTimeout = 25 * time.Second
	// cacheWriteTimeout bounds the post-stream cache write.
	cacheWriteTimeout = 5 * time.Second
	// geocodeCacheTTL caches city -> coordinates lookups.
	geocodeCacheTTL = 24 * time.Hour
)

var errLocationNotFound = errors.New("location not found")

// WeatherHandler streams weather data fanned out across all configured providers.
type WeatherHandler struct {
	providers  []providers.WeatherProvider
	llm        llm.LLMService
	geocoder   geocoding.LocationSearch
	cache      cache.Cache
	cfg        *config.Config
	log        *slog.Logger
	metaClient *http.Client
}

// NewWeatherHandler creates a WeatherHandler.
func NewWeatherHandler(provs []providers.WeatherProvider, llmService llm.LLMService, geocoder geocoding.LocationSearch, cacheClient cache.Cache, cfg *config.Config, log *slog.Logger) *WeatherHandler {
	return &WeatherHandler{
		providers:  provs,
		llm:        llmService,
		geocoder:   geocoder,
		cache:      cacheClient,
		cfg:        cfg,
		log:        log.With("handler", "weather"),
		metaClient: &http.Client{Timeout: 3 * time.Second},
	}
}

// providerEvent is the payload sent for each "provider" SSE event.
type providerEvent struct {
	Provider string                     `json:"provider"`
	Status   string                     `json:"status"`
	Data     *models.WeatherObservation `json:"data,omitempty"`
	Error    string                     `json:"error,omitempty"`
}

// resolveRequest resolves a city-only request once to canonical coordinates so
// every provider queries the exact same point. Coordinate requests pass
// through unchanged.
func (h *WeatherHandler) resolveRequest(ctx context.Context, req *models.WeatherRequest) (geocoding.LocationMatch, error) {
	if req.HasCoordinates() {
		h.enrichLocationMeta(ctx, req)
		return geocoding.LocationMatch{
			Name: req.City,
			Lat:  req.LatVal(),
			Lon:  req.LonVal(),
		}, nil
	}

	cacheKey := "geocode:v1:" + strings.ToLower(strings.TrimSpace(req.City))
	if h.cache != nil {
		if raw, err := h.cache.Get(ctx, cacheKey); err == nil {
			var m geocoding.LocationMatch
			if json.Unmarshal([]byte(raw), &m) == nil && m.Name != "" {
				lat, lon := m.Lat, m.Lon
				req.Lat, req.Lon, req.City = &lat, &lon, m.Name
				h.enrichLocationMeta(ctx, req)
				return m, nil
			}
		} else if err != cache.ErrCacheMiss {
			h.log.WarnContext(ctx, "geocode cache lookup failed", "error", err)
		}
	}

	if h.geocoder == nil {
		return geocoding.LocationMatch{}, errors.New("geocoder not configured")
	}
	matches, err := h.geocoder.Search(ctx, req.City, 1)
	if err != nil {
		return geocoding.LocationMatch{}, err
	}
	if len(matches) == 0 {
		return geocoding.LocationMatch{}, errLocationNotFound
	}
	m := matches[0]
	if h.cache != nil {
		setCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := h.cache.Set(setCtx, cacheKey, m, geocodeCacheTTL); err != nil {
			h.log.WarnContext(ctx, "failed to cache geocode result", "error", err)
		}
		cancel()
	}
	lat, lon := m.Lat, m.Lon
	req.Lat, req.Lon, req.City = &lat, &lon, m.Name
	h.enrichLocationMeta(ctx, req)
	return m, nil
}

func (h *WeatherHandler) writeResolveError(c *gin.Context, err error) {
	if errors.Is(err, errLocationNotFound) {
		response.Error(c, http.StatusNotFound, "LOCATION_NOT_FOUND", "location not found")
		return
	}
	h.log.WarnContext(c.Request.Context(), "location resolution failed", "error", err)
	response.Error(c, http.StatusBadGateway, "GEOCODER_ERROR", "location search unavailable")
}

func (h *WeatherHandler) summarizeRequest(result *models.ConsensusResult, u string) llm.SummarizeRequest {
	var minTemp, maxTemp float64
	readings := make([]llm.ProviderReading, 0, len(result.Providers))
	if len(result.Providers) > 0 {
		minTemp = result.Providers[0].Temperature
		maxTemp = result.Providers[0].Temperature
		for _, p := range result.Providers {
			if p.Temperature < minTemp {
				minTemp = p.Temperature
			}
			if p.Temperature > maxTemp {
				maxTemp = p.Temperature
			}
			readings = append(readings, llm.ProviderReading{
				Provider:    p.Provider,
				Temperature: p.Temperature,
				Condition:   string(p.Condition),
				Humidity:    p.Humidity,
			})
		}
	} else {
		minTemp, maxTemp = result.Temperature, result.Temperature
	}
	req := llm.SummarizeRequest{
		City:        result.Location.City,
		Units:       units.Metric,
		Temperature: result.Temperature,
		FeelsLike:   result.FeelsLike,
		TempMin:     minTemp,
		TempMax:     maxTemp,
		TempSpread:  maxTemp - minTemp,
		TempStdDev:  result.TempStdDev,
		Humidity:    result.Humidity,
		WindSpeed:   result.WindSpeed,
		PrecipProb:  result.PrecipProb,
		Condition:   string(result.Condition),
		Confidence:  result.Confidence,
		Providers:   readings,
	}
	return convertSummarizeRequest(req, u)
}

// Current godoc
//
//	@Summary     Stream current weather
//	@Description Fans out to all providers concurrently and streams each result as it
//	@Description arrives via SSE, followed by a merged consensus event, then a
//	@Description separate summary event and a terminal done event.
//	@Tags        weather
//	@Produce     text/event-stream
//	@Param       city query string false "City name"
//	@Param       lat  query number false "Latitude"
//	@Param       lon  query number false "Longitude"
//	@Router      /weather/current [get]
func (h *WeatherHandler) Current(c *gin.Context) {
	var req models.WeatherRequest
	if !middleware.BindQueryAndValidate(c, &req) {
		return
	}
	if len(h.providers) == 0 {
		response.Error(c, http.StatusServiceUnavailable, "NO_PROVIDERS", "no weather providers configured")
		return
	}

	ctx := c.Request.Context()
	match, err := h.resolveRequest(ctx, &req)
	if err != nil {
		h.writeResolveError(c, err)
		return
	}
	key := cacheKey("current", req)
	if h.tryServeFromCache(c, key) {
		return
	}
	counted, ok := h.allowLocation(c, req)
	if !ok {
		return
	}

	// Detached work context: finish the fetch and populate the cache even if
	// the client disconnects mid-stream; bounded by workTimeout/fetch timeout.
	workCtx, cancelWork := context.WithTimeout(context.Background(), workTimeout)
	defer cancelWork()
	fetchCtx, cancelFetch := context.WithTimeout(workCtx, providerFetchTimeout)
	defer cancelFetch()

	events := make(chan providerEvent, len(h.providers))
	var wg sync.WaitGroup
	for _, p := range h.providers {
		wg.Add(1)
		go func(p providers.WeatherProvider) {
			defer wg.Done()
			obs, err := p.FetchCurrent(fetchCtx, req)
			if err != nil {
				h.log.WarnContext(ctx, "provider fetch failed", "provider", p.Name(), "error", err)
				msg := "provider request failed"
				if errors.Is(err, context.DeadlineExceeded) {
					msg = "provider timed out"
				}
				events <- providerEvent{Provider: p.Name(), Status: "error", Error: msg}
				return
			}
			events <- providerEvent{Provider: p.Name(), Status: "ok", Data: obs}
		}(p)
	}
	go func() {
		wg.Wait()
		close(events)
	}()

	prepareSSE(c)
	c.Header("X-Cache", "MISS")

	u := units.Normalize(req.Units)
	var recorded []cachedSSEEvent
	clientGone := false
	emit := func(name string, payload any) {
		if b, err := json.Marshal(payload); err == nil {
			recorded = append(recorded, cachedSSEEvent{Event: name, Data: b})
		}
		if !clientGone {
			c.SSEvent(name, payload)
		}
	}

	observations := make([]*models.WeatherObservation, 0, len(h.providers))
	handleEvent := func(ev providerEvent) {
		if ev.Data != nil {
			observations = append(observations, ev.Data)
		}
		out := ev
		if ev.Data != nil {
			out.Data = convertObservation(ev.Data, u)
		}
		emit("provider", out)
	}

	clientGone = c.Stream(func(w io.Writer) bool {
		ev, ok := <-events
		if !ok {
			return false
		}
		handleEvent(ev)
		return true
	})
	if clientGone {
		for ev := range events {
			handleEvent(ev)
		}
	}

	if len(observations) == 0 {
		emit("error", gin.H{"code": "NO_DATA", "message": "no providers returned data"})
		emit("done", gin.H{})
		if !clientGone {
			c.Writer.Flush()
		}
		if counted {
			h.releaseLocation(c.ClientIP(), req)
		}
		return
	}

	resultMetric := consensus.Merge(observations, len(h.providers))
	if resultMetric.Location.City == "" {
		resultMetric.Location.City = match.Name
	}
	if resultMetric.Location.Country == "" {
		resultMetric.Location.Country = match.Country
	}
	if resultMetric.Location.Timezone == "" {
		resultMetric.Location.Timezone = req.Timezone
	}
	if resultMetric.Location.Latitude == 0 && resultMetric.Location.Longitude == 0 && req.HasCoordinates() {
		resultMetric.Location.Latitude = req.LatVal()
		resultMetric.Location.Longitude = req.LonVal()
	}

	emit("consensus", convertConsensus(resultMetric, u))
	if !clientGone {
		c.Writer.Flush()
	}

	llmReq := h.summarizeRequest(resultMetric, u)
	var summaryPayload gin.H
	if h.llm != nil && h.llm.Enabled() {
		llmCtx, cancelLLM := context.WithTimeout(workCtx, llmTimeout)
		resp, err := h.llm.Summarize(llmCtx, llmReq)
		cancelLLM()
		if err != nil {
			h.log.WarnContext(ctx, "llm summarize failed", "error", err)
			summaryPayload = gin.H{"summary": llm.FallbackSummary(llmReq), "fallback": true}
		} else {
			summaryPayload = gin.H{"summary": resp.Content}
		}
	} else {
		summaryPayload = gin.H{"summary": llm.FallbackSummary(llmReq), "fallback": true}
	}
	emit("summary", summaryPayload)
	emit("done", gin.H{})
	if !clientGone {
		c.Writer.Flush()
	}

	if h.cache != nil && workCtx.Err() == nil {
		setCtx, cancel := context.WithTimeout(context.Background(), cacheWriteTimeout)
		defer cancel()
		if err := h.cache.Set(setCtx, key, recorded, h.cfg.CacheTTL); err != nil {
			h.log.WarnContext(ctx, "failed to cache weather response", "error", err)
		}
	}
}

// dailyProviderEvent is the payload sent for each "provider_daily" SSE event.
type dailyProviderEvent struct {
	Provider string                   `json:"provider"`
	Status   string                   `json:"status"`
	Data     *models.ProviderForecast `json:"data,omitempty"`
	Error    string                   `json:"error,omitempty"`
}

// hourlyProviderEvent is the payload sent for each "provider_hourly" SSE event.
type hourlyProviderEvent struct {
	Provider string                         `json:"provider"`
	Status   string                         `json:"status"`
	Data     *models.ProviderHourlyForecast `json:"data,omitempty"`
	Error    string                         `json:"error,omitempty"`
}

// Forecast godoc
//
//	@Summary     Stream daily and hourly forecast
//	@Description Fans out FetchForecast and FetchHourly to all providers concurrently,
//	@Description streaming "provider_daily"/"provider_hourly" events as each arrives,
//	@Description followed by merged "daily" and "hourly" consensus events and a
//	@Description terminal done event.
//	@Tags        weather
//	@Produce     text/event-stream
//	@Param       city query string false "City name"
//	@Param       lat  query number false "Latitude"
//	@Param       lon  query number false "Longitude"
//	@Router      /weather/forecast [get]
func (h *WeatherHandler) Forecast(c *gin.Context) {
	var req models.WeatherRequest
	if !middleware.BindQueryAndValidate(c, &req) {
		return
	}
	if len(h.providers) == 0 {
		response.Error(c, http.StatusServiceUnavailable, "NO_PROVIDERS", "no weather providers configured")
		return
	}

	ctx := c.Request.Context()
	if _, err := h.resolveRequest(ctx, &req); err != nil {
		h.writeResolveError(c, err)
		return
	}
	key := cacheKey("forecast", req)
	if h.tryServeFromCache(c, key) {
		return
	}
	counted, ok := h.allowLocation(c, req)
	if !ok {
		return
	}

	workCtx, cancelWork := context.WithTimeout(context.Background(), workTimeout)
	defer cancelWork()
	fetchCtx, cancelFetch := context.WithTimeout(workCtx, providerFetchTimeout)
	defer cancelFetch()

	hourlyReq := req
	if hourlyReq.Days == 0 || hourlyReq.Days > 2 {
		hourlyReq.Days = 2
	}

	dailyEvents := make(chan dailyProviderEvent, len(h.providers))
	hourlyEvents := make(chan hourlyProviderEvent, len(h.providers))

	var wg sync.WaitGroup
	for _, p := range h.providers {
		wg.Add(2)
		go func(p providers.WeatherProvider) {
			defer wg.Done()
			fc, err := p.FetchForecast(fetchCtx, req)
			if err != nil {
				h.log.WarnContext(ctx, "forecast fetch failed", "provider", p.Name(), "error", err)
				msg := "provider request failed"
				if errors.Is(err, context.DeadlineExceeded) {
					msg = "provider timed out"
				}
				dailyEvents <- dailyProviderEvent{Provider: p.Name(), Status: "error", Error: msg}
				return
			}
			dailyEvents <- dailyProviderEvent{Provider: p.Name(), Status: "ok", Data: fc}
		}(p)
		go func(p providers.WeatherProvider) {
			defer wg.Done()
			hf, err := p.FetchHourly(fetchCtx, hourlyReq)
			if err != nil {
				h.log.WarnContext(ctx, "hourly fetch failed", "provider", p.Name(), "error", err)
				msg := "provider request failed"
				if errors.Is(err, context.DeadlineExceeded) {
					msg = "provider timed out"
				}
				hourlyEvents <- hourlyProviderEvent{Provider: p.Name(), Status: "error", Error: msg}
				return
			}
			hf.Hours = providers.TrimHourly(hf.Hours, 48)
			hourlyEvents <- hourlyProviderEvent{Provider: p.Name(), Status: "ok", Data: hf}
		}(p)
	}
	go func() {
		wg.Wait()
		close(dailyEvents)
		close(hourlyEvents)
	}()

	prepareSSE(c)
	c.Header("X-Cache", "MISS")

	u := units.Normalize(req.Units)
	var recorded []cachedSSEEvent
	clientGone := false
	emit := func(name string, payload any) {
		if b, err := json.Marshal(payload); err == nil {
			recorded = append(recorded, cachedSSEEvent{Event: name, Data: b})
		}
		if !clientGone {
			c.SSEvent(name, payload)
		}
	}

	dailyForecasts := make([]*models.ProviderForecast, 0, len(h.providers))
	hourlyForecasts := make([]*models.ProviderHourlyForecast, 0, len(h.providers))

	processDaily := func(ev dailyProviderEvent) {
		if ev.Data != nil {
			dailyForecasts = append(dailyForecasts, ev.Data)
		}
		out := ev
		if ev.Data != nil {
			out.Data = convertProviderForecast(ev.Data, u)
		}
		emit("provider_daily", out)
	}
	processHourly := func(ev hourlyProviderEvent) {
		if ev.Data != nil {
			hourlyForecasts = append(hourlyForecasts, ev.Data)
		}
		out := ev
		if ev.Data != nil {
			out.Data = convertProviderHourly(ev.Data, u)
		}
		emit("provider_hourly", out)
	}

	dailyDone, hourlyDone := false, false
	clientGone = c.Stream(func(w io.Writer) bool {
		select {
		case ev, ok := <-dailyEvents:
			if !ok {
				dailyDone = true
				dailyEvents = nil
			} else {
				processDaily(ev)
			}
		case ev, ok := <-hourlyEvents:
			if !ok {
				hourlyDone = true
				hourlyEvents = nil
			} else {
				processHourly(ev)
			}
		}
		return !(dailyDone && hourlyDone)
	})
	if clientGone {
		for dailyEvents != nil || hourlyEvents != nil {
			select {
			case ev, ok := <-dailyEvents:
				if !ok {
					dailyEvents = nil
				} else {
					processDaily(ev)
				}
			case ev, ok := <-hourlyEvents:
				if !ok {
					hourlyEvents = nil
				} else {
					processHourly(ev)
				}
			}
		}
	}

	if len(dailyForecasts) > 0 {
		emit("daily", convertDaily(consensus.MergeDaily(dailyForecasts), u))
	} else {
		emit("daily", gin.H{"error": "no providers returned daily data"})
	}
	if !clientGone {
		c.Writer.Flush()
	}

	if len(hourlyForecasts) > 0 {
		emit("hourly", convertHourlyConsensus(consensus.MergeHourly(hourlyForecasts), u))
	} else {
		emit("hourly", gin.H{"error": "no providers returned hourly data"})
	}
	emit("done", gin.H{})
	if !clientGone {
		c.Writer.Flush()
	}

	if len(dailyForecasts) == 0 && len(hourlyForecasts) == 0 {
		if counted {
			h.releaseLocation(c.ClientIP(), req)
		}
		return
	}

	if h.cache != nil && workCtx.Err() == nil {
		setCtx, cancel := context.WithTimeout(context.Background(), cacheWriteTimeout)
		defer cancel()
		if err := h.cache.Set(setCtx, key, recorded, h.cfg.CacheTTL); err != nil {
			h.log.WarnContext(ctx, "failed to cache forecast response", "error", err)
		}
	}
}
