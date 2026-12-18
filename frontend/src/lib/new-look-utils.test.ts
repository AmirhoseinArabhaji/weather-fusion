import { describe, expect, it } from 'vitest';
import { conditionLabel, heroAccentFor, normalizeHourWindow, positionPercent } from './new-look-utils';

describe('new-look helpers', () => {
  it('clamps relative positions into 0..100 and centers flat ranges', () => {
    expect(positionPercent(5, 0, 10)).toBe(50);
    expect(positionPercent(0, 0, 10)).toBe(0);
    expect(positionPercent(10, 0, 10)).toBe(100);
    expect(positionPercent(20, 0, 10)).toBe(100);
    expect(positionPercent(-5, 0, 10)).toBe(0);
    expect(positionPercent(5, 5, 5)).toBe(50);
  });

  it('normalizes hourly preview windows to 12 or 24', () => {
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
