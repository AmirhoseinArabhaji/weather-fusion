'use client';

import type { ReactNode } from 'react';

export interface NoticeProps {
  tone: 'error' | 'warn';
  dark: boolean;
  children: ReactNode;
  action?: ReactNode;
  onDismiss?: () => void;
  dismissLabel?: string;
}

export default function Notice({ tone, dark, children, action, onDismiss, dismissLabel }: NoticeProps) {
  const palette =
    tone === 'error'
      ? {
          bg: dark ? 'oklch(0.28 0.08 25)' : 'oklch(0.97 0.035 30)',
          border: dark ? 'oklch(0.5 0.13 25)' : 'oklch(0.85 0.08 30)',
          text: dark ? 'oklch(0.92 0.05 30)' : 'oklch(0.38 0.13 28)',
        }
      : {
          bg: dark ? 'oklch(0.28 0.06 75)' : 'oklch(0.97 0.05 85)',
          border: dark ? 'oklch(0.5 0.13 70)' : 'oklch(0.8 0.13 75)',
          text: dark ? 'oklch(0.92 0.05 85)' : 'oklch(0.38 0.09 70)',
        };
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      style={{
        background: palette.bg,
        border: `1px solid ${palette.border}`,
        borderRadius: 16,
        padding: '13px 16px',
        marginBottom: 18,
        display: 'flex',
        alignItems: 'center',
        gap: 12,
      }}
    >
      <span aria-hidden="true" style={{ fontSize: 16, lineHeight: 1, flexShrink: 0 }}>
        ⚠️
      </span>
      <span style={{ fontSize: 13, color: palette.text, lineHeight: 1.45, flex: 1 }}>{children}</span>
      {action}
      {onDismiss && (
        <button
          type="button"
          onClick={onDismiss}
          aria-label={dismissLabel ?? 'Dismiss'}
          style={{
            background: 'transparent',
            border: 'none',
            cursor: 'pointer',
            fontSize: 16,
            lineHeight: 1,
            color: palette.text,
            padding: 4,
            flexShrink: 0,
          }}
        >
          ✕
        </button>
      )}
    </div>
  );
}
