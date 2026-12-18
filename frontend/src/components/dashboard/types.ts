import type { ComponentType } from 'react';
import type { WeatherCondition } from '@/lib/weather-types';

export type DashboardIcon = ComponentType<{ size?: number | string; color?: string }>;

export interface HeroMetric {
  label: string;
  value: string;
  sub?: string;
  muted?: boolean;
}

export interface SummarySignal {
  label: string;
  value: string;
}

export interface ProviderRow {
  name: string;
  label: string;
  color: string;
  condition: string;
  tempDisplay: string;
  feelsDisplay: string;
  humidity: number;
  cloudPct: number | null;
  gustDisplay: string;
  rainPct: number | null;
  rainBinary: boolean;
  rainOutlierColor: string;
  tempPos: number;
}

export interface HourlyItem {
  key: string;
  timeIso: string;
  tempC: number;
  spreadC: number;
  rain: number;
  condition: WeatherCondition;
  description: string;
}

export interface DailyItem {
  key: string;
  dayLabel: string;
  isToday: boolean;
  highDisplay: string;
  lowDisplay: string;
  rain: number;
  condition: string;
  icon: DashboardIcon;
  rainColor: string;
  spreadDisplay: string | null;
  lowPos: number;
  highPos: number;
}
