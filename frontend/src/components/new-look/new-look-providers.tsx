'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { NlProviderRow } from './types';

export interface NewLookProvidersProps {
  t: ThemeTokens;
  rows: NlProviderRow[];
  note: string;
  loading: boolean;
}

export default function NewLookProviders({ t, rows, note, loading }: NewLookProvidersProps) {
  const hasBinary = rows.some((r) => r.rainBinary);

  return (
    <section
      aria-label="Provider comparison"
      className="nl-card nl-providers"
      style={{ background: t.glass, borderColor: t.border, ['--nl-surface' as string]: t.glass }}
    >
      <div className="nl-card-head">
        <div className="nl-card-title-wrap">
          <h2 className="nl-card-title">Provider comparison</h2>
          <span className="nl-card-sub" style={{ color: t.text3 }}>
            {note}
          </span>
          <span className="nl-mobile-hint" style={{ color: t.text3 }}>
            Swipe table horizontally →
          </span>
        </div>
      </div>

      {rows.length === 0 ? (
        loading ? (
          <div aria-hidden="true">
            {Array.from({ length: 5 }, (_, i) => (
              <div key={i} className="nl-skel-row">
                <div className="nl-skeleton nl-skel-line" style={{ width: 110 }} />
                <div className="nl-skeleton nl-skel-line" style={{ width: 90 }} />
                <div className="nl-skeleton nl-skel-line" style={{ width: 46 }} />
                <div className="nl-skeleton nl-skel-line" style={{ width: 120 }} />
              </div>
            ))}
          </div>
        ) : (
          <div role="status" className="nl-empty" style={{ color: t.text3 }}>
            No provider readings available.
          </div>
        )
      ) : (
        <div className="nl-table-wrap" tabIndex={0} aria-label="Provider readings table, scroll horizontally on small screens">
          <table className="nl-table">
            <thead>
              <tr style={{ color: t.text3 }}>
                <th>Provider</th>
                <th>Condition</th>
                <th>
                  Temp
                  <span className="nl-th-hint">dot = coolest → warmest</span>
                </th>
                <th>Feels</th>
                <th>Humidity</th>
                <th>Cloud</th>
                <th>Gust</th>
                <th>Rain today</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((p) => (
                <tr key={p.name} style={{ borderTopColor: t.borderSoft }}>
                  <td className="nl-provider-cell">
                    <span aria-hidden="true" className="nl-provider-dot" style={{ background: p.color, boxShadow: `0 0 8px ${p.color}` }} />
                    <span className="nl-provider-name" style={{ color: t.text }}>
                      {p.label}
                    </span>
                  </td>
                  <td style={{ color: t.text2 }}>{p.condition}</td>
                  <td className="nl-temp-cell">
                    <span style={{ color: t.text }}>{p.tempDisplay}</span>
                    <span className="nl-temp-track" style={{ background: t.trackBg }} aria-hidden="true">
                      <span style={{ left: `${p.tempPos}%`, background: p.color }} />
                    </span>
                  </td>
                  <td style={{ color: t.text2 }}>{p.feelsDisplay}</td>
                  <td style={{ color: t.text2 }}>{p.humidity}%</td>
                  <td style={{ color: t.text2 }}>{p.cloudPct != null ? `${p.cloudPct}%` : '—'}</td>
                  <td style={{ color: t.text2 }}>{p.gustDisplay}</td>
                  <td>
                    <div className="nl-rain-cell">
                      <span style={{ color: p.rainOutlierColor }} title={p.rainBinary ? 'Binary precipitation flag (excluded from agreement stats)' : undefined}>
                        {p.rainPct == null ? '—' : `${p.rainPct}%${p.rainBinary ? '*' : ''}`}
                      </span>
                      <span className="nl-rain-track" style={{ background: t.trackBg }} aria-hidden="true">
                        <span style={{ width: `${p.rainPct ?? 0}%`, background: p.color }} />
                      </span>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <div className="nl-providers-foot" style={{ color: t.text3 }}>
        Rain today = each provider&apos;s forecast probability for today. Temp dot shows each provider&apos;s position from coolest to warmest (not a control).
        {hasBinary && ' * Binary 0/100 estimate — excluded from agreement statistics.'}
      </div>
    </section>
  );
}
