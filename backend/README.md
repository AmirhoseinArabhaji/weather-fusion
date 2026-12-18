# Backend — Weather Fusion

Go backend for Weather Fusion. Resolves locations, fetches weather data from configured providers concurrently, normalizes it to canonical units, computes consensus/confidence, optionally generates an LLM interpretation (with deterministic fallback), caches normalized SSE events in Redis, and serves streaming JSON/SSE APIs.

---

## Stack

- **Go 1.24+**
- **Gin** — HTTP router/middleware
- **Redis (go-redis v9)** — event cache, geocode cache, atomic rate limiting
- **slog** — structured logging
- **Air** — hot reload for development

PostgreSQL was removed: no repositories or migrations existed and the service was never queried.

---

## Project Structure

```
backend/
├── cmd/api/                  Entrypoint (main) and dependency wiring
├── internal/
│   ├── cache/                Cache interface, Redis implementation, in-memory test cache
│   ├── config/               Typed env config + validation
│   ├── consensus/            Multi-provider merging, confidence, deterministic tie-breaks
│   ├── geocoding/            LocationSearch interface + Photon implementation
│   ├── handlers/             Gin handlers (health, locations, weather SSE, cache/rate limits)
│   ├── llm/                  LLMService interface, prompt/fallback, Gemini + OmniRoute clients
│   ├── middleware/           Recovery, request ID, logger, CORS, security headers, validation
│   ├── models/               Domain types and request validation
│   ├── providers/            WeatherProvider adapters (Open-Meteo, MET Norway, OpenWeather,
│   │                         WeatherAPI, Visual Crossing, Tomorrow.io, Weatherbit)
│   └── units/                Canonical metric ↔ imperial conversion helpers
└── pkg/
    ├── logger/               slog configuration
    └── response/             JSON envelope helpers
```

---

## Getting Started

```bash
cp .env.example .env
# Fill in whichever provider API keys you have (all optional)
```

Start Redis from the repo root:

```bash
make infra-up
```

Run the API:

```bash
make dev      # Air hot reload
# or
make run      # build + run ./tmp/weather-fusion
# or
go run ./cmd/api
```

---

## Configuration

See [`.env.example`](.env.example). Key variables:

| Variable | Description |
|----------|-------------|
| `APP_PORT` | HTTP port (default `8080`) |
| `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB` | Redis connection (required) |
| `CACHE_TTL_SECONDS` | Weather cache TTL (default `300`) |
| `OPENWEATHER_API_KEY`, `WEATHERAPI_KEY`, `VISUALCROSSING_API_KEY`, `TOMORROWIO_API_KEY`, `WEATHERBIT_API_KEY` | Optional provider keys; providers without a key are skipped at startup |
| `OPENMETEO_BASE_URL`, `METNO_BASE_URL`, `METNO_USER_AGENT` | Keyless providers (always enabled) |
| `LLM_PROVIDER` | `omniroute`, `gemini`, or `none` (default `omniroute`) |
| `OMNIROUTE_BASE_URL`, `OMNIROUTE_API_KEY`, `OMNIROUTE_MODEL`, `OMNIROUTE_MAX_TOKENS` | OpenAI-compatible gateway settings; disabled unless URL + key are set |
| `GEMINI_API_KEY`, `GEMINI_MODEL`, `GEMINI_MAX_TOKENS` | Gemini settings; disabled unless key is set |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins |
| `TRUSTED_PROXIES` | IPs/CIDRs allowed to set `X-Forwarded-For` (default localhost + Docker private ranges) |
| `RATE_LIMIT_NEW_LOCATIONS_PER_HOUR` | Distinct new locations per client per hour (default `5`; current + forecast share one slot) |
| `RATE_LIMIT_SEARCHES_PER_HOUR` | Autocomplete searches per client per hour (default `120`) |
| `LOG_LEVEL`, `LOG_FORMAT` | `debug|info|warn|error`, `json|text` |

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness check |
| GET | `/health/ready` | Readiness check (pings Redis) |
| GET | `/api/v1/weather/current` | SSE: `provider` events, `consensus`, `summary`, `done` |
| GET | `/api/v1/weather/forecast` | SSE: `provider_daily`, `provider_hourly`, `daily`, `hourly`, `done` |
| GET | `/api/v1/locations/search?q=&limit=` | Cached Photon place search |

Query parameters for weather endpoints:

- `lat` + `lon` (both required together, validated ranges `[-90,90]` / `[-180,180]`), or `city`
- `days` (1–14; 0 uses provider defaults; hourly requests are capped to a 2-day window)
- `units=metric` (default) or `units=imperial` — consensus math always runs in canonical metric units and output is converted for imperial requests

Error responses use `{"success":false,"error":{"code","message","details?"}}` with appropriate HTTP status (`400 VALIDATION_ERROR`, `404 LOCATION_NOT_FOUND`, `429 RATE_LIMITED` + `Retry-After`, `502 GEOCODER_ERROR`, `503 NO_PROVIDERS`/`NOT_READY`). Unknown routes/methods return JSON 404/405.

SSE responses are served with `X-Cache: HIT|MISS`, `X-Request-ID`, and a terminal `done` event. Provider raw JSON responses are never serialized to clients or cached.

---

## Behavior Notes

- **Provider filtering:** only providers reporting `Configured() == true` are registered; keyless Open-Meteo/MET Norway always run. MET Norway requires its `User-Agent`.
- **Canonical units:** adapters always request/fetch metric values; `internal/units` converts at the API edge (and in LLM prompts) for imperial requests.
- **Location resolution:** city queries are geocoded once through Photon (cached 24h) so every provider receives the same coordinates; providers prefer coordinates over city text. A cached keyless Open-Meteo metadata lookup resolves the canonical timezone and elevation, used for local-day alignment and MET Norway's `altitude` parameter.
- **Provider data:** real precipitation probabilities are used where available (Open-Meteo current ensemble probability, MET Norway complete `probability_of_precipitation`, Tomorrow.io, WeatherAPI hourly/daily rain+snow combined, Weatherbit/Visual Crossing forecast probabilities, OpenWeather 3h `pop`). Condition codes/preciptype arrays are mapped per provider; Weatherbit uses sea-level pressure (`slp`); Open-Meteo/MET complete fields provide wind gust, cloud cover, dew point and apparent temperature.
- **Consensus:** deterministic majority ties; unknown conditions excluded when known conditions exist; missing optional fields are averaged only across providers that report them; daily forecasts align by explicit local calendar date (`LocalDate`) computed with IANA timezones rather than offset heuristics. Optional consensus fields include `wind_gust`, `cloud_cover`, `dew_point`, `pressure`, `uv_index` and `precip_prob` (omitted when unavailable).
- **Caching & cancellation:** fetches have a 6s budget; work is completed on a detached bounded context so a client disconnect cannot poison the cache with partial data; normalized SSE events are replayed on cache hits; zero-observation results are not cached and release their rate-limit slot.
- **LLM:** requests retry only on typed 429/5xx statuses, honor `Retry-After` up to a cap, send Gemini keys via the `x-goog-api-key` header, cap response size, and fall back to a deterministic summary if disabled or failing.

---

## Make Targets

| Target | Description |
|--------|-------------|
| `make dev` | Run with Air hot reload |
| `make run` | Build and run binary |
| `make build` | Compile `./cmd/api` to `tmp/weather-fusion` |
| `make test` | `go test -v -race -count=1 ./...` |
| `make test-cover` | Coverage profile + HTML report |
| `make lint` | Run golangci-lint |
| `make tidy` | `go mod tidy && go mod verify` |
| `make clean` | Remove build artifacts |
