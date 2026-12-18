'use client';

import { useEffect, useMemo, useState } from 'react';
import { useLocation } from '@/hooks/use-location';
import { useWeatherStream } from '@/hooks/use-weather-stream';
import { useForecastStream } from '@/hooks/use-forecast-stream';
import { Toast } from '@/components/toast';
import DesignSwitchLink from '@/components/design-switch-link';
import NewLookHeader from './new-look-header';
import NewLookHero from './new-look-hero';
import NewLookAiPanel from './new-look-ai-panel';
import NewLookHourly from './new-look-hourly';
import NewLookDaily from './new-look-daily';
import NewLookProviders from './new-look-providers';
import type {
  NlDailyItem,
  NlHeroMetric,
  NlHourlyItem,
  NlProviderRow,
  NlSignal,
} from './types';
import { CONDITION_ICON, chipMetaFor, rainColorFor, themeTokens, weatherIconFor } from '../dashboard-theme';
import {
  capitalize,
  confidenceFor,
  formatDayLabel,
  formatLocalTime,
  formatPressure,
  formatSpread,
  formatTempDeg,
  formatWind,
  mean,
  providerColor,
  providerLabel,
  providerSortIndex,
  stddev,
  toTempValue,
  type TemperatureUnit,
} from '@/lib/dashboard-utils';
import { conditionLabel, heroAccentFor, positionPercent } from '@/lib/new-look-utils';
import type { DailyProviderEvent, ProviderEvent, WeatherObservation } from '@/lib/weather-types';

const THEME_KEY = 'weather-fusion:theme';
const UNITS_KEY = 'weather-fusion:units';

const ATTRIBUTIONS = [
  { label: 'Open-Meteo', href: 'https://open-meteo.com/' },
  { label: 'MET Norway', href: 'https://www.met.no/en' },
  { label: 'OpenWeather', href: 'https://openweathermap.org/' },
  { label: 'WeatherAPI', href: 'https://www.weatherapi.com/' },
  { label: 'Visual Crossing', href: 'https://www.visualcrossing.com/' },
  { label: 'Tomorrow.io', href: 'https://www.tomorrow.io/' },
  { label: 'Weatherbit', href: 'https://www.weatherbit.io/' },
];

