import type { ComponentType } from 'react';

export type IconComponent = ComponentType<{ size?: number | string; color?: string }>;

export interface ProviderStatus {
  provider: string;
  status: 'ok' | 'error';
}

export interface HourlyPoint {
  key: string;
  hourLabel: string;
  tempDisplay: string;
  spreadDisplay: string;
  rain: number;
  barHeight: string;
  rainColor: string;
  gradient: string;
  glow: string;
}

export interface DailyPoint {
  key: string;
  dayLabel: string;
  highDisplay: string;
  lowDisplay: string;
  rain: number;
  condition: string;
  icon: IconComponent;
  rainColor: string;
  spreadDisplay: string | null;
}

export interface ProviderRow {
  name: string;
  label: string;
  color: string;
  tempDisplay: string;
  humidity: number;
  cloudPct: number | null;
  rainPct: number | null;
  rainBinary: boolean;
  rainOutlierColor: string;
}

export interface HeroMetric {
  label: string;
  value: string;
  sub?: string;
}
