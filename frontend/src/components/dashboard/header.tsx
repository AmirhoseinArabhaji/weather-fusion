'use client';

import Image from 'next/image';
import type { ThemeTokens } from '../dashboard-theme';
import LocationAutocomplete from '../location-autocomplete';
import type { TemperatureUnit } from '@/lib/dashboard-utils';
import type { LocationMatch } from '@/lib/weather-types';
import type { ResolvedLocation } from '@/hooks/use-location';

export interface DashboardHeaderProps {
  t: ThemeTokens;
  dark: boolean;
  units: TemperatureUnit;
  onUnitsChange: (units: TemperatureUnit) => void;
  theme: 'light' | 'dark';
  onThemeChange: (theme: 'light' | 'dark') => void;
  location: ResolvedLocation | null;
  locationLoading: boolean;
  locationError: string | null;
  locating: boolean;
  onSelectLocation: (match: LocationMatch) => void;
  onSubmitCity: (city: string) => void;
  onUseMyLocation: () => void;
}

export default function DashboardHeader({
  t,
  dark,
  units,
  onUnitsChange,
  theme,
  onThemeChange,
  location,
  locationLoading,
  locationError,
  locating,
  onSelectLocation,
  onSubmitCity,
  onUseMyLocation,
}: DashboardHeaderProps) {
  const hasError = !!locationError && !location;
  const placeholder = hasError
    ? 'Location lookup failed — enter a city'
    : location?.city
      ? `${location.city} — or enter a city`
      : location
        ? 'Current location — or enter a city'
        : 'Resolving location… or enter a city';

  const toggleButton = (active: boolean, mono: boolean): React.CSSProperties => ({
    border: 'none',
    cursor: 'pointer',
    fontFamily: mono ? 'var(--font-jetbrains-mono), JetBrains Mono, monospace' : undefined,
    fontSize: 12,
    fontWeight: 600,
    padding: mono ? '7px 11px' : '7px 12px',
    borderRadius: 9,
    background: active ? (dark ? 'oklch(0.45 0.14 258)' : 'oklch(0.98 0.01 260)') : 'transparent',
    color: active ? (dark ? 'oklch(0.98 0.01 265)' : 'oklch(0.28 0.06 265)') : t.text3,
    boxShadow: active
      ? dark
        ? '0 0 14px oklch(0.55 0.18 258 / 0.7)'
        : '0 1px 4px oklch(0.5 0.05 265 / 0.2)'
      : 'none',
    transition: 'background 0.18s, color 0.18s, box-shadow 0.18s',
  });

  const groupStyle: React.CSSProperties = {
    display: 'flex',
    background: t.glass,
    border: `1px solid ${t.border}`,
    borderRadius: 12,
    padding: 3,
    gap: 2,
  };

  return (
    <header className="wf-header">
      <div className="wf-brand">
        <Image
          src="/icon.png"
          alt="Weather Fusion"
          width={48}
          height={48}
          priority
          style={{ borderRadius: '50%', boxShadow: '0 0 22px oklch(0.6 0.16 250 / 0.5)', flexShrink: 0 }}
        />
        <div>
          <div className="wf-brand-title-row">
            <div style={{ fontWeight: 700, fontSize: 19, letterSpacing: '-0.02em' }}>Weather Fusion</div>
            <div
              style={{
                fontFamily: 'var(--font-jetbrains-mono), JetBrains Mono, monospace',
                fontSize: 10.5,
                letterSpacing: '0.14em',
                textTransform: 'uppercase',
                color: t.text3,
                border: `1px solid ${t.border}`,
                borderRadius: 20,
                padding: '4px 11px',
              }}
            >
              Weather Intelligence
            </div>
          </div>
          <div style={{ fontSize: 13, color: t.text3, marginTop: 3 }}>
            Consensus from multiple providers, explained by AI
          </div>
        </div>
      </div>

      <div className="wf-controls">
        <div className="wf-location-control">
          <LocationAutocomplete
            t={t}
            dark={dark}
            hasError={hasError}
            loading={locationLoading || locating}
            minWidth={0}
            placeholder={placeholder}
            onSelect={onSelectLocation}
            onSubmitFreeText={onSubmitCity}
          />
          <button
            type="button"
            onClick={onUseMyLocation}
            disabled={locating}
            className="wf-locate-button"
            aria-label="Use my current location"
            title="Use my current location"
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 7,
              background: t.glass,
              border: `1px solid ${t.border}`,
              borderRadius: 12,
              padding: '9px 11px',
              color: t.text2,
              fontSize: 12.5,
              fontWeight: 600,
              cursor: locating ? 'wait' : 'pointer',
              whiteSpace: 'nowrap',
              flexShrink: 0,
            }}
          >
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <circle cx="12" cy="12" r="3" />
              <path d="M12 2v3M12 19v3M2 12h3M19 12h3" />
            </svg>
            <span className="wf-locate-label">{locating ? 'Locating…' : 'Locate me'}</span>
          </button>
        </div>

        <div role="group" aria-label="Temperature units" style={groupStyle}>
          <button type="button" aria-pressed={units === 'C'} onClick={() => onUnitsChange('C')} style={toggleButton(units === 'C', true)}>
            °C
          </button>
          <button type="button" aria-pressed={units === 'F'} onClick={() => onUnitsChange('F')} style={toggleButton(units === 'F', true)}>
            °F
          </button>
        </div>
        <div role="group" aria-label="Color theme" style={groupStyle}>
          <button type="button" aria-pressed={theme === 'light'} onClick={() => onThemeChange('light')} style={toggleButton(theme === 'light', false)}>
            Light
          </button>
          <button type="button" aria-pressed={theme === 'dark'} onClick={() => onThemeChange('dark')} style={toggleButton(theme === 'dark', false)}>
            Dark
          </button>
        </div>
      </div>
    </header>
  );
}
