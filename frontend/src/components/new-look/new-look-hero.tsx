'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { ConfidenceResult } from '@/lib/dashboard-utils';
import type { NlHeroMetric, NlIcon } from './types';

export interface NewLookHeroProps {
  t: ThemeTokens;
  locationName: string;
  localTime: string | null;
  updatedTime: string | null;
  confidencePercent: number | null;
  tempDisplay: string;
  unitSymbol: string;
  conditionIcon: NlIcon;
  hasData: boolean;
  loading: boolean;
  conditionLine: string;
  accent: string;
  metrics: NlHeroMetric[];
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
    <div className="nl-agreement-card" style={{ background: data.soft, borderColor: data.ring }}>
      <div className="nl-agreement-title" style={{ color: data.strong }}>
        {title}
      </div>
      <div className="nl-agreement-row">
        <span className="nl-agreement-label" style={{ color: data.strong, fontSize: data.label.length > 9 ? 15 : 20 }}>
          {data.label}
        </span>
        <span className="nl-agreement-detail" style={{ color: data.strong }}>
          {detail}
        </span>
      </div>
      <div className="nl-pips" aria-hidden="true">
        {data.pips.map((pip, i) => (
          <span key={i} style={{ background: pip.color }} />
        ))}
      </div>
    </div>
  );
}

export default function NewLookHero({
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
}: NewLookHeroProps) {
  return (
    <section
      aria-label="Current consensus conditions"
      className="nl-hero"
      style={{ background: t.heroBg, borderColor: t.heroBorder, boxShadow: t.heroShadow }}
    >
      <div
        aria-hidden="true"
        className="nl-hero-glow"
        style={{ background: `radial-gradient(circle, color-mix(in oklch, ${accent} 55%, transparent), transparent 68%)` }}
      />
      <div className="nl-hero-inner">
        <div className="nl-hero-top">
          <div style={{ minWidth: 0 }}>
            <div className="nl-eyebrow" style={{ color: t.heroLabel }}>
              Consensus now
            </div>
            <h1 className="nl-hero-city" style={{ color: t.heroText }}>
              {locationName}
            </h1>
          </div>
          <div className="nl-hero-meta">
            {localTime && (
              <time aria-label="Local time at this location" className="nl-local-time" style={{ color: t.heroText }}>
                {localTime}
              </time>
            )}
            {confidencePercent != null && (
              <span className="nl-confidence-pill" style={{ color: t.heroSub, borderColor: t.heroBorder }}>
                {Math.round(confidencePercent * 100)}% confidence
              </span>
            )}
            <button
              type="button"
              className="nl-refresh"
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
                style={{ animation: refreshing ? 'nl-spin 1s linear infinite' : 'none' }}
              >
                <path d="M21 12a9 9 0 1 1-2.64-6.36" />
                <path d="M21 3v6h-6" />
              </svg>
            </button>
          </div>
        </div>

        <div className="nl-hero-main">
          <div className="nl-temp-wrap">
            {!hasData && loading ? (
              <div className="nl-skeleton nl-skeleton-temp" aria-hidden="true" />
            ) : (
              <>
                <span className="nl-temp" style={{ color: t.heroText }}>
                  {tempDisplay}
                </span>
                <span className="nl-temp-unit" style={{ color: t.heroLabel }}>
                  {unitSymbol}
                </span>
              </>
            )}
          </div>
          <div className="nl-icon-wrap">
            {!hasData && loading ? (
              <div className="nl-skeleton nl-skeleton-icon" aria-hidden="true" />
            ) : (
              <div className="nl-hero-icon">
                <ConditionIcon size="64%" color={t.heroText} />
              </div>
            )}
          </div>
        </div>

        <div className="nl-hero-condition" style={{ color: t.heroSub }}>
          {conditionLine}
          {updatedTime && (
            <span className="nl-updated" style={{ color: t.heroLabel }}>
              Updated {updatedTime}
            </span>
          )}
        </div>

        <dl className="nl-metrics" aria-label="Consensus conditions detail">
          {metrics.map((m) => (
            <div key={m.label} className={`nl-metric${m.muted ? ' is-muted' : ''}`}>
              <dt style={{ color: t.heroLabel }}>{m.label}</dt>
              <dd style={{ color: t.heroText }}>
                {m.value}
                {m.sub && <span style={{ color: t.heroSub }}>{m.sub}</span>}
              </dd>
            </div>
          ))}
        </dl>

        <div className="nl-agreements">
          <AgreementCard title="Temperature agreement" detail={tempDetail} data={tempConfidence} />
          <AgreementCard title="Rain agreement" detail={rainDetail} data={rainConfidence} />
        </div>
      </div>
    </section>
  );
}
