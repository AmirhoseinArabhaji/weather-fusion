import { describe, expect, it } from 'vitest';
import {
  PROVIDER_PALETTE,
  capitalize,
  conditionLabel,
  confidenceFor,
  dateKeyInTimeZone,
  formatDayLabel,
  formatHourLabel,
  formatLocalTime,
  formatPressure,
  formatSpread,
  formatTemp,
  formatTempDeg,
  formatWind,
  heroAccentFor,
  mean,
  normalizeHourWindow,
  positionPercent,
  providerColor,
  providerLabel,
  sortProviderNames,
  stddev,
  toTempDelta,
  toTempValue,
} from './dashboard-utils';

describe('temperature and wind conversion', () => {
  it('converts absolute temperatures and scales deltas without +32', () => {
    expect(toTempValue(20, 'C')).toBe(20);
    expect(toTempValue(20, 'F')).toBe(68);
    expect(formatTemp(20, 'C')).toBe('20°C');
    expect(formatTempDeg(20, 'F')).toBe('68°');
    expect(toTempDelta(10, 'F')).toBe(18);
    expect(toTempDelta(10, 'C')).toBe(10);
    expect(formatSpread(2, 'F', 1)).toBe('3.6°');
    expect(formatSpread(2.4, 'C', 1)).toBe('2.4°');
    expect(formatSpread(2, 'C', 0)).toBe('2°');
  });

  it('formats wind in m/s or mph', () => {
    expect(formatWind(5, 'C')).toBe('5.0 m/s');
    expect(formatWind(5, 'F')).toBe('11 mph');
  });

  it('formats pressure in hPa or inHg', () => {
    expect(formatPressure(1015.2, 'C')).toBe('1015 hPa');
    expect(formatPressure(1013.25, 'F')).toBe('29.92 inHg');
  });
});

describe('timezone-aware formatting', () => {
  it('formats hours in the target location timezone, not browser timezone', () => {
    expect(formatHourLabel('2026-09-07T12:00:00Z', 'Asia/Tehran')).toBe('15:30');
    expect(formatHourLabel('2026-09-07T12:00:00Z', 'UTC')).toBe('12:00');
    expect(formatHourLabel('2026-09-07T12:00:00Z', 'Invalid/Zone')).toBeTruthy();
    expect(formatHourLabel('not-a-date', 'UTC')).toBe('');
  });

  it('formats local clock times', () => {
    const date = new Date('2026-09-07T12:00:00Z');
    expect(formatLocalTime(date, 'Asia/Tehran')).toBe('15:30');
    expect(formatLocalTime(date, undefined)).toBeNull();
    expect(formatLocalTime(date, 'Invalid/Zone')).toBeNull();
  });

  it('labels Today/Tomorrow using the location calendar date', () => {
    // 2026-09-06T20:30Z is local midnight 2026-09-07 in Tehran (+03:30).
    const localMidnightTehran = '2026-09-06T20:30:00Z';
    expect(dateKeyInTimeZone(new Date(localMidnightTehran), 'Asia/Tehran')).toBe('2026-09-07');
    expect(formatDayLabel(localMidnightTehran, 'Asia/Tehran', new Date('2026-09-07T12:00:00Z'))).toBe('Today');
    expect(formatDayLabel(localMidnightTehran, 'Asia/Tehran', new Date('2026-09-06T12:00:00Z'))).toBe('Tomorrow');
    const weekday = formatDayLabel('2026-09-10T12:00:00Z', 'UTC', new Date('2026-09-07T12:00:00Z'));
    expect(weekday).not.toMatch(/Today|Tomorrow/);
    expect(weekday.length).toBe(3);
  });
});

describe('providers', () => {
  it('maps stable labels, order and deterministic colors', () => {
    expect(providerLabel('met.no')).toBe('MET Norway');
    expect(providerLabel('custom')).toBe('custom');
    expect(providerColor('openweather')).toBe(PROVIDER_PALETTE[0]);
    expect(providerColor('openweather')).toBe(providerColor('openweather'));
    expect(providerColor('custom-x')).toBe(providerColor('custom-x'));
    expect(PROVIDER_PALETTE.length).toBeGreaterThanOrEqual(7);
    expect(sortProviderNames(['met.no', 'openweather', 'custom', 'weatherapi'])).toEqual([
      'openweather',
      'weatherapi',
      'met.no',
      'custom',
    ]);
  });
});

describe('confidence guards', () => {
  it('never reports High without data or with a single provider', () => {
    const pending = confidenceFor(0, 0.8, 1.5, false, 0);
    expect(pending.label).toBe('Pending');
    expect(pending.pips).toHaveLength(5);
    expect(new Set(pending.pips.map((p) => p.color)).size).toBe(1);

    const single = confidenceFor(0, 0.8, 1.5, true, 1);
    expect(single.label).toBe('Single source');

    expect(confidenceFor(0.2, 0.8, 1.5, false, 3).label).toBe('High');
    expect(confidenceFor(1.0, 0.8, 1.5, false, 3).label).toBe('Medium');
    expect(confidenceFor(2.0, 0.8, 1.5, false, 3).label).toBe('Low');
  });
});

describe('stats helpers', () => {
  it('computes mean, stddev, capitalize', () => {
    expect(mean([1, 2, 3])).toBe(2);
    expect(mean([])).toBe(0);
    expect(stddev([])).toBe(0);
    expect(stddev([2, 4])).toBe(1);
    expect(capitalize('clear')).toBe('Clear');
    expect(capitalize('')).toBe('');
  });
});

describe('presentation helpers', () => {
  it('clamps relative positions into 0..100 and centers flat ranges', () => {
    expect(positionPercent(5, 0, 10)).toBe(50);
    expect(positionPercent(0, 0, 10)).toBe(0);
    expect(positionPercent(10, 0, 10)).toBe(100);
    expect(positionPercent(20, 0, 10)).toBe(100);
    expect(positionPercent(-5, 0, 10)).toBe(0);
    expect(positionPercent(5, 5, 5)).toBe(50);
  });

  it('normalizes hourly windows to 12 or 24', () => {
    expect(normalizeHourWindow(1)).toBe(12);
    expect(normalizeHourWindow(12)).toBe(12);
    expect(normalizeHourWindow(18)).toBe(12);
    expect(normalizeHourWindow(24)).toBe(24);
    expect(normalizeHourWindow(48)).toBe(24);
  });

  it('picks distinct weather accents and capitalizes descriptions', () => {
    expect(heroAccentFor('rain', true)).not.toBe(heroAccentFor('clear', true));
    expect(heroAccentFor('clear', true)).not.toBe(heroAccentFor('clear', false));
    expect(conditionLabel('light rain showers', 'rain')).toBe('Light rain showers');
    expect(conditionLabel('', 'cloudy')).toBe('Cloudy');
  });
});
