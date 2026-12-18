'use client';

import type { ConsensusHourly, DailyForecast, DailyProviderEvent } from '@/lib/weather-types';
import { API_BASE_URL, buildStreamQuery } from '@/lib/sse';
import { useSSEStream, type BaseStreamState } from './use-sse-stream';

export interface ForecastStreamParams {
  city?: string;
  lat?: number;
  lon?: number;
  units?: 'metric' | 'imperial';
  days?: number;
}

export interface ForecastStreamState extends BaseStreamState {
  dailyEvents: DailyProviderEvent[];
  daily: DailyForecast[] | null;
  dailyError: string | null;
  hourly: ConsensusHourly[] | null;
  hourlyError: string | null;
}

const IDLE_STATE: ForecastStreamState = {
  status: 'idle',
  error: null,
  rateLimited: false,
  retryAfterSeconds: null,
  dailyEvents: [],
  daily: null,
  dailyError: null,
  hourly: null,
  hourlyError: null,
};

/**
 * Consumes GET /api/v1/weather/forecast via SSE: "provider_daily" /
 * "provider_hourly" events, merged "daily" and "hourly" consensus events, and
 * a terminal "done" event.
 */
export function useForecastStream(params: ForecastStreamParams | null, refreshKey = 0): ForecastStreamState {
  const hasTarget = !!params && (!!params.city || (params.lat != null && params.lon != null));
  const query = hasTarget && params ? buildStreamQuery(params) : '';
  const url = hasTarget ? `${API_BASE_URL}/api/v1/weather/forecast?${query}${refreshKey ? `&_r=${refreshKey}` : ''}` : null;

  return useSSEStream<ForecastStreamState>(url, IDLE_STATE, (state, event, parsed) => {
    switch (event) {
      case 'provider_daily':
        return {
          ...state,
          status: 'streaming',
          dailyEvents: [...state.dailyEvents, parsed as DailyProviderEvent],
        };
      case 'daily': {
        if (Array.isArray(parsed)) return { ...state, daily: parsed as DailyForecast[] };
        const payload = parsed as { error?: string };
        return { ...state, dailyError: payload.error ?? 'Daily forecast unavailable' };
      }
      case 'hourly': {
        if (Array.isArray(parsed)) return { ...state, hourly: parsed as ConsensusHourly[] };
        const payload = parsed as { error?: string };
        return { ...state, hourlyError: payload.error ?? 'Hourly forecast unavailable' };
      }
      case 'error': {
        const payload = parsed as { message?: string };
        return { ...state, status: 'error', error: payload.message ?? 'Weather service error' };
      }
      case 'done':
        return { ...state, status: state.status === 'error' ? 'error' : 'done' };
      default:
        return state;
    }
  });
}
