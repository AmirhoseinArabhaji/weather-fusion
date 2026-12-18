// Pure formatting/derivation helpers shared by the dashboard components.
// Kept free of React/icon imports so they can be unit-tested directly.

import type { WeatherCondition } from './weather-types';

export type TemperatureUnit = 'C' | 'F';

export function toTempValue(celsius: number, units: TemperatureUnit): number {
  return units === 'F' ? Math.round((celsius * 9) / 5 + 32) : Math.round(celsius);
}

// A spread/range is a temperature difference and must scale without +32.
export function toTempDelta(celsius: number, units: TemperatureUnit): number {
  return units === 'F' ? (celsius * 9) / 5 : celsius;
}

export function formatTemp(celsius: number, units: TemperatureUnit): string {
  return `${toTempValue(celsius, units)}°${units}`;
}

export function formatTempDeg(celsius: number, units: TemperatureUnit): string {
  return `${toTempValue(celsius, units)}°`;
}

export function formatSpread(celsius: number, units: TemperatureUnit, decimals = 1): string {
  const value = toTempDelta(celsius, units);
  return decimals <= 0 ? `${Math.round(value)}°` : `${value.toFixed(decimals)}°`;
}

export function formatWind(metersPerSecond: number, units: TemperatureUnit): string {
  return units === 'F' ? `${Math.round(metersPerSecond * 2.236936)} mph` : `${metersPerSecond.toFixed(1)} m/s`;
}

export function formatPressure(hPa: number, units: TemperatureUnit): string {
  return units === 'F' ? `${(hPa * 0.0295299830714).toFixed(2)} inHg` : `${Math.round(hPa)} hPa`;
}

export function capitalize(value: string): string {
  return value.length > 0 ? value.charAt(0).toUpperCase() + value.slice(1) : value;
}

export function mean(values: number[]): number {
  return values.length === 0 ? 0 : values.reduce((a, b) => a + b, 0) / values.length;
}

export function stddev(values: number[]): number {
  if (values.length === 0) return 0;
  const avg = mean(values);
  return Math.sqrt(mean(values.map((v) => (v - avg) ** 2)));
}

function withTimeZone(options: Intl.DateTimeFormatOptions, timeZone?: string): Intl.DateTimeFormatOptions {
  return timeZone ? { ...options, timeZone } : options;
}

export function formatHourLabel(iso: string, timeZone?: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  const options: Intl.DateTimeFormatOptions = { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' };
  try {
    return new Intl.DateTimeFormat([], withTimeZone(options, timeZone)).format(date);
  } catch {
    return new Intl.DateTimeFormat([], options).format(date);
  }
}

export function formatLocalTime(date: Date, timeZone?: string): string | null {
  if (!timeZone) return null;
  try {
    return new Intl.DateTimeFormat([], {
      timeZone,
      hour: '2-digit',
      minute: '2-digit',
      hourCycle: 'h23',
    }).format(date);
  } catch {
    return null;
  }
}

export function dateKeyInTimeZone(date: Date, timeZone?: string): string {
  const options: Intl.DateTimeFormatOptions = { year: 'numeric', month: '2-digit', day: '2-digit' };
  try {
    return new Intl.DateTimeFormat('en-CA', withTimeZone(options, timeZone)).format(date);
  } catch {
    return new Intl.DateTimeFormat('en-CA', options).format(date);
  }
}

export function formatDayLabel(iso: string, timeZone?: string, now: Date = new Date()): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  const key = dateKeyInTimeZone(date, timeZone);
  if (key === dateKeyInTimeZone(now, timeZone)) return 'Today';
  const tomorrow = new Date(now.getTime() + 24 * 60 * 60 * 1000);
  if (key === dateKeyInTimeZone(tomorrow, timeZone)) return 'Tomorrow';
  try {
    return new Intl.DateTimeFormat([], withTimeZone({ weekday: 'short' }, timeZone)).format(date);
  } catch {
    return new Intl.DateTimeFormat([], { weekday: 'short' }).format(date);
  }
}

// Provider identity, ordering and colors are deterministic by provider name —
// never by SSE arrival order.
export const PROVIDER_ORDER = [
  'openweather',
  'weatherapi',
  'open-meteo',
  'visualcrossing',
  'tomorrow.io',
  'weatherbit',
  'met.no',
] as const;

export const PROVIDER_PALETTE = [
  'oklch(0.68 0.16 235)', // blue
  'oklch(0.72 0.15 150)', // green
  'oklch(0.76 0.14 75)', // amber
  'oklch(0.68 0.15 300)', // violet
  'oklch(0.68 0.16 25)', // coral
  'oklch(0.7 0.13 195)', // cyan/teal
  'oklch(0.7 0.15 340)', // pink
  'oklch(0.72 0.14 120)', // lime
];

const PROVIDER_LABELS: Record<string, string> = {
  openweather: 'OpenWeather',
  weatherapi: 'WeatherAPI',
  'open-meteo': 'Open-Meteo',
  visualcrossing: 'Visual Crossing',
  'tomorrow.io': 'Tomorrow.io',
  weatherbit: 'Weatherbit',
  'met.no': 'MET Norway',
};

export function providerLabel(name: string): string {
  return PROVIDER_LABELS[name] ?? name;
}

export function providerSortIndex(name: string): number {
  const idx = (PROVIDER_ORDER as readonly string[]).indexOf(name);
  return idx >= 0 ? idx : PROVIDER_ORDER.length;
}

export function sortProviderNames(names: string[]): string[] {
  return [...names].sort((a, b) => {
    const diff = providerSortIndex(a) - providerSortIndex(b);
    return diff !== 0 ? diff : a.localeCompare(b);
  });
}

