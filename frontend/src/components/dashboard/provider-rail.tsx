'use client';

import type { ThemeTokens } from '../dashboard-theme';
import { chipMetaFor } from '../dashboard-theme';
import { providerLabel, providerSortIndex } from '@/lib/dashboard-utils';
import type { ProviderStatus } from './types';

export interface ProviderRailProps {
  t: ThemeTokens;
  dark: boolean;
  events: ProviderStatus[];
  settled: boolean;
  failedOverall: boolean;
}

export default function ProviderRail({ t, dark, events, settled, failedOverall }: ProviderRailProps) {
  const sorted = [...events].sort((a, b) => {
    const diff = providerSortIndex(a.provider) - providerSortIndex(b.provider);
    return diff !== 0 ? diff : a.provider.localeCompare(b.provider);
  });
  const okCount = events.filter((e) => e.status === 'ok').length;
  const failedCount = events.length - okCount;

  const gatheringLabel = !settled
    ? 'Gathering providers'
    : events.length === 0
      ? failedOverall
        ? 'Unable to load data'
        : 'Waiting for location'
      : 'Providers synced';
  const countLabel =
    events.length === 0
      ? settled
        ? 'No responses'
        : 'Waiting for responses'
      : failedCount > 0
        ? `${okCount} ok · ${failedCount} failed`
        : `${okCount} responded`;

  return (
    <div
      className="wf-rail wf-hide-scrollbar"
      role="status"
      aria-label="Provider fetch progress"
      style={{
        background: t.glass,
        border: `1px solid ${t.border}`,
        borderRadius: 16,
        padding: '13px 20px',
        marginBottom: 18,
        position: 'relative',
        overflow: 'hidden',
      }}
    >
      {!settled && (
        <div
          aria-hidden="true"
          style={{
            position: 'absolute',
            top: 0,
            left: 0,
            height: 1,
            width: '34%',
            background: 'linear-gradient(90deg, transparent, oklch(0.68 0.16 235), transparent)',
            animation: 'sweep 2.2s linear infinite',
          }}
        />
      )}
      <div style={{ display: 'flex', alignItems: 'center', gap: 9, whiteSpace: 'nowrap', flexShrink: 0 }}>
        <span
          style={{
            fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
            fontSize: 10.5,
            letterSpacing: '0.14em',
            textTransform: 'uppercase',
            color: t.text3,
            lineHeight: 1,
          }}
        >
          {gatheringLabel}
        </span>
        <span style={{ fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace', fontSize: 11, fontWeight: 600, color: t.text2, lineHeight: 1 }}>
          {countLabel}
        </span>
      </div>
      <div style={{ width: 1, height: 18, background: t.border, flexShrink: 0 }} />
      {events.length === 0 && !settled ? (
        <div className="wf-skeleton-row" aria-hidden="true">
          {Array.from({ length: 5 }, (_, i) => (
            <div key={i} className="wf-skeleton wf-skeleton-pill" />
          ))}
        </div>
      ) : (
        sorted.map((ev) => {
          const meta = chipMetaFor(ev.status, dark);
          return (
            <div
              key={ev.provider}
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 8,
                background: meta.chipBg,
                border: `1px solid ${meta.chipBorder}`,
                borderRadius: 20,
                padding: '5px 12px 5px 10px',
                transition: 'background 0.3s, border-color 0.3s',
                flexShrink: 0,
                whiteSpace: 'nowrap',
              }}
            >
              <div style={{ width: 6, height: 6, borderRadius: '50%', background: meta.dotColor, boxShadow: meta.dotGlow, flexShrink: 0 }} />
              <span style={{ fontSize: 12.5, fontWeight: 600, color: t.text2, lineHeight: 1 }}>{providerLabel(ev.provider)}</span>
              <span
                style={{
                  fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
                  fontSize: 10.5,
                  letterSpacing: '0.05em',
                  color: meta.labelColor,
                  lineHeight: 1,
                }}
              >
                {meta.label}
              </span>
            </div>
          );
        })
      )}
    </div>
  );
}
