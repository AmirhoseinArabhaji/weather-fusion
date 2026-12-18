# Frontend — Weather Fusion

Next.js (App Router) frontend for Weather Fusion. Streams provider results, consensus metrics, hourly/daily forecasts and the AI interpretation from the Go backend over SSE.

---

## Stack

- **Next.js 16** · **React 19** · **TypeScript**
- **Vitest** — unit tests
- Custom responsive CSS (no Tailwind/PostCSS)
- `weather-icons-react` for condition icons
- Self-hosted Space Grotesk / JetBrains Mono variable fonts (OFL licences in `public/fonts/`)

---

## Project Structure

```
frontend/
├── src/
│   ├── app/                  App Router pages, layout, global CSS
│   ├── components/
│   │   ├── dashboard/        Header, hero, AI panel, hourly/daily, provider rail/signals, notices
│   │   ├── new-look/         /new-look preview presentation + scoped stylesheet
│   │   ├── dashboard-theme.ts
│   │   ├── design-switch-link.tsx
│   │   ├── location-autocomplete.tsx
│   │   ├── toast.tsx
│   │   └── weather-dashboard.tsx
│   ├── hooks/                SSE streams, location resolution, location search
│   └── lib/                  SSE parser, API types, pure formatting helpers + tests
├── next.config.ts            Security headers, standalone output
└── Dockerfile
```

---

## Getting Started

```bash
cp .env.local.example .env.local
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). The backend must be running (default `http://localhost:8080`).

The redesigned preview is available at [http://localhost:3000/new-look](http://localhost:3000/new-look) (marked `noindex`); both pages link to each other and keep the current `?lat=&lon=&city=` query params when switching.

---

## Environment Variables

| Variable | Description |
|----------|-------------|
| `NEXT_PUBLIC_API_URL` | Backend API base URL (default `http://localhost:8080`; baked at build time in Docker) |
| `NEXT_PUBLIC_GA_ID` | Optional Google Analytics measurement ID |

---

## Features

- Shared SSE hook (`useSSEStream`) handling `done`, EOF, malformed events, aborts, HTTP/validation errors and `Retry-After`.
- Timezone-aware hourly/daily labels using the forecast location's timezone, with Today/Tomorrow labels.
- °C/°F toggle and persisted theme/units; `prefers-color-scheme` and `prefers-reduced-motion` respected.
- URL-shareable manual locations (`?city=` or `?lat=&lon=&city=`); explicit "Locate me" GPS button (no unprompted permission dialog).
- Accessible combobox autocomplete, ARIA toggle groups, live regions, loading skeletons, retry/refresh, attribution footer.
- Deterministic provider colors/labels/ordering and agreement stats that never claim "High" confidence with no/single-provider data.
- Expanded consensus metric tiles (humidity, wind + gusts, precipitation chance, cloud cover, pressure, dew point, UV when reported) and per-provider cloud cover.
- Deterministic fallback summaries are labelled "Rule-based summary" when the backend LLM is unavailable.
- `/new-look` redesign preview (same data hooks/API, separate presentation under `components/new-look/`): compact one-row header, copy-link action, provider status strip with expandable chips, weather-aware hero tint, 8 metric tiles including Feels like, clearer agreement cards, denser AI panel, 12h/24h hourly chart with selectable-hour detail, 5-day cards with range bars/spread, and horizontally scrollable provider table.

---

## Scripts / Make Targets

| Command | Description |
|---------|-------------|
| `npm run dev` | Start dev server |
| `npm run build` | Production build |
| `npm run start` | Start production server |
| `npm run lint` | ESLint |
| `npm run typecheck` | TypeScript check |
| `npm test` | Vitest unit tests |
| `npm run format` | Prettier |
| `make test` / `make type-check` / `make lint` / `make build` | Make wrappers |
