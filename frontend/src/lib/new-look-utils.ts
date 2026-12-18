// Pure helpers for the /new-look preview design.

import type { WeatherCondition } from './weather-types';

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
  const text = description.trim() || condition;
  return text.length > 0 ? text.charAt(0).toUpperCase() + text.slice(1) : text;
}
