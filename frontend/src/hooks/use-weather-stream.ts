'use client';

import type { ConsensusResult, ProviderEvent, SummaryEvent } from '@/lib/weather-types';
import { API_BASE_URL, buildStreamQuery } from '@/lib/sse';
import { useSSEStream, type BaseStreamState } from './use-sse-stream';

export interface WeatherStreamParams {
  city?: string;
  lat?: number;
  lon?: number;
  units?: 'metric' | 'imperial';
}

export interface WeatherStreamState extends BaseStreamState {
  providerEvents: ProviderEvent[];
  consensus: ConsensusResult | null;
  summary: string | null;
  summaryFallback: boolean;
  summaryError: string | null;
}

const IDLE_STATE: WeatherStreamState = {
  status: 'idle',
  error: null,
  rateLimited: false,
  retryAfterSeconds: null,
  providerEvents: [],
  consensus: null,
  summary: null,
  summaryFallback: false,
  summaryError: null,
};

/**
 * Consumes GET /api/v1/weather/current via SSE: a "provider" event per source
 * as it resolves, a "consensus" event with the merged numeric result, a
 * "summary" event (LLM interpretation or deterministic fallback), and a
 * terminal "done" event.
 *
 * Pass null (or pass refreshKey to retry) to control the connection.
 */
export function useWeatherStream(params: WeatherStreamParams | null, refreshKey = 0): WeatherStreamState {
  const hasTarget = !!params && (!!params.city || (params.lat != null && params.lon != null));
  const query = hasTarget && params ? buildStreamQuery(params) : '';
  const url = hasTarget ? `${API_BASE_URL}/api/v1/weather/current?${query}${refreshKey ? `&_r=${refreshKey}` : ''}` : null;

  return useSSEStream<WeatherStreamState>(url, IDLE_STATE, (state, event, parsed) => {
    switch (event) {
      case 'provider':
        return {
          ...state,
          status: 'streaming',
          providerEvents: [...state.providerEvents, parsed as ProviderEvent],
        };
      case 'consensus':
        return { ...state, consensus: parsed as ConsensusResult };
      case 'summary': {
        const payload = parsed as SummaryEvent;
        return {
          ...state,
          status: payload.error && !payload.summary ? 'error' : 'done',
          summary: payload.summary ?? null,
          summaryFallback: payload.fallback ?? false,
          summaryError: payload.error ?? null,
        };
      }
      case 'error': {
        const payload = parsed as { message?: string };
        return {
          ...state,
          status: 'error',
          error: payload.message ?? 'Weather service error',
        };
      }
      case 'done':
        return { ...state, status: state.status === 'error' ? 'error' : 'done' };
      default:
        return state;
    }
  });
}
