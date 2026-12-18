'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { ProviderRow } from './types';

export interface ProviderSignalsProps {
  t: ThemeTokens;
  rows: ProviderRow[];
  note: string;
  loading: boolean;
}

export default function ProviderSignals({ t, rows, note, loading }: ProviderSignalsProps) {
  const mono = 'var(--font-jetbrains-mono), JetBrains Mono, monospace';
  const hasBinary = rows.some((r) => r.rainBinary);

  return (
    <section
      aria-label="Provider signals"
      className="wf-provider-card"
      style={{
        background: t.glass,
        border: `1px solid ${t.border}`,
        borderRadius: 22,
        padding: '26px 30px',
      }}
    >
      <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', marginBottom: 18, flexWrap: 'wrap', gap: 6 }}>
        <h2 style={{ margin: 0, fontSize: 16, fontWeight: 600, letterSpacing: '-0.01em' }}>Provider signals</h2>
        <div style={{ fontFamily: mono, fontSize: 10.5, color: t.text3 }}>{note}</div>
      </div>

      {rows.length === 0 ? (
        loading ? (
          <div aria-hidden="true">
            {Array.from({ length: 5 }, (_, i) => (
              <div key={i} className="wf-provider-row" style={{ borderBottom: `1px solid ${t.borderSoft}` }}>
                <div className="wf-skeleton wf-skeleton-line" style={{ width: 90 }} />
                <div className="wf-skeleton wf-skeleton-line" style={{ width: 38 }} />
                <div className="wf-skeleton wf-skeleton-line" style={{ width: '100%' }} />
                <div className="wf-skeleton wf-skeleton-line" style={{ width: 30, marginLeft: 'auto' }} />
              </div>
            ))}
          </div>
        ) : (
          <div role="status" style={{ fontFamily: mono, fontSize: 12.5, color: t.text3, padding: '8px 0' }}>
            No provider readings available.
          </div>
        )
      ) : (
        <div aria-label="Per-provider current readings">
          {rows.map((p) => (
            <div key={p.name} className="wf-provider-row" style={{ borderBottom: `1px solid ${t.borderSoft}` }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 9, minWidth: 0 }}>
                <div
                  aria-hidden="true"
                  style={{ width: 7, height: 7, borderRadius: '50%', background: p.color, boxShadow: `0 0 9px ${p.color}`, flexShrink: 0 }}
                />
                <span style={{ fontSize: 13.5, fontWeight: 600, color: t.text2, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {p.label}
                </span>
              </div>
              <div>
                <div style={{ fontFamily: mono, fontSize: 13, fontWeight: 600, color: t.text }}>{p.tempDisplay}</div>
                <div style={{ fontFamily: mono, fontSize: 10, color: t.text3 }}>{p.humidity}% hum</div>
                {p.cloudPct != null && (
                  <div style={{ fontFamily: mono, fontSize: 10, color: t.text3 }}>{p.cloudPct}% cloud</div>
                )}
              </div>
              <div aria-hidden="true" style={{ height: 6, background: t.trackBg, borderRadius: 4, overflow: 'hidden' }}>
                <div
                  style={{
                    height: '100%',
                    background: p.color,
                    borderRadius: 4,
                    width: `${p.rainPct ?? 0}%`,
                    boxShadow: `0 0 10px ${p.color}`,
                  }}
                />
              </div>
              <div
                style={{ fontFamily: mono, fontSize: 12.5, fontWeight: 600, textAlign: 'right', color: p.rainOutlierColor }}
                title={p.rainBinary ? 'Binary precipitation flag (excluded from agreement stats)' : undefined}
                aria-label={p.rainPct == null ? 'no rain probability' : `${p.rainPct}%${p.rainBinary ? ' binary estimate' : ''}`}
              >
                {p.rainPct == null ? '—' : `${p.rainPct}%${p.rainBinary ? '*' : ''}`}
              </div>
            </div>
          ))}
        </div>
      )}

      <div style={{ fontFamily: mono, fontSize: 10.5, color: t.text3, marginTop: 14, letterSpacing: '0.05em', lineHeight: 1.5 }}>
        {"Bar = today's rain probability forecast by each provider."}
        {hasBinary && ' * Binary 0/100 estimate — excluded from agreement statistics.'}
      </div>
    </section>
  );
}
