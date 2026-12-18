'use client';

import { useEffect, useState } from 'react';

export type LocationSource = 'saved' | 'gps' | 'ip' | 'manual' | 'url';

export interface ResolvedLocation {
  city: string;
  // null for a manually-typed city — the backend resolves the name itself.
  lat: number | null;
  lon: number | null;
  source: LocationSource;
}

export interface LocationState {
  location: ResolvedLocation | null;
  loading: boolean;
  locating: boolean;
  error: string | null;
  // coords omitted (free-text submit) or given (autocomplete pick / URL).
  setManualLocation: (city: string, coords?: { lat: number; lon: number }) => void;
  // Explicit user action — never auto-prompts for GPS on page load.
  useMyLocation: () => void;
}

const STORAGE_KEY = 'weather-fusion:location';
const IP_LOOKUP_TIMEOUT_MS = 5000;

function isValidCoords(lat: unknown, lon: unknown): lat is number {
  return (
    typeof lat === 'number' &&
    typeof lon === 'number' &&
    Number.isFinite(lat) &&
    Number.isFinite(lon) &&
    lat >= -90 &&
    lat <= 90 &&
    lon >= -180 &&
    lon <= 180
  );
}

function normalizeLocation(raw: unknown, source: LocationSource): ResolvedLocation | null {
  if (!raw || typeof raw !== 'object') return null;
  const obj = raw as Record<string, unknown>;
  const city = typeof obj.city === 'string' ? obj.city.trim().slice(0, 100) : '';
  const hasCoords = isValidCoords(obj.lat, obj.lon);
  if (!city && !hasCoords) return null;
  return {
    city,
    lat: hasCoords ? (obj.lat as number) : null,
    lon: hasCoords ? (obj.lon as number) : null,
    source,
  };
}

function readSaved(): ResolvedLocation | null {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    return normalizeLocation(JSON.parse(raw), 'saved');
  } catch {
    return null;
  }
}

function save(loc: ResolvedLocation) {
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(loc));
  } catch {
    // private mode / quota exceeded — persistence is a nicety, not required
  }
}

function readURLParams(): ResolvedLocation | null {
  try {
    const params = new URLSearchParams(window.location.search);
    const city = (params.get('city') ?? '').trim().slice(0, 100);
    const latRaw = params.get('lat');
    const lonRaw = params.get('lon');
    if (latRaw != null && lonRaw != null && latRaw !== '' && lonRaw !== '') {
      const lat = Number(latRaw);
      const lon = Number(lonRaw);
      if (isValidCoords(lat, lon)) return { city, lat, lon, source: 'url' };
    }
    if (city) return { city, lat: null, lon: null, source: 'url' };
  } catch {
    // malformed URL — ignore
  }
  return null;
}

function writeURLParams(loc: ResolvedLocation) {
  try {
    const url = new URL(window.location.href);
    url.searchParams.delete('city');
    url.searchParams.delete('lat');
    url.searchParams.delete('lon');
    if (loc.lat != null && loc.lon != null) {
      url.searchParams.set('lat', loc.lat.toFixed(4));
      url.searchParams.set('lon', loc.lon.toFixed(4));
      if (loc.city) url.searchParams.set('city', loc.city);
    } else if (loc.city) {
      url.searchParams.set('city', loc.city);
    }
    window.history.replaceState(null, '', url.toString());
  } catch {
    // history unavailable — URL sync is best-effort
  }
}

// Single keyless provider — ipwho.is over ipapi.co: same nominal free-tier
// limit on paper, but ipapi.co actually hit real rate-limit errors repeatedly
// in practice while ipwho.is never failed once. A timeout still matters even
// with one provider — a hang (not just an error response) would otherwise
// block location resolution forever.
async function fetchIPLocation(): Promise<{ city: string; lat: number; lon: number }> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), IP_LOOKUP_TIMEOUT_MS);
  try {
    const res = await fetch('https://ipwho.is/', { signal: controller.signal });
    if (!res.ok) throw new Error(`ipwho.is: ${res.status}`);
    const data = (await res.json()) as Record<string, unknown>;
    if (!data.success || !isValidCoords(data.latitude, data.longitude)) {
      throw new Error('ipwho.is: no coordinates');
    }
    return {
      city: [data.city, data.region].filter(Boolean).join(', ') || (data.country as string) || '',
      lat: data.latitude as number,
      lon: data.longitude as number,
    };
  } finally {
    clearTimeout(timer);
  }
}

/**
 * Resolves the dashboard's default location:
 * URL params -> saved choice -> silent IP geolocation (city-level) -> manual
 * override. Browser GPS is only requested when the user explicitly clicks
 * "Use my location" (useMyLocation) to avoid an unprompted permission dialog.
 */
export function useLocation(): LocationState {
  // Starts identical on server and client (localStorage doesn't exist during
  // SSR) — reading saved/URL values happens inside the effect below.
  const [location, setLocation] = useState<ResolvedLocation | null>(null);
  const [loading, setLoading] = useState(true);
  const [locating, setLocating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (location) return;
    let cancelled = false;

    const resolveInitial = async () => {
      const fromURL = readURLParams();
      if (fromURL) {
        if (!cancelled) {
          setLocation(fromURL);
          setLoading(false);
        }
        return;
      }
      const saved = readSaved();
      if (saved) {
        if (!cancelled) {
          setLocation(saved);
          setLoading(false);
        }
        return;
      }
      try {
        const { city, lat, lon } = await fetchIPLocation();
        if (cancelled) return;
        const resolved: ResolvedLocation = { city, lat, lon, source: 'ip' };
        setLocation(resolved);
        save(resolved);
      } catch {
        if (!cancelled) setError('Could not determine your location automatically. Enter a city or use Locate me.');
      } finally {
        if (!cancelled) setLoading(false);
      }
    };

    void resolveInitial();
    return () => {
      cancelled = true;
    };
  }, [location]);

  const setManualLocation = (city: string, coords?: { lat: number; lon: number }) => {
    const resolved: ResolvedLocation = {
      city: city.trim().slice(0, 100),
      lat: coords?.lat ?? null,
      lon: coords?.lon ?? null,
      source: 'manual',
    };
    setLocation(resolved);
    save(resolved);
    writeURLParams(resolved);
    setError(null);
  };

  const useMyLocation = () => {
    if (typeof navigator === 'undefined' || !navigator.geolocation) {
      setError('Geolocation is not supported by this browser.');
      return;
    }
    setLocating(true);
    setError(null);
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const resolved: ResolvedLocation = {
          city: '',
          lat: pos.coords.latitude,
          lon: pos.coords.longitude,
          source: 'gps',
        };
        setLocation(resolved);
        save(resolved);
        setLocating(false);
      },
      () => {
        setLocating(false);
        setError('Location permission denied or unavailable.');
      },
      { timeout: 8000, maximumAge: 300_000 },
    );
  };

  return { location, loading, locating, error, setManualLocation, useMyLocation };
}
