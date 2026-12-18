'use client';

import type { ThemeTokens } from '@/components/dashboard-theme';
import type { SummarySignal } from './types';

export interface AiPanelProps {
  t: ThemeTokens;
  dark: boolean;
  summary: string;
  fallback: boolean;
  loading: boolean;
  signals: SummarySignal[];
}

export default function AiPanel({ t, dark, summary, fallback, loading, signals }: AiPanelProps) {
  return (
    <section
      aria-label="AI interpretation"
      aria-busy={loading}
      className="wf-ai"
      style={{ background: t.glass, borderColor: t.border }}
    >
      <div className="wf-ai-accent" aria-hidden="true" />
      <div className="wf-ai-head">
        <div className="wf-ai-title-wrap">
          <span className="wf-ai-mark" aria-hidden="true">
            <span />
          </span>
          <h2 className="wf-ai-title">AI Interpretation</h2>
        </div>
        <span className="wf-ai-badge" style={{ color: t.text3, borderColor: t.border }}>
          {fallback ? 'Rule-based summary' : 'Interpreter, not forecaster'}
        </span>
      </div>

      <p aria-live="polite" className={`wf-ai-text${loading ? ' wf-thinking' : ''}`} style={{ color: t.text2 }}>
        {summary}
      </p>

      {signals.length > 0 && (
        <div className="wf-signals">
          <div className="wf-signals-title" style={{ color: t.text3 }}>
            What the data says
          </div>
          <dl className="wf-signals-grid">
            {signals.map((s) => (
              <div key={s.label} className="wf-signal" style={{ borderColor: t.borderSoft, background: t.bg }}>
                <dt style={{ color: t.text3 }}>{s.label}</dt>
                <dd style={{ color: t.text }}>{s.value}</dd>
              </div>
            ))}
          </dl>
        </div>
      )}

      <div className="wf-ai-foot" style={{ color: t.text3, borderTopColor: t.borderSoft }}>
        <span
          aria-hidden="true"
          style={{ background: dark ? 'oklch(0.75 0.14 150)' : 'oklch(0.55 0.13 150)', boxShadow: '0 0 8px oklch(0.7 0.15 150)' }}
        />
        Derived from provider consensus — no independent prediction is made.
      </div>
    </section>
  );
}