export function providerColor(name: string): string {
  const idx = (PROVIDER_ORDER as readonly string[]).indexOf(name);
  if (idx >= 0) return PROVIDER_PALETTE[idx % PROVIDER_PALETTE.length];
  let hash = 0;
  for (let i = 0; i < name.length; i++) hash = (hash * 31 + name.charCodeAt(i)) >>> 0;
  return PROVIDER_PALETTE[hash % PROVIDER_PALETTE.length];
}

export type ConfidenceLabel = 'Pending' | 'Single source' | 'High' | 'Medium' | 'Low';

export interface ConfidenceResult {
  label: ConfidenceLabel;
  soft: string;
  ring: string;
  strong: string;
  pips: { color: string }[];
}

function pips(filled: number, color: string, dim: string): { color: string }[] {
  return Array.from({ length: 5 }, (_, i) => ({ color: i < filled ? color : dim }));
}

/**
 * Confidence/agreement card styling. Prevents misleading "High" labels when
 * no data is loaded or only one provider responded.
 */
export function confidenceFor(
  std: number,
  lowThresh: number,
  highThresh: number,
  dark: boolean,
  providerCount: number,
): ConfidenceResult {
  const dimPip = dark ? 'oklch(0.4 0.02 265)' : 'oklch(0.88 0.015 265)';

  if (providerCount <= 0) {
    const strong = dark ? 'oklch(0.7 0.02 265)' : 'oklch(0.48 0.02 265)';
    return {
      label: 'Pending',
      soft: dark ? 'oklch(0.28 0.02 265)' : 'oklch(0.97 0.01 260)',
      ring: dark ? 'oklch(0.36 0.02 265)' : 'oklch(0.9 0.01 260)',
      strong,
      pips: pips(0, strong, dimPip),
    };
  }
  if (providerCount === 1) {
    const strong = dark ? 'oklch(0.82 0.02 265)' : 'oklch(0.42 0.02 265)';
    const pip = dark ? 'oklch(0.65 0.04 260)' : 'oklch(0.55 0.04 260)';
    return {
      label: 'Single source',
      soft: dark ? 'oklch(0.29 0.025 265)' : 'oklch(0.97 0.012 260)',
      ring: dark ? 'oklch(0.38 0.025 265)' : 'oklch(0.9 0.014 260)',
      strong,
      pips: pips(1, pip, dimPip),
    };
  }
  if (std < lowThresh) {
    return {
      label: 'High',
      soft: dark ? 'oklch(0.32 0.07 155 / 0.5)' : 'oklch(0.96 0.035 155)',
      ring: dark ? 'oklch(0.5 0.1 155 / 0.5)' : 'oklch(0.88 0.06 155)',
      strong: dark ? 'oklch(0.82 0.14 155)' : 'oklch(0.45 0.12 155)',
      pips: pips(5, dark ? 'oklch(0.78 0.15 150)' : 'oklch(0.55 0.13 150)', dimPip),
    };
  }
  if (std < highThresh) {
    return {
      label: 'Medium',
      soft: dark ? 'oklch(0.34 0.07 75 / 0.5)' : 'oklch(0.97 0.04 85)',
      ring: dark ? 'oklch(0.52 0.1 75 / 0.5)' : 'oklch(0.9 0.06 85)',
      strong: dark ? 'oklch(0.84 0.14 80)' : 'oklch(0.5 0.13 70)',
      pips: pips(3, dark ? 'oklch(0.8 0.15 80)' : 'oklch(0.62 0.14 70)', dimPip),
    };
  }
  return {
    label: 'Low',
    soft: dark ? 'oklch(0.34 0.08 25 / 0.5)' : 'oklch(0.97 0.035 30)',
    ring: dark ? 'oklch(0.52 0.11 25 / 0.5)' : 'oklch(0.91 0.05 30)',
    strong: dark ? 'oklch(0.8 0.15 28)' : 'oklch(0.54 0.16 28)',
    pips: pips(1, dark ? 'oklch(0.76 0.17 28)' : 'oklch(0.6 0.17 28)', dimPip),
  };
}

/** Accent colour used for the hero's weather-aware glow. */
export function heroAccentFor(condition: WeatherCondition, isDay: boolean): string {
  switch (condition) {
    case 'clear':
      return isDay ? 'oklch(0.82 0.15 85)' : 'oklch(0.66 0.15 265)';
    case 'rain':
      return 'oklch(0.68 0.15 240)';
    case 'snow':
      return 'oklch(0.8 0.1 220)';
    case 'sleet':
      return 'oklch(0.74 0.11 215)';
    case 'thunder':
      return 'oklch(0.68 0.17 295)';
    case 'fog':
      return 'oklch(0.68 0.04 250)';
    case 'cloudy':
      return 'oklch(0.66 0.09 250)';
    default:
      return 'oklch(0.68 0.13 250)';
  }
}

/** Position (0–100) of value within [min, max], clamped for safe CSS widths. */
export function positionPercent(value: number, min: number, max: number): number {
  if (!Number.isFinite(value) || !Number.isFinite(min) || !Number.isFinite(max)) return 50;
  if (max <= min) return 50;
  return Math.min(100, Math.max(0, ((value - min) / (max - min)) * 100));
}

/** Clamp a requested hour window to 12 or 24. */
export function normalizeHourWindow(hours: number): 12 | 24 {
  return hours >= 24 ? 24 : 12;
}

export function conditionLabel(description: string, condition: WeatherCondition): string {
  return capitalize(description.trim() || condition);
}
