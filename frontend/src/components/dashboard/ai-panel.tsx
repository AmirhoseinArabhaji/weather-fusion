'use client';

import type { ThemeTokens } from '../dashboard-theme';

export interface AiPanelProps {
  t: ThemeTokens;
  dark: boolean;
  summary: string;
  fallback: boolean;
  loading: boolean;
}

export default function AiPanel({ t, dark, summary, fallback, loading }: AiPanelProps) {
  return (
    <section
      aria-label="AI interpretation"
      aria-busy={loading}
      className="wf-ai-panel"
      style={{
        background: t.glass,
        border: `1px solid ${t.border}`,
        borderRadius: 24,
        display: 'flex',
        flexDirection: 'column',
        position: 'relative',
        overflow: 'hidden',
      }}
    >
      <div
        aria-hidden="true"
        style={{
          position: 'absolute',
          left: 0,
          top: 26,
          bottom: 26,
          width: 2,
          background: 'linear-gradient(180deg, transparent, oklch(0.68 0.16 235), transparent)',
        }}
      />
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, marginBottom: 16, flexWrap: 'wrap' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div
            aria-hidden="true"
            style={{
              width: 22,
              height: 22,
              borderRadius: 7,
              background: 'linear-gradient(145deg, oklch(0.68 0.16 235), oklch(0.5 0.19 275))',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              boxShadow: '0 0 14px oklch(0.6 0.16 250 / 0.45)',
            }}
          >
            <div style={{ width: 6, height: 6, borderRadius: '50%', background: '#fff' }} />
          </div>
          <div style={{ fontSize: 18, fontWeight: 600, letterSpacing: '-0.01em' }}>AI Interpretation</div>
        </div>
        <div
          style={{
            fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
            fontSize: 10,
            letterSpacing: '0.1em',
            textTransform: 'uppercase',
            color: t.text3,
            border: `1px solid ${t.border}`,
            borderRadius: 20,
            padding: '4px 10px',
          }}
        >
          {fallback ? 'Rule-based summary' : 'Interpreter, not forecaster'}
        </div>
      </div>
      <div
        aria-live="polite"
        className={loading ? 'wf-thinking' : undefined}
        style={{ fontSize: 19.5, lineHeight: 1.65, color: t.text2, flex: 1, letterSpacing: '-0.005em' }}
      >
        {summary}
      </div>
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 10,
          fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
          fontSize: 10.5,
          color: t.text3,
          marginTop: 20,
          paddingTop: 16,
          borderTop: `1px solid ${t.borderSoft}`,
        }}
      >
        <div
          aria-hidden="true"
          style={{
            width: 5,
            height: 5,
            borderRadius: '50%',
            background: dark ? 'oklch(0.75 0.14 150)' : 'oklch(0.55 0.13 150)',
            boxShadow: '0 0 8px oklch(0.7 0.15 150)',
          }}
        />
        Derived from provider consensus — no independent prediction is made.
      </div>
    </section>
  );
}
