import type { ComponentType } from 'react';
import type { WeatherCondition } from '@/lib/weather-types';

export type NlIcon = ComponentType<{ size?: number | string; color?: string }>;

export interface NlHeroMetric {
  label: string;
  value: string;
  sub?: string;
  muted?: boolean;
}

export interface NlSignal {
  label: string;
  value: string;
}

export interface NlProviderRow {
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

export interface NlHourlyItem {
  key: string;
  timeIso: string;
  tempC: number;
  spreadC: number;
  rain: number;
  condition: WeatherCondition;
  description: string;
}

export interface NlDailyItem {
  key: string;
  dayLabel: string;
  isToday: boolean;
  highDisplay: string;
  lowDisplay: string;
  rain: number;
  condition: string;
  icon: NlIcon;
  rainColor: string;
  spreadDisplay: string | null;
  lowPos: number;
  highPos: number;
}
