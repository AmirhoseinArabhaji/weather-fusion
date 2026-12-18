'use client';

import type { ThemeTokens } from '@/components/dashboard-theme';
import type { ProviderRow } from './types';

export interface ProviderComparisonProps {
  t: ThemeTokens;
  rows: ProviderRow[];
  note: string;
  loading: boolean;
}

export default function ProviderComparison({ t, rows, note, loading }: ProviderComparisonProps) {
  const hasBinary = rows.some((r) => r.rainBinary);

  return (
    <section
      aria-label="Provider comparison"
      className="wf-card wf-providers"
      style={{ background: t.glass, borderColor: t.border, ['--wf-surface' as string]: t.glass }}
    >
      <div className="wf-card-head">
        <div className="wf-card-title-wrap">
          <h2 className="wf-card-title">Provider comparison</h2>
          <span className="wf-card-sub" style={{ color: t.text3 }}>
            {note}
          </span>
          <span className="wf-mobile-hint" style={{ color: t.text3 }}>
            Swipe table horizontally →
          </span>
        </div>
      </div>

      {rows.length === 0 ? (
        loading ? (
          <div aria-hidden="true">
            {Array.from({ length: 5 }, (_, i) => (
              <div key={i} className="wf-skel-row">
                <div className="wf-skeleton wf-skel-line" style={{ width: 110 }} />
                <div className="wf-skeleton wf-skel-line" style={{ width: 90 }} />
                <div className="wf-skeleton wf-skel-line" style={{ width: 46 }} />
                <div className="wf-skeleton wf-skel-line" style={{ width: 120 }} />
              </div>
            ))}
          </div>
        ) : (
          <div role="status" className="wf-empty" style={{ color: t.text3 }}>
            No provider readings available.
          </div>
        )
      ) : (
        <div className="wf-table-wrap" tabIndex={0} aria-label="Provider readings table, scroll horizontally on small screens">
          <table className="wf-table">
            <thead>
              <tr style={{ color: t.text3 }}>
                <th>Provider</th>
                <th>Condition</th>
                <th>
                  Temp
                  <span className="wf-th-hint">dot = coolest → warmest</span>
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
                  <td className="wf-provider-cell">
                    <span aria-hidden="true" className="wf-provider-dot" style={{ background: p.color, boxShadow: `0 0 8px ${p.color}` }} />
                    <span className="wf-provider-name" style={{ color: t.text }}>
                      {p.label}
                    </span>
                  </td>
                  <td style={{ color: t.text2 }}>{p.condition}</td>
                  <td className="wf-temp-cell">
                    <span style={{ color: t.text }}>{p.tempDisplay}</span>
                    <span className="wf-temp-track" style={{ background: t.trackBg }} aria-hidden="true">
                      <span style={{ left: `${p.tempPos}%`, background: p.color }} />
                    </span>
                  </td>
                  <td style={{ color: t.text2 }}>{p.feelsDisplay}</td>
                  <td style={{ color: t.text2 }}>{p.humidity}%</td>
                  <td style={{ color: t.text2 }}>{p.cloudPct != null ? `${p.cloudPct}%` : '—'}</td>
                  <td style={{ color: t.text2 }}>{p.gustDisplay}</td>
                  <td>
                    <div className="wf-rain-cell">
                      <span style={{ color: p.rainOutlierColor }} title={p.rainBinary ? 'Binary precipitation flag (excluded from agreement stats)' : undefined}>
                        {p.rainPct == null ? '—' : `${p.rainPct}%${p.rainBinary ? '*' : ''}`}
                      </span>
                      <span className="wf-rain-track" style={{ background: t.trackBg }} aria-hidden="true">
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

      <div className="wf-providers-foot" style={{ color: t.text3 }}>
        Rain today = each provider&apos;s forecast probability for today. Temp dot shows each provider&apos;s position from coolest to warmest (not a control).
        {hasBinary && ' * Binary 0/100 estimate — excluded from agreement statistics.'}
      </div>
    </section>
  );
}
