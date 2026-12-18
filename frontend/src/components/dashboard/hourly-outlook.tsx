'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { HourlyPoint } from './types';

export interface HourlyOutlookProps {
  t: ThemeTokens;
  dark: boolean;
  items: HourlyPoint[];
  loading: boolean;
  error: string | null;
}

export default function HourlyOutlook({ t, dark, items, loading, error }: HourlyOutlookProps) {
  const mono = 'var(--font-jetbrains-mono), JetBrains Mono, monospace';
  return (
    <section
      aria-label="Hourly outlook"
      className="wf-section-card"
      style={{ background: t.glass, border: `1px solid ${t.border}`, borderRadius: 24, marginBottom: 18 }}
    >
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 4, flexWrap: 'wrap', gap: 12 }}>
        <h2 style={{ margin: 0, fontSize: 17, fontWeight: 600, letterSpacing: '-0.01em' }}>Hourly outlook</h2>
        <div className="wf-legend" style={{ color: t.text3 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontFamily: mono, fontSize: 10.5 }}>
            <div style={{ width: 9, height: 9, borderRadius: 3, background: dark ? 'oklch(0.62 0.04 250)' : 'oklch(0.72 0.05 240)' }} /> Dry
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontFamily: mono, fontSize: 10.5 }}>
            <div style={{ width: 9, height: 9, borderRadius: 3, background: 'oklch(0.74 0.14 75)' }} /> Possible
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontFamily: mono, fontSize: 10.5 }}>
            <div style={{ width: 9, height: 9, borderRadius: 3, background: 'oklch(0.62 0.16 245)' }} /> Likely
          </div>
          <div style={{ fontFamily: mono, fontSize: 10.5, borderLeft: `1px solid ${t.border}`, paddingLeft: 14 }}>
            ° = provider spread (max−min)
          </div>
        </div>
      </div>

      {loading && items.length === 0 ? (
        <div className="wf-hourly-scroll" aria-hidden="true">
          {Array.from({ length: 12 }, (_, i) => (
            <div key={i} className="wf-hourly-col">
              <div className="wf-skeleton wf-skeleton-line" style={{ width: 28, marginBottom: 9 }} />
              <div className="wf-skeleton wf-skeleton-bar" style={{ height: 70 + ((i * 37) % 80) }} />
              <div className="wf-skeleton wf-skeleton-line" style={{ width: 26, marginTop: 9 }} />
              <div className="wf-skeleton wf-skeleton-line" style={{ width: 24, marginTop: 9 }} />
            </div>
          ))}
        </div>
      ) : items.length === 0 ? (
        <div role="status" style={{ fontFamily: mono, fontSize: 12.5, color: t.text3, padding: '18px 0' }}>
          {error ?? 'No hourly data returned for this location.'}
        </div>
      ) : (
        <div className="wf-hourly-scroll" role="list" aria-label="Hourly consensus forecast">
          {items.map((h) => (
            <div
              key={h.key}
              role="listitem"
              aria-label={`${h.hourLabel}: ${h.tempDisplay}, rain ${h.rain}%, provider spread ${h.spreadDisplay}`}
              style={{
                flex: '0 0 44px',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                height: '100%',
                justifyContent: 'flex-end',
                animation: 'riseIn 0.5s ease both',
              }}
            >
              <div style={{ fontFamily: mono, fontSize: 12, fontWeight: 600, color: t.text, marginBottom: 9 }}>{h.tempDisplay}</div>
              <div
                aria-hidden="true"
                style={{
                  width: '100%',
                  maxWidth: 34,
                  background: t.trackBg,
                  borderRadius: 17,
                  height: h.barHeight,
                  display: 'flex',
                  alignItems: 'flex-end',
                  overflow: 'hidden',
                }}
              >
                <div style={{ width: '100%', background: h.gradient, borderRadius: 17, height: '100%', boxShadow: h.glow }} />
              </div>
              <div style={{ fontFamily: mono, fontSize: 10.5, color: t.text3, marginTop: 9 }}>{h.spreadDisplay}</div>
              <div style={{ fontFamily: mono, fontSize: 11.5, fontWeight: 600, color: h.rainColor, marginTop: 8 }}>{h.rain}%</div>
              <div style={{ fontSize: 12, color: t.text2, marginTop: 5 }}>{h.hourLabel}</div>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}
