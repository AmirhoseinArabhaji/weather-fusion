'use client';

import type { ThemeTokens } from '@/components/dashboard-theme';
import type { DailyItem } from './types';

export interface DailyForecastProps {
  t: ThemeTokens;
  items: DailyItem[];
  loading: boolean;
  error: string | null;
}

export default function DailyForecast({ t, items, loading, error }: DailyForecastProps) {
  return (
    <section aria-label="Daily outlook" className="wf-daily-section">
      <div className="wf-card-head wf-daily-head">
        <div className="wf-card-title-wrap">
          <h2 className="wf-card-title">Daily outlook</h2>
          <span className="wf-card-sub" style={{ color: t.text3 }}>
            5 days · high / low · range bar shows cross-provider spread
          </span>
        </div>
      </div>

      {loading && items.length === 0 ? (
        <div className="wf-daily-grid" aria-hidden="true">
          {Array.from({ length: 5 }, (_, i) => (
            <div key={i} className="wf-skeleton wf-skel-day" style={{ borderColor: t.border }} />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div role="status" className="wf-empty" style={{ color: t.text3 }}>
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
                className={`wf-day${d.isToday ? ' is-today' : ''}`}
                style={{
                  background: t.glass,
                  borderColor: d.isToday ? d.rainColor : t.border,
                  boxShadow: d.isToday ? `0 0 0 1px ${d.rainColor}33` : undefined,
                  ['--wf-day-accent' as string]: d.rainColor,
                }}
              >
                <div className="wf-day-top">
                  <span className="wf-day-label" style={{ color: t.text }}>
                    {d.dayLabel}
                  </span>
                  <span className="wf-day-rain" style={{ color: d.rainColor }}>
                    {d.rain}%
                  </span>
                </div>
                <div className="wf-day-body">
                  <div>
                    <div className="wf-day-temps">
                      <span style={{ color: t.text }}>{d.highDisplay}</span>
                      <span style={{ color: t.text3 }}>{d.lowDisplay}</span>
                    </div>
                    <div className="wf-day-condition" style={{ color: t.text2 }}>
                      {d.condition}
                    </div>
                  </div>
                  <span className="wf-day-icon" style={{ background: t.bg, color: t.text2 }}>
                    <Icon size={24} color={t.text2} />
                  </span>
                </div>

                <div className="wf-day-range" aria-hidden="true" style={{ background: t.trackBg }}>
                  <span
                    style={{
                      left: `${d.lowPos}%`,
                      width: `${Math.max(d.highPos - d.lowPos, 4)}%`,
                      background: `linear-gradient(90deg, ${d.rainColor}aa, ${d.rainColor})`,
                    }}
                  />
                </div>

                <div className="wf-day-foot">
                  {d.spreadDisplay ? (
                    <span title="Difference between providers' high/low forecasts">Provider spread {d.spreadDisplay}</span>
                  ) : (
                    <span>Single provider</span>
                  )}
                </div>
                <div className="wf-day-rainbar" aria-hidden="true" style={{ background: t.trackBg }}>
                  <span style={{ width: `${d.rain}%`, background: d.rainColor }} />
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
