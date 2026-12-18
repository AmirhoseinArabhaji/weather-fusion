'use client';

import { createElement, useState } from 'react';
import type { ThemeTokens } from '../dashboard-theme';
import { weatherIconFor, rainColorFor, gradFor, glowFor } from '../dashboard-theme';
import { formatHourLabel, formatSpread, formatTempDeg, type TemperatureUnit } from '@/lib/dashboard-utils';
import { conditionLabel, normalizeHourWindow } from '@/lib/new-look-utils';
import type { NlHourlyItem } from './types';

export interface NewLookHourlyProps {
  t: ThemeTokens;
  dark: boolean;
  timezone?: string;
  units: TemperatureUnit;
  items: NlHourlyItem[];
  loading: boolean;
  error: string | null;
}

export default function NewLookHourly({ t, dark, timezone, units, items, loading, error }: NewLookHourlyProps) {
  const [windowHours, setWindowHours] = useState<12 | 24>(12);
  const [selectedIndex, setSelectedIndex] = useState(0);

  const visible = items.slice(0, normalizeHourWindow(windowHours));
  const safeIndex = visible.length > 0 ? Math.min(selectedIndex, visible.length - 1) : 0;
  const selected = visible[safeIndex];

  const temps = visible.map((h) => h.tempC);
  const high = temps.length > 0 ? Math.max(...temps) : 0;
  const low = temps.length > 0 ? Math.min(...temps) : 0;
  const range = high - low || 1;

  const selectedColor = selected ? rainColorFor(selected.rain, dark) : t.text2;

  return (
    <section
      aria-label="Hourly outlook"
      className="nl-card nl-hourly"
      style={{ background: t.glass, borderColor: t.border }}
    >
      <div className="nl-card-head">
        <div className="nl-card-title-wrap">
          <h2 className="nl-card-title">Hourly outlook</h2>
          <span className="nl-card-sub" style={{ color: t.text3 }}>
            Hover or tap an hour for details
          </span>
        </div>
        <div className="nl-hourly-controls">
          <div className="nl-legend" style={{ color: t.text3 }}>
            <span>
              <i style={{ background: dark ? 'oklch(0.62 0.04 250)' : 'oklch(0.72 0.05 240)' }} /> Dry
            </span>
            <span>
              <i style={{ background: 'oklch(0.74 0.14 75)' }} /> Possible
            </span>
            <span>
              <i style={{ background: 'oklch(0.62 0.16 245)' }} /> Likely
            </span>
          </div>
          <div className="nl-segmented nl-segmented-sm" role="group" aria-label="Hourly range" style={{ background: t.bg, borderColor: t.border }}>
            {([12, 24] as const).map((h) => (
              <button
                key={h}
                type="button"
                aria-pressed={windowHours === h}
                onClick={() => {
                  setWindowHours(h);
                  setSelectedIndex(0);
                }}
                style={
                  windowHours === h
                    ? { background: dark ? 'oklch(0.45 0.14 258)' : 'oklch(0.28 0.06 265)', color: '#fff' }
                    : { color: t.text3 }
                }
              >
                {h}h
              </button>
            ))}
          </div>
        </div>
      </div>

      {loading && items.length === 0 ? (
        <div className="nl-hourly-track" aria-hidden="true">
          {Array.from({ length: 12 }, (_, i) => (
            <div key={i} className="nl-hour">
              <div className="nl-skeleton nl-skel-line" style={{ width: 22 }} />
              <div className="nl-skeleton nl-skel-bar" style={{ height: `${42 + ((i * 29) % 44)}%` }} />
              <div className="nl-skeleton nl-skel-line" style={{ width: 20 }} />
            </div>
          ))}
        </div>
      ) : items.length === 0 ? (
        <div role="status" className="nl-empty" style={{ color: t.text3 }}>
          {error ?? 'No hourly data returned for this location.'}
        </div>
      ) : (
        <>
          {selected && (
            <div className="nl-hour-detail" aria-live="polite" style={{ background: t.bg, borderColor: t.borderSoft }}>
              <span className="nl-hour-detail-time" style={{ color: t.text }}>
                {safeIndex === 0 ? 'Now' : formatHourLabel(selected.timeIso, timezone)}
              </span>
              {createElement(weatherIconFor(selected.condition, true), { size: 17, color: t.text2 })}
              <span style={{ color: t.text2 }}>{conditionLabel(selected.description, selected.condition)}</span>
              <span className="nl-dot-sep" aria-hidden="true" />
              <span style={{ color: t.text }}>{formatTempDeg(selected.tempC, units)}</span>
              <span className="nl-dot-sep" aria-hidden="true" />
              <span style={{ color: selectedColor }}>{selected.rain}% rain</span>
              <span className="nl-dot-sep" aria-hidden="true" />
              <span style={{ color: t.text3 }}>spread {formatSpread(selected.spreadC, units, 0)}</span>
            </div>
          )}

          <div className="nl-hourly-track" role="group" aria-label="Hourly consensus forecast">
            {visible.map((h, i) => {
              const pct = 18 + ((h.tempC - low) / range) * 82;
              const color = rainColorFor(h.rain, dark);
              const isActive = i === safeIndex;
              return (
                <button
                  key={h.key}
                  type="button"
                  className={`nl-hour${isActive ? ' is-active' : ''}`}
                  onMouseEnter={() => setSelectedIndex(i)}
                  onFocus={() => setSelectedIndex(i)}
                  onClick={() => setSelectedIndex(i)}
                  aria-pressed={isActive}
                  aria-label={`${i === 0 ? 'Now' : formatHourLabel(h.timeIso, timezone)}: ${formatTempDeg(h.tempC, units)}, ${h.rain}% rain, spread ${formatSpread(h.spreadC, units, 0)}`}
                >
                  <span className="nl-hour-temp" style={{ color: t.text }}>
                    {formatTempDeg(h.tempC, units)}
                  </span>
                  <span className="nl-hour-track-col" aria-hidden="true">
                    <span
                      className="nl-hour-fill"
                      style={{ height: `${pct}%`, background: gradFor(h.rain, dark), boxShadow: glowFor(h.rain) }}
                    />
                  </span>
                  <span className="nl-hour-rain" style={{ color }}>
                    {h.rain}%
                  </span>
                  <span className="nl-hour-label" style={{ color: t.text3 }}>
                    {i === 0 ? 'Now' : formatHourLabel(h.timeIso, timezone)}
                  </span>
                </button>
              );
            })}
          </div>
        </>
      )}
    </section>
  );
}