export default function NewLookDashboard() {
  const { location, loading: locationLoading, locating, error: locationError, setManualLocation, useMyLocation } = useLocation();

  const [units, setUnits] = useState<TemperatureUnit>('C');
  const [theme, setTheme] = useState<'light' | 'dark'>('light');
  const [prefsLoaded, setPrefsLoaded] = useState(false);
  const [refreshKey, setRefreshKey] = useState(0);
  const [providersOpen, setProvidersOpen] = useState(false);
  const [dismissedRateLimitKey, setDismissedRateLimitKey] = useState<string | null>(null);
  const [dismissedToastKey, setDismissedToastKey] = useState<string | null>(null);
  const [dismissedLocationError, setDismissedLocationError] = useState<string | null>(null);

  useEffect(() => {
    let savedTheme: string | null = null;
    let savedUnits: string | null = null;
    try {
      savedTheme = window.localStorage.getItem(THEME_KEY);
      savedUnits = window.localStorage.getItem(UNITS_KEY);
    } catch {
      // ignore
    }
    const systemDark =
      typeof window.matchMedia === 'function' && window.matchMedia('(prefers-color-scheme: dark)').matches;
    queueMicrotask(() => {
      if (savedTheme === 'light' || savedTheme === 'dark') setTheme(savedTheme);
      else if (systemDark) setTheme('dark');
      if (savedUnits === 'C' || savedUnits === 'F') setUnits(savedUnits);
      setPrefsLoaded(true);
    });
  }, []);

  useEffect(() => {
    if (!prefsLoaded) return;
    try {
      window.localStorage.setItem(THEME_KEY, theme);
    } catch {
      // ignore
    }
  }, [theme, prefsLoaded]);

  useEffect(() => {
    if (!prefsLoaded) return;
    try {
      window.localStorage.setItem(UNITS_KEY, units);
    } catch {
      // ignore
    }
  }, [units, prefsLoaded]);

  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 15000);
    return () => clearInterval(id);
  }, []);

  const streamParams = useMemo(
    () =>
      location
        ? location.lat != null && location.lon != null
          ? { city: location.city || undefined, lat: location.lat, lon: location.lon, units: 'metric' as const }
          : { city: location.city, units: 'metric' as const }
        : null,
    [location],
  );
  const forecastParams = useMemo(() => (streamParams ? { ...streamParams, days: 5 } : null), [streamParams]);

  const stream = useWeatherStream(streamParams, refreshKey);
  const forecast = useForecastStream(forecastParams, refreshKey);

  const dark = theme === 'dark';
  const t = themeTokens(dark);
  const refresh = () => setRefreshKey((k) => k + 1);

  const locationKey = location ? `${location.city}|${location.lat ?? ''}|${location.lon ?? ''}` : '';
  const rateLimited = stream.rateLimited || forecast.rateLimited;
  const rateLimitKey = rateLimited && locationKey ? locationKey : null;
  const showRateLimitNotice = rateLimitKey != null && dismissedRateLimitKey !== rateLimitKey;
  const showRateLimitToast = rateLimitKey != null && dismissedToastKey !== rateLimitKey;
  const retryAfterSeconds = Math.max(stream.retryAfterSeconds ?? 0, forecast.retryAfterSeconds ?? 0);
  const retryWaitText =
    retryAfterSeconds >= 3500
      ? 'about an hour'
      : retryAfterSeconds > 0
        ? `about ${Math.max(1, Math.ceil(retryAfterSeconds / 60))} minute${Math.ceil(retryAfterSeconds / 60) === 1 ? '' : 's'}`
        : 'a little while';

  const dailyByProvider = new Map<string, DailyProviderEvent>();
  for (const ev of forecast.dailyEvents) {
    if (ev.status === 'ok' && ev.data) dailyByProvider.set(ev.provider, ev);
  }

  const okEvents = stream.providerEvents.filter(
    (ev): ev is ProviderEvent & { data: WeatherObservation } => ev.status === 'ok' && ev.data != null,
  );

  const rawRows = okEvents.map((ev) => {
    const data = ev.data;
    const daily = dailyByProvider.get(ev.provider)?.data;
    const today = daily?.days[0];
    let rainPct: number | null = null;
    let rainBinary = !!data.precip_prob_is_binary;
    if (today && typeof today.precip_prob === 'number') {
      rainPct = Math.round(today.precip_prob * 100);
      rainBinary = rainBinary || !!daily?.precip_prob_is_binary;
    } else if (data.precip_prob != null) {
      rainPct = Math.round(data.precip_prob * 100);
    }
    return {
      name: ev.provider,
      label: providerLabel(ev.provider),
      color: providerColor(ev.provider),
      tempC: data.temperature,
      feelsC: data.feels_like,
      condition: conditionLabel(data.description || data.condition, data.condition),
      humidity: data.humidity,
      cloudPct: data.cloud_cover != null ? Math.round(data.cloud_cover) : null,
      gust: data.wind_gust ?? null,
      rainPct,
      rainBinary,
    };
  });

  const tempValues = rawRows.map((r) => r.tempC);
  const tempStd = tempValues.length >= 2 ? stddev(tempValues) : 0;
  const tempSpreadC = tempValues.length >= 2 ? Math.max(...tempValues) - Math.min(...tempValues) : 0;
  const tempMin = tempValues.length > 0 ? Math.min(...tempValues) : 0;
  const tempMax = tempValues.length > 0 ? Math.max(...tempValues) : 0;

  const gradedRain = rawRows.filter((r) => r.rainPct != null && !r.rainBinary);
  const rainValues = gradedRain.map((r) => r.rainPct as number);
  const rainMean = rainValues.length > 0 ? mean(rainValues) : 0;
  const rainStd = rainValues.length >= 2 ? stddev(rainValues) : 0;
  const outlierColor = dark ? 'oklch(0.78 0.16 28)' : 'oklch(0.54 0.16 28)';

  const providerRows: NlProviderRow[] = [...rawRows]
    .sort((a, b) => {
      const diff = providerSortIndex(a.name) - providerSortIndex(b.name);
      return diff !== 0 ? diff : a.name.localeCompare(b.name);
    })
    .map((r) => ({
      name: r.name,
      label: r.label,
      color: r.color,
      condition: r.condition,
      tempDisplay: formatTempDeg(r.tempC, units),
      feelsDisplay: formatTempDeg(r.feelsC, units),
      humidity: r.humidity,
      cloudPct: r.cloudPct,
      gustDisplay: r.gust != null ? formatWind(r.gust, units) : '—',
      rainPct: r.rainPct,
      rainBinary: r.rainBinary,
      rainOutlierColor:
        r.rainPct != null && !r.rainBinary && Math.abs(r.rainPct - rainMean) > 25 ? outlierColor : t.text2,
      tempPos: positionPercent(r.tempC, tempMin, tempMax),
    }));

  const tempConfidence = confidenceFor(tempStd, 0.8, 1.5, dark, tempValues.length);
  const rainConfidence = confidenceFor(rainStd, 12, 22, dark, rainValues.length);
  const tempDetail =
    tempValues.length >= 2 ? `${formatSpread(tempSpreadC, units, 1)} spread` : tempValues.length === 1 ? 'one provider' : '—';
  const rainDetail = rainValues.length > 0 ? `${Math.min(...rainValues)}–${Math.max(...rainValues)}%` : '—';
  // While providers are still arriving, show a neutral Pending state instead
  // of a prematurely "Single source" agreement card.
  const heroTempConfidence = stream.consensus ? tempConfidence : confidenceFor(0, 0.8, 1.5, dark, 0);
  const heroRainConfidence = stream.consensus ? rainConfidence : confidenceFor(0, 12, 22, dark, 0);
  const heroTempDetail = stream.consensus ? tempDetail : '—';
  const heroRainDetail = stream.consensus ? rainDetail : '—';

  const forecastLoading = locationLoading || (!!location && forecast.status !== 'done' && forecast.status !== 'error');
  const rainNote =
    rainValues.length === 0
      ? forecastLoading
        ? 'Waiting for daily rain forecasts…'
        : 'No rain probability data'
      : rainConfidence.label === 'Low'
        ? 'Wide disagreement on rain today'
        : rainConfidence.label === 'Single source'
          ? 'Only one provider reports rain probability'
          : rainConfidence.label === 'Pending'
            ? 'Waiting for daily rain forecasts…'
            : 'Providers broadly agree on rain today';

  const streamFailed = stream.status === 'error' && !stream.rateLimited;
  const providersSettled = !location
    ? !locationLoading
    : !!stream.consensus || stream.status === 'done' || stream.status === 'error';
  const sortedChips = [...stream.providerEvents].sort((a, b) => {
    const diff = providerSortIndex(a.provider) - providerSortIndex(b.provider);
    return diff !== 0 ? diff : a.provider.localeCompare(b.provider);
  });
  const okChipCount = stream.providerEvents.filter((ev) => ev.status === 'ok').length;
  const failedChipCount = stream.providerEvents.length - okChipCount;
  const providersLoading =
    providerRows.length === 0 &&
    !streamFailed &&
    !!location &&
    (locationLoading || ['idle', 'connecting', 'streaming'].includes(stream.status));

  const consensus = stream.consensus;
  const hasConsensus = consensus != null;
  const unitSymbol = units === 'F' ? '°F' : '°C';
  const consensusTempDisplay = consensus ? String(toTempValue(consensus.temperature, units)) : '—';
  const timezone = consensus?.location.timezone;
  const localTime = formatLocalTime(now, timezone);
  const updatedTime = consensus ? formatLocalTime(new Date(consensus.generated_at), timezone) : null;

  const conditionLine = consensus
    ? capitalize(consensus.condition)
    : streamFailed
      ? 'Conditions unavailable.'
      : stream.rateLimited
        ? 'Request limit reached — retry shortly.'
        : 'Gathering conditions…';
  const iconSet = CONDITION_ICON[consensus?.condition ?? 'unknown'];
  const ConditionIcon = (consensus?.is_day ?? true) ? iconSet.day : iconSet.night;
  const accent = heroAccentFor(consensus?.condition ?? 'unknown', consensus?.is_day ?? true);

  const consensusCity = consensus?.location.city?.trim() ?? '';
  const consensusCountry = consensus?.location.country?.trim() ?? '';
  const locationName = consensusCity
    ? consensusCountry
      ? `${consensusCity}, ${consensusCountry}`
      : consensusCity
    : location?.city
      ? location.city
      : location
        ? 'Current location'
        : locationLoading
          ? 'Resolving location…'
          : 'Location needed';

  const heroMetrics: NlHeroMetric[] = [
    {
      label: 'Feels like',
      value: consensus ? formatTempDeg(consensus.feels_like, units) : '—',
      muted: !consensus,
    },
    {
      label: 'Humidity',
      value: consensus ? `${Math.round(consensus.humidity)}%` : '—',
      muted: !consensus,
    },
    {
      label: 'Wind',
      value: consensus ? formatWind(consensus.wind_speed, units) : '—',
      sub: consensus?.wind_gust != null ? `gusts ${formatWind(consensus.wind_gust, units)}` : undefined,
      muted: !consensus,
    },
    {
      label: 'Precip chance',
      value: consensus?.precip_prob != null ? `${Math.round(consensus.precip_prob * 100)}%` : '—',
      muted: consensus?.precip_prob == null,
    },
    {
      label: 'Cloud cover',
      value: consensus?.cloud_cover != null ? `${Math.round(consensus.cloud_cover)}%` : '—',
      muted: consensus?.cloud_cover == null,
    },
    {
      label: 'Pressure',
      value: consensus?.pressure != null ? formatPressure(consensus.pressure, units) : '—',
      muted: consensus?.pressure == null,
    },
    {
      label: 'Dew point',
      value: consensus?.dew_point != null ? formatTempDeg(consensus.dew_point, units) : '—',
      muted: consensus?.dew_point == null,
    },
    {
      label: 'UV index',
      value: consensus?.uv_index != null ? consensus.uv_index.toFixed(1).replace(/\.0$/, '') : '—',
      muted: consensus?.uv_index == null,
    },
  ];

  const signals: NlSignal[] = [];
  if (consensus) {
    signals.push({ label: 'Temp agreement', value: `${tempConfidence.label} · ${tempDetail}` });
    signals.push({
      label: 'Precipitation',
      value: consensus.precip_prob != null ? `${Math.round(consensus.precip_prob * 100)}% consensus chance` : 'Not reported',
    });
    signals.push({ label: 'Coverage', value: `${okEvents.length} of ${stream.providerEvents.length} providers` });
    if (rawRows.length >= 2) {
      const sortedByTemp = [...rawRows].sort((a, b) => a.tempC - b.tempC);
      const coolest = sortedByTemp[0];
      const warmest = sortedByTemp[sortedByTemp.length - 1];
      signals.push({
        label: 'Provider range',
        value: `${coolest.label} ${formatTempDeg(coolest.tempC, units)} → ${warmest.label} ${formatTempDeg(warmest.tempC, units)}`,
      });
    }
  }

  const summaryText =
    stream.summary ??
    (stream.status === 'error'
      ? stream.rateLimited
        ? 'Retry after the rate limit window to load an interpretation.'
        : 'Unable to load weather data.'
      : stream.summaryError
        ? 'AI interpretation unavailable for this reading.'
        : hasConsensus
          ? 'Generating AI interpretation…'
          : 'Gathering provider data…');
  const aiLoading = !stream.summary && stream.status !== 'error' && !stream.summaryError;
  const refreshing = ['connecting', 'streaming'].includes(stream.status) || ['connecting', 'streaming'].includes(forecast.status);

  const hourlyItems: NlHourlyItem[] = (forecast.hourly ?? []).slice(0, 24).map((h, i) => ({
    key: `${h.time}-${i}`,
    timeIso: h.time,
    tempC: h.temperature,
    spreadC: h.temp_max - h.temp_min,
    rain: Math.round(h.precip_prob * 100),
    condition: h.condition,
    description: '',
  }));

  const dailyRaw = (forecast.daily ?? []).slice(0, 5);
  const dailyMin = dailyRaw.length > 0 ? Math.min(...dailyRaw.map((d) => d.temp_min)) : 0;
  const dailyMax = dailyRaw.length > 0 ? Math.max(...dailyRaw.map((d) => d.temp_max)) : 1;
  const dailyItems: NlDailyItem[] = dailyRaw.map((d, i) => {
    const rain = Math.round(d.precip_prob * 100);
    const dayLabel = formatDayLabel(d.date, timezone, now);
    return {
      key: `${d.date}-${i}`,
      dayLabel,
      isToday: dayLabel === 'Today',
      highDisplay: formatTempDeg(d.temp_max, units),
      lowDisplay: formatTempDeg(d.temp_min, units),
      rain,
      condition: conditionLabel(d.description || d.condition, d.condition),
      icon: weatherIconFor(d.condition, true),
      rainColor: rainColorFor(rain, dark),
      spreadDisplay: d.temp_spread > 0 ? formatSpread(d.temp_spread, units, 0) : null,
      lowPos: positionPercent(d.temp_min, dailyMin, dailyMax),
      highPos: positionPercent(d.temp_max, dailyMin, dailyMax),
    };
  });

  const noLocationMessage =
    locationError && !location ? 'Enter a city above to load the forecast.' : !location && !locationLoading ? 'Waiting for a location.' : null;
  const hourlyError = forecast.hourlyError ?? (forecast.status === 'error' ? forecast.error : null) ?? noLocationMessage;
  const dailyError = forecast.dailyError ?? (forecast.status === 'error' ? forecast.error : null) ?? noLocationMessage;

  const providerSummary = providersLoading
    ? 'Checking providers…'
    : !providersSettled
      ? `Gathering providers · ${stream.providerEvents.length} responded`
      : streamFailed && stream.providerEvents.length === 0
        ? 'Unable to load providers'
        : failedChipCount > 0
          ? `${okChipCount}/${stream.providerEvents.length} providers live · ${failedChipCount} failed`
          : `${okChipCount}/${stream.providerEvents.length} providers live`;
  const providerTone =
    streamFailed && stream.providerEvents.length === 0
      ? 'error'
      : failedChipCount > 0
        ? 'warn'
        : 'ok';

  const noticeStyle = (tone: 'error' | 'warn') => {
    const palette =
      tone === 'error'
        ? {
            background: dark ? 'oklch(0.28 0.08 25)' : 'oklch(0.97 0.035 30)',
            borderColor: dark ? 'oklch(0.5 0.13 25)' : 'oklch(0.85 0.08 30)',
            color: dark ? 'oklch(0.92 0.05 30)' : 'oklch(0.38 0.13 28)',
          }
        : {
            background: dark ? 'oklch(0.28 0.06 75)' : 'oklch(0.97 0.05 85)',
            borderColor: dark ? 'oklch(0.5 0.13 70)' : 'oklch(0.8 0.13 75)',
            color: dark ? 'oklch(0.92 0.05 85)' : 'oklch(0.38 0.09 70)',
          };
    return palette;
  };

  return (
    <div
      className="nl-page"
      style={{
        background: t.bg,
        color: t.text,
        transition: 'background 0.25s, color 0.25s',
      }}
    >
      <div aria-hidden="true" className="nl-ambient" style={{ background: t.ambient }} />

      <div className="nl-shell">
        <NewLookHeader
          t={t}
          dark={dark}
          units={units}
          onUnitsChange={setUnits}
          theme={theme}
          onThemeChange={setTheme}
          location={location}
          locationLoading={locationLoading}
          locationError={locationError}
          locating={locating}
          onSelectLocation={(match) => setManualLocation(match.name, { lat: match.lat, lon: match.lon })}
          onSubmitCity={(text) => setManualLocation(text)}
          onUseMyLocation={useMyLocation}
        />

        {locationError && dismissedLocationError !== locationError && (
          <div role="status" className="nl-notice" style={noticeStyle('warn')}>
            <span aria-hidden="true">⚠️</span>
            <span>{locationError}</span>
            <button type="button" onClick={() => setDismissedLocationError(locationError)} aria-label="Dismiss">
              ✕
            </button>
          </div>
        )}

        {streamFailed && (
          <div role="alert" className="nl-notice" style={noticeStyle('error')}>
            <span aria-hidden="true">⚠️</span>
            <span>{stream.error ?? 'Unable to load weather data.'}</span>
            <button type="button" className="nl-notice-action" onClick={refresh}>
              Retry
            </button>
          </div>
        )}

        {showRateLimitNotice && rateLimitKey && (
          <div role="status" className="nl-notice" style={noticeStyle('warn')}>
            <span aria-hidden="true">⚠️</span>
            <span>
              Free-tier weather services limit how many new locations can be checked per hour. Re-checking the same
              location is free. Try again in {retryWaitText}, or pick a previously checked location.
            </span>
            <button type="button" onClick={() => setDismissedRateLimitKey(rateLimitKey)} aria-label="Dismiss">
              ✕
            </button>
          </div>
        )}

        <div className="nl-provider-strip" style={{ background: t.glass, borderColor: t.border }}>
          <button
            type="button"
            className="nl-provider-summary"
            onClick={() => setProvidersOpen((o) => !o)}
            aria-expanded={providersOpen}
            aria-controls="nl-provider-chips"
          >
            <span
              aria-hidden="true"
              className={`nl-status-dot nl-status-dot-${providerTone}`}
              style={{ animation: !providersSettled ? 'nl-pulse 1.1s ease-in-out infinite' : 'none' }}
            />
            <span style={{ color: providerTone === 'error' ? (dark ? 'oklch(0.8 0.15 25)' : 'oklch(0.5 0.17 25)') : t.text2 }}>
              {providerSummary}
            </span>
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              style={{ color: t.text3, transform: providersOpen ? 'rotate(180deg)' : 'none', transition: 'transform 0.2s' }}
            >
              <path d="m6 9 6 6 6-6" />
            </svg>
          </button>
          {providersOpen && (
            <div id="nl-provider-chips" className="nl-provider-chips">
              {sortedChips.map((ev) => {
                const meta = chipMetaFor(ev.status, dark);
                return (
                  <span
                    key={ev.provider}
                    className="nl-chip"
                    style={{ background: meta.chipBg, borderColor: meta.chipBorder }}
                  >
                    <span aria-hidden="true" style={{ background: meta.dotColor, boxShadow: meta.dotGlow }} />
                    <span style={{ color: t.text2 }}>{providerLabel(ev.provider)}</span>
                    <span style={{ color: meta.labelColor }}>{meta.label}</span>
                  </span>
                );
              })}
            </div>
          )}
        </div>

        <div className="nl-main-grid">
          <NewLookHero
            t={t}
            locationName={locationName}
            localTime={localTime}
            updatedTime={updatedTime}
            confidencePercent={consensus?.confidence ?? null}
            tempDisplay={consensusTempDisplay}
            unitSymbol={unitSymbol}
            conditionIcon={ConditionIcon}
            hasData={hasConsensus}
            loading={locationLoading || ['idle', 'connecting', 'streaming'].includes(stream.status)}
            conditionLine={conditionLine}
            accent={accent}
            metrics={heroMetrics}
            tempConfidence={heroTempConfidence}
            tempDetail={heroTempDetail}
            rainConfidence={heroRainConfidence}
            rainDetail={heroRainDetail}
            refreshing={refreshing}
            onRefresh={refresh}
          />
          <NewLookAiPanel
            t={t}
            dark={dark}
            summary={summaryText}
            fallback={stream.summaryFallback}
            loading={aiLoading}
            signals={signals}
          />
        </div>

        <NewLookHourly
          t={t}
          dark={dark}
          timezone={timezone}
          units={units}
          items={hourlyItems}
          loading={forecastLoading}
          error={hourlyError}
        />
        <NewLookDaily t={t} items={dailyItems} loading={forecastLoading} error={dailyError} />
        <NewLookProviders t={t} rows={providerRows} note={rainNote} loading={providersLoading} />

        <footer className="nl-footer" style={{ color: t.text3 }}>
          <div>
            Weather data from{' '}
            {ATTRIBUTIONS.map((p, i) => (
              <span key={p.label}>
                <a href={p.href} target="_blank" rel="noreferrer">
                  {p.label}
                </a>
                {i < ATTRIBUTIONS.length - 1 ? ', ' : '.'}
              </span>
            ))}
          </div>
          <div>
            Location comes from your saved choice, the URL, approximate IP lookup (ipwho.is), or GPS only when you click
            Locate. Consensus data is informational and is not a substitute for official weather warnings.
          </div>
          <div className="nl-footer-links">
            <DesignSwitchLink href="/">← Back to current design</DesignSwitchLink>
            <span>© {new Date().getFullYear()} Amirhosein Arabhaji</span>
          </div>
        </footer>
      </div>

      {showRateLimitToast && rateLimitKey && (
        <Toast
          key={rateLimitKey}
          dark={dark}
          message={`Location limit reached — try again in ${retryWaitText}.`}
          onDone={() => setDismissedToastKey(rateLimitKey)}
        />
      )}
    </div>
  );
}
