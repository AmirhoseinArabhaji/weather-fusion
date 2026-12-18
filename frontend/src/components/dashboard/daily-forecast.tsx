'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { DailyPoint } from './types';

export interface DailyForecastProps {
  t: ThemeTokens;
  dark: boolean;
  items: DailyPoint[];
  loading: boolean;
  error: string | null;
}

export default function DailyForecast({ t, items, loading, error }: DailyForecastProps) {
  return (
    <section aria-label="Daily outlook" style={{ marginBottom: 18 }}>
      <div style={{ display: 'flex', alignItems: 'baseline', gap: 10, marginBottom: 12, flexWrap: 'wrap' }}>
        <h2 style={{ margin: 0, fontSize: 17, fontWeight: 600, letterSpacing: '-0.01em' }}>Daily outlook</h2>
        <span style={{ fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace', fontSize: 10.5, color: t.text3 }}>
          5-day consensus · high / low
        </span>
      </div>

      {loading && items.length === 0 ? (
        <div className="wf-daily-grid" aria-hidden="true">
          {Array.from({ length: 5 }, (_, i) => (
            <div
              key={i}
              className="wf-skeleton wf-daily-skeleton"
              style={{ borderRadius: 18, border: `1px solid ${t.border}` }}
            />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div
          role="status"
          style={{
            fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
            fontSize: 12.5,
            color: t.text3,
            padding: '10px 0',
          }}
        >
          {error ?? 'No daily forecast data returned for this location.'}
        </div>
      ) : (
        <div className="wf-daily-grid">
          {items.map((d) => {
            const Icon = d.icon;
            return (
              <article
                key={d.key}
                aria-label={`${d.dayLabel}: high ${d.highDisplay}, low ${d.lowDisplay}, rain ${d.rain}%, ${d.condition}`}
                style={{
                  background: t.glass,
                  border: `1px solid ${t.border}`,
                  borderRadius: 18,
                  padding: 20,
                  position: 'relative',
                  overflow: 'hidden',
                }}
              >
                <div aria-hidden="true" style={{ position: 'absolute', left: 0, top: 0, bottom: 0, width: 3, background: d.rainColor, opacity: 0.85 }} />
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 14 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                    <Icon size={18} color={t.text3} />
                    <div style={{ fontSize: 13.5, fontWeight: 600, color: t.text }}>{d.dayLabel}</div>
                  </div>
                  <div style={{ fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace', fontSize: 10.5, fontWeight: 600, color: d.rainColor }}>
                    {d.rain}%
                  </div>
                </div>
                <div style={{ display: 'flex', alignItems: 'baseline', gap: 9 }}>
                  <div style={{ fontSize: 27, fontWeight: 600, letterSpacing: '-0.02em' }}>{d.highDisplay}</div>
                  <div style={{ fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace', fontSize: 14, color: t.text3 }}>{d.lowDisplay}</div>
                </div>
                <div style={{ fontSize: 12.5, color: t.text3, marginTop: 10 }}>{d.condition}</div>
                {d.spreadDisplay && (
                  <div
                    style={{
                      fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
                      fontSize: 10.5,
                      color: t.text3,
                      marginTop: 6,
                    }}
                  >
                    Provider spread {d.spreadDisplay}
                  </div>
                )}
                <div style={{ height: 4, background: t.trackBg, borderRadius: 3, marginTop: 12, overflow: 'hidden' }} aria-hidden="true">
                  <div style={{ height: '100%', background: d.rainColor, borderRadius: 3, width: `${d.rain}%` }} />
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
