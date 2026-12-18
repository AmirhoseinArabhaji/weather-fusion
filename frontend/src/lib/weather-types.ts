// Mirrors backend/internal/models/weather.go and the SSE payloads built in
// backend/internal/handlers/weather.go. Keep field names/casing in sync with the Go JSON tags.

export type WeatherCondition = 'clear' | 'cloudy' | 'rain' | 'snow' | 'sleet' | 'thunder' | 'fog' | 'unknown';

export interface Location {
  city: string;
  country: string;
  latitude: number;
  longitude: number;
  timezone: string;
}

export interface WeatherObservation {
  location: Location;
  provider: string;
  temperature: number; // °C (canonical API units)
  feels_like: number; // °C
  humidity: number;
  pressure: number;
  wind_speed: number; // m/s
  wind_dir: number;
  visibility: number; // km
  wind_gust?: number; // m/s
  cloud_cover?: number; // percent
  dew_point?: number; // °C
  uv_index?: number | null;
  // null when the provider/endpoint does not expose a real probability.
  precip_prob: number | null;
  precip_prob_is_binary?: boolean;
  condition: WeatherCondition;
  // Not every provider reports a day/night signal.
  is_day?: boolean;
  description: string;
  observed_at: string;
  fetched_at: string;
}

export interface ConsensusResult {
  location: Location;
  temperature: number;
  feels_like: number;
  temp_std_dev: number;
  humidity: number;
  wind_speed: number;
  wind_gust?: number;
  cloud_cover?: number;
  dew_point?: number;
  pressure?: number;
  uv_index?: number;
  precip_prob?: number; // omitted when no provider reports a real value
  condition: WeatherCondition;
  is_day: boolean; // majority vote, defaults true when no provider reports one
  confidence: number;
  generated_at: string;
}

export interface ProviderEvent {
  provider: string;
  status: 'ok' | 'error';
  data?: WeatherObservation;
  error?: string;
}

// Sent separately from "consensus" — carries either the LLM interpretation
// or the deterministic fallback summary when the LLM is unavailable.
export interface SummaryEvent {
  summary?: string;
  error?: string;
  fallback?: boolean;
}

export interface DailyForecast {
  date: string;
  temp_min: number;
  temp_max: number;
  // Only set by the merged consensus.MergeDaily result (0 on a single
  // provider's raw entry) — cross-provider disagreement on this day, not
  // the day's own temperature range (that's temp_min/temp_max above).
  temp_spread: number;
  humidity: number;
  wind_speed: number;
  precip_prob: number;
  condition: WeatherCondition;
  description: string;
}

export interface ProviderForecast {
  location: Location;
  provider: string;
  days: DailyForecast[];
  fetched_at: string;
  utc_offset_seconds?: number;
  precip_prob_is_binary?: boolean;
}

export interface HourlyForecast {
  time: string;
  temperature: number;
  precip_prob: number;
  condition: WeatherCondition;
  description: string;
}

export interface ProviderHourlyForecast {
  location: Location;
  provider: string;
  hours: HourlyForecast[];
  fetched_at: string;
  utc_offset_seconds?: number;
  precip_prob_is_binary?: boolean;
}

// Merged hourly consensus — temp_min/temp_max are the spread across
// providers for that hour (each provider gives one value, not a range),
// playing the same role ConsensusResult.temp_std_dev plays for current weather.
export interface ConsensusHourly {
  time: string;
  temperature: number;
  temp_min: number;
  temp_max: number;
  precip_prob: number;
  condition: WeatherCondition;
}

// Mirrors backend/internal/geocoding.LocationMatch (GET /api/v1/locations/search).
export interface LocationMatch {
  name: string;
  admin1: string;
  country: string;
  lat: number;
  lon: number;
}

export interface DailyProviderEvent {
  provider: string;
  status: 'ok' | 'error';
  data?: ProviderForecast;
  error?: string;
}

export interface HourlyProviderEvent {
  provider: string;
  status: 'ok' | 'error';
  data?: ProviderHourlyForecast;
  error?: string;
}
