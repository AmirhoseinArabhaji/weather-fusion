'use client';

import type { ThemeTokens } from '@/components/dashboard-theme';
import type { ConfidenceResult } from '@/lib/dashboard-utils';
import type { HeroMetric, DashboardIcon } from './types';

export interface ConsensusHeroProps {
  t: ThemeTokens;
  locationName: string;
  localTime: string | null;
  updatedTime: string | null;
  confidencePercent: number | null;
  tempDisplay: string;
  unitSymbol: string;
  conditionIcon: DashboardIcon;
  hasData: boolean;
  loading: boolean;
  conditionLine: string;
  accent: string;
  metrics: HeroMetric[];
  tempConfidence: ConfidenceResult;
  tempDetail: string;
  rainConfidence: ConfidenceResult;
  rainDetail: string;
  refreshing: boolean;
  onRefresh: () => void;
}

function AgreementCard({
  title,
  detail,
  data,
}: {
  title: string;
  detail: string;
  data: ConfidenceResult;
}) {
  return (
    <div className="wf-agreement-card" style={{ background: data.soft, borderColor: data.ring }}>
      <div className="wf-agreement-title" style={{ color: data.strong }}>
        {title}
      </div>
      <div className="wf-agreement-row">
        <span className="wf-agreement-label" style={{ color: data.strong, fontSize: data.label.length > 9 ? 15 : 20 }}>
          {data.label}
        </span>
        <span className="wf-agreement-detail" style={{ color: data.strong }}>
          {detail}
        </span>
      </div>
      <div className="wf-pips" aria-hidden="true">
        {data.pips.map((pip, i) => (
          <span key={i} style={{ background: pip.color }} />
        ))}
      </div>
    </div>
  );
}

export default function ConsensusHero({
  t,
  locationName,
  localTime,
  updatedTime,
  confidencePercent,
  tempDisplay,
  unitSymbol,
  conditionIcon: ConditionIcon,
  hasData,
  loading,
  conditionLine,
  accent,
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
      className="wf-hero"
      style={{ background: t.heroBg, borderColor: t.heroBorder, boxShadow: t.heroShadow }}
    >
      <div
        aria-hidden="true"
        className="wf-hero-glow"
        style={{ background: `radial-gradient(circle, color-mix(in oklch, ${accent} 55%, transparent), transparent 68%)` }}
      />
      <div className="wf-hero-inner">
        <div className="wf-hero-top">
          <div style={{ minWidth: 0 }}>
            <div className="wf-eyebrow" style={{ color: t.heroLabel }}>
              Consensus now
            </div>
            <h1 className="wf-hero-city" style={{ color: t.heroText }}>
              {locationName}
            </h1>
          </div>
          <div className="wf-hero-meta">
            {localTime && (
              <time aria-label="Local time at this location" className="wf-local-time" style={{ color: t.heroText }}>
                {localTime}
              </time>
            )}
            {confidencePercent != null && (
              <span className="wf-confidence-pill" style={{ color: t.heroSub, borderColor: t.heroBorder }}>
                {Math.round(confidencePercent * 100)}% confidence
              </span>
            )}
            <button
              type="button"
              className="wf-refresh"
              onClick={onRefresh}
              aria-label="Refresh weather data"
              title="Refresh weather data"
              style={{ color: t.heroText, borderColor: t.heroBorder }}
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
                style={{ animation: refreshing ? 'wf-spin 1s linear infinite' : 'none' }}
              >
                <path d="M21 12a9 9 0 1 1-2.64-6.36" />
                <path d="M21 3v6h-6" />
              </svg>
            </button>
          </div>
        </div>

        <div className="wf-hero-main">
          <div className="wf-temp-wrap">
            {!hasData && loading ? (
              <div className="wf-skeleton wf-skeleton-temp" aria-hidden="true" />
            ) : (
              <>
                <span className="wf-temp" style={{ color: t.heroText }}>
                  {tempDisplay}
                </span>
                <span className="wf-temp-unit" style={{ color: t.heroLabel }}>
                  {unitSymbol}
                </span>
              </>
            )}
          </div>
          <div className="wf-icon-wrap">
            {!hasData && loading ? (
              <div className="wf-skeleton wf-skeleton-icon" aria-hidden="true" />
            ) : (
              <div className="wf-hero-icon">
                <ConditionIcon size="64%" color={t.heroText} />
              </div>
            )}
          </div>
        </div>

        <div className="wf-hero-condition" style={{ color: t.heroSub }}>
          {conditionLine}
          {updatedTime && (
            <span className="wf-updated" style={{ color: t.heroLabel }}>
              Updated {updatedTime}
            </span>
          )}
        </div>

        <dl className="wf-metrics" aria-label="Consensus conditions detail">
          {metrics.map((m) => (
            <div key={m.label} className={`wf-metric${m.muted ? ' is-muted' : ''}`}>
              <dt style={{ color: t.heroLabel }}>{m.label}</dt>
              <dd style={{ color: t.heroText }}>
                {m.value}
                {m.sub && <span style={{ color: t.heroSub }}>{m.sub}</span>}
              </dd>
            </div>
          ))}
        </dl>

        <div className="wf-agreements">
          <AgreementCard title="Temperature agreement" detail={tempDetail} data={tempConfidence} />
          <AgreementCard title="Rain agreement" detail={rainDetail} data={rainConfidence} />
        </div>
      </div>
    </section>
  );
}
