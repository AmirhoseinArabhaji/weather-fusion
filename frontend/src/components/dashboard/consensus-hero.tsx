'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { ConfidenceResult } from '@/lib/dashboard-utils';
import type { HeroMetric, IconComponent } from './types';

export interface ConsensusHeroProps {
  t: ThemeTokens;
  locationName: string;
  localTime: string | null;
  confidencePercent: number | null;
  tempDisplay: string;
  unitSymbol: string;
  conditionIcon: IconComponent;
  hasData: boolean;
  loading: boolean;
  conditionLine: string;
  metrics: HeroMetric[];
  tempConfidence: ConfidenceResult;
  tempDetail: string;
  rainConfidence: ConfidenceResult;
  rainDetail: string;
  refreshing: boolean;
  onRefresh: () => void;
}

function ConfidenceCard({
  title,
  detail,
  data,
}: {
  title: string;
  detail: string;
  data: ConfidenceResult;
}) {
  return (
    <div style={{ flex: 1, minWidth: 0, background: data.soft, border: `1px solid ${data.ring}`, borderRadius: 15, padding: '14px 16px' }}>
      <div
        style={{
          fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
          fontSize: 10,
          letterSpacing: '0.12em',
          textTransform: 'uppercase',
          color: data.strong,
          marginBottom: 8,
        }}
      >
        {title}
      </div>
      <div style={{ display: 'flex', alignItems: 'baseline', gap: 7, flexWrap: 'wrap' }}>
        <div style={{ fontSize: data.label.length > 9 ? 15 : 21, fontWeight: 700, color: data.strong, lineHeight: 1.15 }}>{data.label}</div>
        <div
          style={{
            fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
            fontSize: 11,
            color: data.strong,
            opacity: 0.8,
          }}
        >
          {detail}
        </div>
      </div>
      <div style={{ display: 'flex', gap: 3, marginTop: 9 }} aria-hidden="true">
        {data.pips.map((pip, i) => (
          <div key={i} style={{ flex: 1, height: 3, borderRadius: 2, background: pip.color }} />
        ))}
      </div>
    </div>
  );
}

export default function ConsensusHero({
  t,
  locationName,
  localTime,
  confidencePercent,
  tempDisplay,
  unitSymbol,
  conditionIcon: ConditionIcon,
  hasData,
  loading,
  conditionLine,
  metrics,
  tempConfidence,
  tempDetail,
  rainConfidence,
  rainDetail,
  refreshing,
  onRefresh,
}: ConsensusHeroProps) {
  return (
    <section
      aria-label="Current consensus conditions"
      className="wf-hero-card"
      style={{
        position: 'relative',
        borderRadius: 24,
        overflow: 'hidden',
        background: t.heroBg,
        border: `1px solid ${t.heroBorder}`,
        boxShadow: t.heroShadow,
      }}
    >
      <div
        aria-hidden="true"
        style={{
          position: 'absolute',
          right: -70,
          top: -70,
          width: 280,
          height: 280,
          borderRadius: '50%',
          background: 'radial-gradient(circle, oklch(0.7 0.16 235 / 0.3), transparent 68%)',
        }}
      />
      <div style={{ position: 'relative' }}>
        <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 12, marginBottom: 12 }}>
          <div style={{ minWidth: 0 }}>
            <div
              style={{
                fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
                fontSize: 10.5,
                letterSpacing: '0.16em',
                textTransform: 'uppercase',
                color: t.heroLabel,
              }}
            >
              Consensus now
            </div>
            <h1 className="wf-hero-location" style={{ color: t.heroText }}>
              {locationName}
            </h1>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexShrink: 0 }}>
            <div style={{ textAlign: 'right' }}>
              {localTime && (
                <time
                  aria-label="Local time at this location"
                  style={{
                    display: 'block',
                    fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
                    fontSize: 12.5,
                    fontWeight: 600,
                    color: t.heroText,
                    opacity: 0.9,
                  }}
                >
                  {localTime}
                </time>
              )}
              {confidencePercent != null && (
                <div
                  style={{
                    fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
                    fontSize: 10.5,
                    color: t.heroSub,
                    marginTop: 4,
                  }}
                >
                  {Math.round(confidencePercent * 100)}% confidence
                </div>
              )}
            </div>
            <button
              type="button"
              onClick={onRefresh}
              aria-label="Refresh weather data"
              title="Refresh weather data"
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                width: 32,
                height: 32,
                borderRadius: 10,
                border: `1px solid ${t.heroBorder}`,
                background: 'oklch(1 0 0 / 0.08)',
                color: t.heroText,
                cursor: 'pointer',
                flexShrink: 0,
              }}
            >
              <svg
                width="15"
                height="15"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
                style={{ animation: refreshing ? 'spin 1s linear infinite' : 'none' }}
              >
                <path d="M21 12a9 9 0 1 1-2.64-6.36" />
                <path d="M21 3v6h-6" />
              </svg>
            </button>
          </div>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8, flexShrink: 0 }}>
            {!hasData && loading ? (
              <div className="wf-skeleton wf-skeleton-temp" aria-hidden="true" />
            ) : (
              <>
                <div className="wf-hero-temp" style={{ color: t.heroText }}>
                  {tempDisplay}
                </div>
                <div style={{ fontSize: 20, fontWeight: 500, color: t.heroLabel, marginTop: 8 }}>{unitSymbol}</div>
              </>
            )}
          </div>
          <div style={{ flex: 1, minWidth: 0, display: 'flex', justifyContent: 'center' }}>
            {!hasData && loading ? (
              <div className="wf-skeleton wf-skeleton-icon" aria-hidden="true" />
            ) : (
              <div className="wf-hero-icon-box">
                <ConditionIcon size="65%" color={t.heroText} />
              </div>
            )}
          </div>
        </div>
        <div className="wf-hero-condition" style={{ color: t.heroSub }}>
          {conditionLine}
        </div>

        {metrics.length > 0 && (
          <dl className="wf-metrics-grid" aria-label="Consensus conditions detail">
            {metrics.map((m) => (
              <div key={m.label} className="wf-metric">
                <dt style={{ color: t.heroLabel }}>{m.label}</dt>
                <dd style={{ color: t.heroText }}>
                  {m.value}
                  {m.sub && <span style={{ color: t.heroSub }}>{m.sub}</span>}
                </dd>
              </div>
            ))}
          </dl>
        )}

        <div className="wf-confidence-grid">
          <ConfidenceCard title="Temperature agreement" detail={tempDetail} data={tempConfidence} />
          <ConfidenceCard title="Rain today" detail={rainDetail} data={rainConfidence} />
        </div>
      </div>
    </section>
  );
}
