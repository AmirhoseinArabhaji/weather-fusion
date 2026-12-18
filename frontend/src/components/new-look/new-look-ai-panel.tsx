'use client';

import type { ThemeTokens } from '../dashboard-theme';
import type { NlSignal } from './types';

export interface NewLookAiPanelProps {
  t: ThemeTokens;
  dark: boolean;
  summary: string;
  fallback: boolean;
  loading: boolean;
  signals: NlSignal[];
}

export default function NewLookAiPanel({ t, dark, summary, fallback, loading, signals }: NewLookAiPanelProps) {
  return (
    <section
      aria-label="AI interpretation"
      aria-busy={loading}
      className="nl-ai"
      style={{ background: t.glass, borderColor: t.border }}
    >
      <div className="nl-ai-accent" aria-hidden="true" />
      <div className="nl-ai-head">
        <div className="nl-ai-title-wrap">
          <span className="nl-ai-mark" aria-hidden="true">
            <span />
          </span>
          <h2 className="nl-ai-title">AI Interpretation</h2>
        </div>
        <span className="nl-ai-badge" style={{ color: t.text3, borderColor: t.border }}>
          {fallback ? 'Rule-based summary' : 'Interpreter, not forecaster'}
        </span>
      </div>

      <p aria-live="polite" className={`nl-ai-text${loading ? ' nl-thinking' : ''}`} style={{ color: t.text2 }}>
        {summary}
      </p>

      {signals.length > 0 && (
        <div className="nl-signals">
          <div className="nl-signals-title" style={{ color: t.text3 }}>
            What the data says
          </div>
          <dl className="nl-signals-grid">
            {signals.map((s) => (
              <div key={s.label} className="nl-signal" style={{ borderColor: t.borderSoft, background: t.bg }}>
                <dt style={{ color: t.text3 }}>{s.label}</dt>
                <dd style={{ color: t.text }}>{s.value}</dd>
              </div>
            ))}
          </dl>
        </div>
      )}

      <div className="nl-ai-foot" style={{ color: t.text3, borderTopColor: t.borderSoft }}>
        <span
          aria-hidden="true"
          style={{ background: dark ? 'oklch(0.75 0.14 150)' : 'oklch(0.55 0.13 150)', boxShadow: '0 0 8px oklch(0.7 0.15 150)' }}
        />
        Derived from provider consensus — no independent prediction is made.
      </div>
    </section>
  );
}
