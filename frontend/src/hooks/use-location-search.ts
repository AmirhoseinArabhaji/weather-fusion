'use client';

import { useEffect, useState } from 'react';
import type { LocationMatch } from '@/lib/weather-types';
import { API_BASE_URL } from '@/lib/sse';

const DEBOUNCE_MS = 300;
const MIN_QUERY_LENGTH = 2;

export interface LocationSearchState {
  results: LocationMatch[];
  loading: boolean;
  error: string | null;
}

interface SearchEnvelope {
  data?: LocationMatch[];
  error?: { message?: string };
}

/**
 * Debounced place-name search backed by GET /api/v1/locations/search
 * (backend-proxied cached Photon geocoding — see backend/internal/geocoding).
 * Aborts stale requests and surfaces loading/error state.
 */
export function useLocationSearch(query: string): LocationSearchState {
  const [results, setResults] = useState<LocationMatch[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const trimmed = query.trim();
    const controller = new AbortController();

    if (trimmed.length < MIN_QUERY_LENGTH) {
      queueMicrotask(() => {
        if (controller.signal.aborted) return;
        setResults([]);
        setLoading(false);
        setError(null);
      });
      return () => controller.abort();
    }

    queueMicrotask(() => {
      if (controller.signal.aborted) return;
      setLoading(true);
      setError(null);
    });

    const run = async () => {
      try {
        const res = await fetch(
          `${API_BASE_URL}/api/v1/locations/search?q=${encodeURIComponent(trimmed)}`,
          { signal: controller.signal },
        );
        const body = (await res.json().catch(() => null)) as SearchEnvelope | null;
        if (!res.ok) {
          throw new Error(body?.error?.message ?? `Search failed (${res.status})`);
        }
        if (!controller.signal.aborted) setResults(body?.data ?? []);
      } catch (err) {
        if (controller.signal.aborted) return;
        setResults([]);
        setError(err instanceof Error && err.message ? err.message : 'Could not load place suggestions.');
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    };

    const timer = setTimeout(() => void run(), DEBOUNCE_MS);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [query]);

  return { results, loading, error };
}
