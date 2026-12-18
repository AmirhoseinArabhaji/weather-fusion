'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { NlDailyItem } from './types';

export interface NewLookDailyProps {
  t: ThemeTokens;
  items: NlDailyItem[];
  loading: boolean;
  error: string | null;
}

export default function NewLookDaily({ t, items, loading, error }: NewLookDailyProps) {
  return (
    <section aria-label="Daily outlook" className="nl-daily-section">
      <div className="nl-card-head nl-daily-head">
        <div className="nl-card-title-wrap">
          <h2 className="nl-card-title">Daily outlook</h2>
          <span className="nl-card-sub" style={{ color: t.text3 }}>
            5 days · high / low · range bar shows cross-provider spread
          </span>
        </div>
      </div>

      {loading && items.length === 0 ? (
        <div className="nl-daily-grid" aria-hidden="true">
          {Array.from({ length: 5 }, (_, i) => (
            <div key={i} className="nl-skeleton nl-skel-day" style={{ borderColor: t.border }} />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div role="status" className="nl-empty" style={{ color: t.text3 }}>
          {error ?? 'No daily forecast data returned for this location.'}
        </div>
      ) : (
        <div className="nl-daily-grid">
          {items.map((d) => {
            const Icon = d.icon;
            return (
              <article
                key={d.key}
                aria-label={`${d.dayLabel}: high ${d.highDisplay}, low ${d.lowDisplay}, rain ${d.rain}%, ${d.condition}`}
                className={`nl-day${d.isToday ? ' is-today' : ''}`}
                style={{
                  background: t.glass,
                  borderColor: d.isToday ? d.rainColor : t.border,
                  boxShadow: d.isToday ? `0 0 0 1px ${d.rainColor}33` : undefined,
                  ['--nl-day-accent' as string]: d.rainColor,
                }}
              >
                <div className="nl-day-top">
                  <span className="nl-day-label" style={{ color: t.text }}>
                    {d.dayLabel}
                  </span>
                  <span className="nl-day-rain" style={{ color: d.rainColor }}>
                    {d.rain}%
                  </span>
                </div>
                <div className="nl-day-body">
                  <div>
                    <div className="nl-day-temps">
                      <span style={{ color: t.text }}>{d.highDisplay}</span>
                      <span style={{ color: t.text3 }}>{d.lowDisplay}</span>
                    </div>
                    <div className="nl-day-condition" style={{ color: t.text2 }}>
                      {d.condition}
                    </div>
                  </div>
                  <span className="nl-day-icon" style={{ background: t.bg, color: t.text2 }}>
                    <Icon size={24} color={t.text2} />
                  </span>
                </div>

                <div className="nl-day-range" aria-hidden="true" style={{ background: t.trackBg }}>
                  <span
                    style={{
                      left: `${d.lowPos}%`,
                      width: `${Math.max(d.highPos - d.lowPos, 4)}%`,
                      background: `linear-gradient(90deg, ${d.rainColor}aa, ${d.rainColor})`,
                    }}
                  />
                </div>

                <div className="nl-day-foot">
                  {d.spreadDisplay ? (
                    <span title="Difference between providers' high/low forecasts">Provider spread {d.spreadDisplay}</span>
                  ) : (
                    <span>Single provider</span>
                  )}
                </div>
                <div className="nl-day-rainbar" aria-hidden="true" style={{ background: t.trackBg }}>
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
