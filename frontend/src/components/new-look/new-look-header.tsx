'use client';

import { useRef, useState } from 'react';
import Image from 'next/image';
import LocationAutocomplete from '../location-autocomplete';
import DesignSwitchLink from '../design-switch-link';
import type { ThemeTokens } from '../dashboard-theme';
import type { TemperatureUnit } from '@/lib/dashboard-utils';
import type { LocationMatch } from '@/lib/weather-types';
import type { ResolvedLocation } from '@/hooks/use-location';

export interface NewLookHeaderProps {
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

export default function NewLookHeader({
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
}: NewLookHeaderProps) {
  const [copied, setCopied] = useState(false);
  const copyTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const hasError = !!locationError && !location;
  const placeholder = hasError
    ? 'Location lookup failed — enter a city'
    : location?.city
      ? `${location.city} — search city`
      : location
        ? 'Current location — search city'
        : 'Resolving location… search city';

  const copyLink = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setCopied(true);
      if (copyTimer.current) clearTimeout(copyTimer.current);
      copyTimer.current = setTimeout(() => setCopied(false), 1800);
    } catch {
      // clipboard unavailable — ignore
    }
  };

  return (
    <header className="nl-header">
      <div className="nl-brand">
        <Image
          src="/icon.png"
          alt="Weather Fusion"
          width={44}
          height={44}
          priority
          style={{ borderRadius: '50%', boxShadow: '0 0 20px oklch(0.6 0.16 250 / 0.45)', flexShrink: 0 }}
        />
        <div className="nl-brand-text">
          <div className="nl-brand-line">
            <span className="nl-brand-name">Weather Fusion</span>
            <span className="nl-preview-badge">New look</span>
          </div>
          <div className="nl-tagline">Multi-provider consensus, explained clearly</div>
        </div>
      </div>

      <div className="nl-controls">
        <div className="nl-search-group">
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
            className="nl-icon-btn"
            onClick={onUseMyLocation}
            disabled={locating}
            aria-label="Use my current location"
            title="Use my current location"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <circle cx="12" cy="12" r="3" />
              <path d="M12 2v3M12 19v3M2 12h3M19 12h3" />
            </svg>
          </button>
        </div>

        <div className="nl-segmented" role="group" aria-label="Temperature units" style={{ background: t.glass, borderColor: t.border }}>
          <button
            type="button"
            aria-pressed={units === 'C'}
            onClick={() => onUnitsChange('C')}
            className={units === 'C' ? 'is-active' : undefined}
            style={units === 'C' ? { background: dark ? 'oklch(0.45 0.14 258)' : 'oklch(0.28 0.06 265)', color: dark ? 'white' : 'white' } : { color: t.text3 }}
          >
            °C
          </button>
          <button
            type="button"
            aria-pressed={units === 'F'}
            onClick={() => onUnitsChange('F')}
            className={units === 'F' ? 'is-active' : undefined}
            style={units === 'F' ? { background: dark ? 'oklch(0.45 0.14 258)' : 'oklch(0.28 0.06 265)', color: dark ? 'white' : 'white' } : { color: t.text3 }}
          >
            °F
          </button>
        </div>

        <button
          type="button"
          className="nl-icon-btn"
          onClick={() => onThemeChange(theme === 'dark' ? 'light' : 'dark')}
          aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
          title={theme === 'dark' ? 'Light theme' : 'Dark theme'}
          style={{ background: t.glass, borderColor: t.border, color: t.text2 }}
        >
          {theme === 'dark' ? (
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <circle cx="12" cy="12" r="4" />
              <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
            </svg>
          ) : (
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
            </svg>
          )}
        </button>

        <button
          type="button"
          className="nl-icon-btn"
          onClick={() => void copyLink()}
          aria-label="Copy link to this forecast"
          title={copied ? 'Link copied' : 'Copy link'}
          style={{ background: t.glass, borderColor: t.border, color: copied ? 'oklch(0.6 0.15 150)' : t.text2 }}
        >
          {copied ? (
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M20 6 9 17l-5-5" />
            </svg>
          ) : (
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.5 1.5" />
              <path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.5-1.5" />
            </svg>
          )}
        </button>

        <DesignSwitchLink href="/" className="nl-switch-link" style={{ color: t.text2, borderColor: t.border, background: t.glass }}>
          Current design
        </DesignSwitchLink>
      </div>
    </header>
  );
}
