'use client';

import { useEffect, useMemo, useState } from 'react';
import { useLocation } from '@/hooks/use-location';
import { useWeatherStream } from '@/hooks/use-weather-stream';
import { useForecastStream } from '@/hooks/use-forecast-stream';
import { Toast } from '@/components/toast';
import DashboardHeader from '@/components/dashboard/header';
import ProviderRail from '@/components/dashboard/provider-rail';
import ConsensusHero from '@/components/dashboard/consensus-hero';
import AiPanel from '@/components/dashboard/ai-panel';
import HourlyOutlook from '@/components/dashboard/hourly-outlook';
import DailyForecast from '@/components/dashboard/daily-forecast';
import ProviderSignals from '@/components/dashboard/provider-signals';
import Notice from '@/components/dashboard/notice';
import DesignSwitchLink from '@/components/design-switch-link';
import type { DailyPoint, HeroMetric, HourlyPoint, ProviderRow } from '@/components/dashboard/types';
import { CONDITION_ICON, rainColorFor, gradFor, glowFor, themeTokens, weatherIconFor } from '@/components/dashboard-theme';
import {
  capitalize,
  confidenceFor,
  formatDayLabel,
  formatHourLabel,
  formatLocalTime,
  formatPressure,
  formatSpread,
  formatTemp,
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
import type { DailyProviderEvent, ProviderEvent, WeatherObservation } from '@/lib/weather-types';

const THEME_KEY = 'weather-fusion:theme';
const UNITS_KEY = 'weather-fusion:units';

const DATA_ATTRIBUTIONS = [
  { label: 'Open-Meteo', href: 'https://open-meteo.com/' },
  { label: 'MET Norway', href: 'https://www.met.no/en' },
  { label: 'OpenWeather', href: 'https://openweathermap.org/' },
  { label: 'WeatherAPI', href: 'https://www.weatherapi.com/' },
  { label: 'Visual Crossing', href: 'https://www.visualcrossing.com/' },
  { label: 'Tomorrow.io', href: 'https://www.tomorrow.io/' },
  { label: 'Weatherbit', href: 'https://www.weatherbit.io/' },
];

export default function WeatherDashboard() {
  const { location, loading: locationLoading, locating, error: locationError, setManualLocation, useMyLocation } = useLocation();

  const [units, setUnits] = useState<TemperatureUnit>('C');
  const [theme, setTheme] = useState<'light' | 'dark'>('light');
  const [prefsLoaded, setPrefsLoaded] = useState(false);
  const [refreshKey, setRefreshKey] = useState(0);
  const [dismissedRateLimitKey, setDismissedRateLimitKey] = useState<string | null>(null);
  const [dismissedToastKey, setDismissedToastKey] = useState<string | null>(null);
  const [dismissedLocationError, setDismissedLocationError] = useState<string | null>(null);

  // Read persisted preferences / system theme after mount to keep SSR and the
  // first client render identical.
  useEffect(() => {
    let savedTheme: string | null = null;
    let savedUnits: string | null = null;
    try {
      savedTheme = window.localStorage.getItem(THEME_KEY);
      savedUnits = window.localStorage.getItem(UNITS_KEY);
    } catch {
      // storage unavailable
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

  // Drives the local-time clock in the consensus panel. 15s is plenty for a
  // minute-precision display without re-rendering every second.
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
  const forecastParams = useMemo(
    () => (streamParams ? { ...streamParams, days: 5 } : null),
    [streamParams],
  );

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

  // Today's forecast per provider (rain probability source and binary flag).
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
      tempC: data.temperature,
      humidity: data.humidity,
      cloudPct: data.cloud_cover != null ? Math.round(data.cloud_cover) : null,
      rainPct,
      rainBinary,
    };
  });

  const tempValues = rawRows.map((r) => r.tempC);
  const tempStd = tempValues.length >= 2 ? stddev(tempValues) : 0;
  const tempSpreadC = tempValues.length >= 2 ? Math.max(...tempValues) - Math.min(...tempValues) : 0;

  const gradedRain = rawRows.filter((r) => r.rainPct != null && !r.rainBinary);
  const rainValues = gradedRain.map((r) => r.rainPct as number);
  const rainMean = rainValues.length > 0 ? mean(rainValues) : 0;
  const rainStd = rainValues.length >= 2 ? stddev(rainValues) : 0;
  const outlierColor = dark ? 'oklch(0.78 0.16 28)' : 'oklch(0.54 0.16 28)';

  const providerRows: ProviderRow[] = [...rawRows]
    .sort((a, b) => {
      const diff = providerSortIndex(a.name) - providerSortIndex(b.name);
      return diff !== 0 ? diff : a.name.localeCompare(b.name);
    })
    .map((r) => ({
      name: r.name,
      label: providerLabel(r.name),
      color: providerColor(r.name),
      tempDisplay: formatTemp(r.tempC, units),
      humidity: r.humidity,
      cloudPct: r.cloudPct,
      rainPct: r.rainPct,
      rainBinary: r.rainBinary,
      rainOutlierColor:
        r.rainPct != null && !r.rainBinary && Math.abs(r.rainPct - rainMean) > 25 ? outlierColor : t.text2,
    }));

  const tempConfidence = confidenceFor(tempStd, 0.8, 1.5, dark, tempValues.length);
  const rainConfidence = confidenceFor(rainStd, 12, 22, dark, rainValues.length);
  const tempDetail =
    tempValues.length >= 2 ? `${formatSpread(tempSpreadC, units, 1)} spread` : tempValues.length === 1 ? 'one provider' : '—';
  const rainDetail = rainValues.length > 0 ? `${Math.min(...rainValues)}–${Math.max(...rainValues)}%` : '—';

  const forecastLoading =
    locationLoading || (!!location && forecast.status !== 'done' && forecast.status !== 'error');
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
  const providersSettled = !location ? !locationLoading : !!stream.consensus || stream.status === 'done' || stream.status === 'error';
  const providerChips = stream.providerEvents.map((ev) => ({ provider: ev.provider, status: ev.status }));

  const hasConsensus = stream.consensus != null;
  const consensus = stream.consensus;
  const unitSymbol = units === 'F' ? '°F' : '°C';
  const consensusTempDisplay = consensus ? String(toTempValue(consensus.temperature, units)) : '—';
  const consensusFeelsDisplay = consensus ? formatTempDeg(consensus.feels_like, units) : '—';
  const consensusHumidityDisplay = consensus ? `${Math.round(consensus.humidity)}%` : '—';
  const consensusWindDisplay = consensus ? formatWind(consensus.wind_speed, units) : '—';
  const conditionLine = consensus
    ? `${capitalize(consensus.condition)} · feels like ${consensusFeelsDisplay}`
    : streamFailed
      ? 'Conditions unavailable.'
      : stream.rateLimited
        ? 'Request limit reached — retry shortly.'
        : 'Gathering conditions…';

  const heroMetrics: HeroMetric[] = [];
  if (consensus) {
    heroMetrics.push({ label: 'Humidity', value: consensusHumidityDisplay });
    heroMetrics.push({
      label: 'Wind',
      value: consensusWindDisplay,
      sub: consensus.wind_gust != null ? `gusts ${formatWind(consensus.wind_gust, units)}` : undefined,
    });
    if (consensus.precip_prob != null) {
      heroMetrics.push({ label: 'Precip chance', value: `${Math.round(consensus.precip_prob * 100)}%` });
    }
    if (consensus.cloud_cover != null) {
      heroMetrics.push({ label: 'Cloud cover', value: `${Math.round(consensus.cloud_cover)}%` });
    }
    if (consensus.pressure != null) {
      heroMetrics.push({ label: 'Pressure', value: formatPressure(consensus.pressure, units) });
    }
    if (consensus.dew_point != null) {
      heroMetrics.push({ label: 'Dew point', value: formatTempDeg(consensus.dew_point, units) });
    }
    if (consensus.uv_index != null) {
      heroMetrics.push({ label: 'UV index', value: consensus.uv_index.toFixed(1).replace(/\.0$/, '') });
    }
  }
  const iconSet = CONDITION_ICON[consensus?.condition ?? 'unknown'];
  const ConditionIcon = (consensus?.is_day ?? true) ? iconSet.day : iconSet.night;
  const timezone = consensus?.location.timezone;
  const localTime = formatLocalTime(now, timezone);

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

  const summaryLoading = hasConsensus && !stream.summary && stream.status !== 'error';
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

  const hourlyRaw = (forecast.hourly ?? []).slice(0, 24);
  const hGlobalHigh = hourlyRaw.length > 0 ? Math.max(...hourlyRaw.map((h) => h.temperature)) : 0;
  const hGlobalLow = hourlyRaw.length > 0 ? Math.min(...hourlyRaw.map((h) => h.temperature)) : 0;
  const hourlyRange = hGlobalHigh - hGlobalLow || 1;
  const hourlyPoints: HourlyPoint[] = hourlyRaw.map((h, i) => {
    const rain = Math.round(h.precip_prob * 100);
    return {
      key: `${h.time}-${i}`,
      hourLabel: formatHourLabel(h.time, timezone),
      tempDisplay: formatTempDeg(h.temperature, units),
      spreadDisplay: formatSpread(h.temp_max - h.temp_min, units, 0),
      rain,
      barHeight: `${Math.round(66 + ((h.temperature - hGlobalLow) / hourlyRange) * 128)}px`,
      rainColor: rainColorFor(rain, dark),
      gradient: gradFor(rain, dark),
      glow: glowFor(rain),
    };
  });

  const dailyPoints: DailyPoint[] = (forecast.daily ?? []).slice(0, 5).map((d, i) => {
    const rain = Math.round(d.precip_prob * 100);
    return {
      key: `${d.date}-${i}`,
      dayLabel: formatDayLabel(d.date, timezone, now),
      highDisplay: formatTempDeg(d.temp_max, units),
      lowDisplay: formatTempDeg(d.temp_min, units),
      rain,
      condition: d.description || d.condition,
      icon: weatherIconFor(d.condition, true),
      rainColor: rainColorFor(rain, dark),
      spreadDisplay: d.temp_spread > 0 ? formatSpread(d.temp_spread, units, 0) : null,
    };
  });

  const noLocationMessage =
    locationError && !location ? 'Enter a city above to load the forecast.' : !location && !locationLoading ? 'Waiting for a location.' : null;
  const hourlyError = forecast.hourlyError ?? (forecast.status === 'error' ? forecast.error : null) ?? noLocationMessage;
  const dailyError = forecast.dailyError ?? (forecast.status === 'error' ? forecast.error : null) ?? noLocationMessage;
  const providersLoading =
    providerRows.length === 0 &&
    !streamFailed &&
    (locationLoading || ['idle', 'connecting', 'streaming'].includes(stream.status)) &&
    !!location;
  const refreshing = ['connecting', 'streaming'].includes(stream.status) || ['connecting', 'streaming'].includes(forecast.status);

  return (
    <div
      className="wf-page"
      style={{
        background: t.bg,
        color: t.text,
        transition: 'background 0.3s, color 0.3s',
      }}
    >
      <div aria-hidden="true" style={{ position: 'absolute', top: 0, left: 0, right: 0, height: 620, pointerEvents: 'none', background: t.ambient }} />

      <div className="wf-shell">
        <DashboardHeader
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
          <Notice
            tone="warn"
            dark={dark}
            onDismiss={() => setDismissedLocationError(locationError)}
          >
            {locationError}
          </Notice>
        )}

        {streamFailed && (
          <Notice
            tone="error"
            dark={dark}
            action={
              <button type="button" className="wf-action-button" onClick={refresh} style={{ color: dark ? 'oklch(0.92 0.05 30)' : 'oklch(0.38 0.13 28)' }}>
                Retry
              </button>
            }
          >
            {stream.error ?? 'Unable to load weather data.'}
          </Notice>
        )}

        {showRateLimitNotice && rateLimitKey && (
          <Notice tone="warn" dark={dark} onDismiss={() => setDismissedRateLimitKey(rateLimitKey)}>
            Free-tier weather services limit how many new locations can be checked per hour. Re-checking the same
            location is free. Try again in {retryWaitText}, or pick a previously checked location.
          </Notice>
        )}

        <ProviderRail t={t} dark={dark} events={providerChips} settled={providersSettled} failedOverall={streamFailed} />

        <div className="wf-hero-grid">
          <ConsensusHero
            t={t}
            locationName={locationName}
            localTime={localTime}
            confidencePercent={consensus?.confidence ?? null}
            tempDisplay={consensusTempDisplay}
            unitSymbol={unitSymbol}
            conditionIcon={ConditionIcon}
            hasData={hasConsensus}
            loading={locationLoading || stream.status === 'connecting' || stream.status === 'streaming' || stream.status === 'idle'}
            conditionLine={conditionLine}
            metrics={heroMetrics}
            tempConfidence={tempConfidence}
            tempDetail={tempDetail}
            rainConfidence={rainConfidence}
            rainDetail={rainDetail}
            refreshing={refreshing}
            onRefresh={refresh}
          />
          <AiPanel t={t} dark={dark} summary={summaryText} fallback={stream.summaryFallback} loading={aiLoading || summaryLoading} />
        </div>

        <HourlyOutlook t={t} dark={dark} items={hourlyPoints} loading={forecastLoading} error={hourlyError} />
        <DailyForecast t={t} dark={dark} items={dailyPoints} loading={forecastLoading} error={dailyError} />
        <ProviderSignals t={t} rows={providerRows} note={rainNote} loading={providersLoading} />

        <footer className="wf-footer" style={{ color: t.text3 }}>
          <div>
            Weather data from{' '}
            {DATA_ATTRIBUTIONS.map((p, i) => (
              <span key={p.label}>
                <a href={p.href} target="_blank" rel="noreferrer">
                  {p.label}
                </a>
                {i < DATA_ATTRIBUTIONS.length - 1 ? ', ' : '.'}
              </span>
            ))}
          </div>
          <div>
            Location comes from your saved choice, the URL, approximate IP lookup (ipwho.is), or GPS only when you click
            Locate me. Consensus data is informational and is not a substitute for official weather warnings.
          </div>
          <div className="wf-footer-links">
            <DesignSwitchLink href="/new-look">Preview new look →</DesignSwitchLink>
            <span>© {new Date().getFullYear()} Amirhosein Arabhaji. All rights reserved.</span>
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
