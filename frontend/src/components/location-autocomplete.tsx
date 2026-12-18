'use client';

import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react';
import { useLocationSearch } from '@/hooks/use-location-search';
import type { LocationMatch } from '@/lib/weather-types';
import type { ThemeTokens } from './dashboard-theme';

export interface LocationAutocompleteProps {
  t: ThemeTokens;
  dark: boolean;
  placeholder: string;
  hasError: boolean;
  /** Pulses the status dot — automatic/IP location resolution in progress. */
  loading: boolean;
  /** A dropdown pick — exact coordinates already known. */
  onSelect: (match: LocationMatch) => void;
  /** Enter with no suggestion highlighted — backend resolves the text. */
  onSubmitFreeText: (text: string) => void;
  /** Floor on the input's width — callers on small screens pass 0. */
  minWidth?: number;
}

const ACCENT = 'oklch(0.68 0.16 235)';
const ERROR_DOT = 'oklch(0.62 0.19 25)';

/**
 * City input with a debounced autocomplete dropdown (backed by
 * GET /api/v1/locations/search). Supports keyboard navigation, aria-combobox
 * semantics, loading/error/empty states, and both exact picks and free text.
 */
export default function LocationAutocomplete({
  t,
  dark,
  placeholder,
  hasError,
  loading,
  onSelect,
  onSubmitFreeText,
  minWidth = 250,
}: LocationAutocompleteProps) {
  const [query, setQuery] = useState('');
  const [open, setOpen] = useState(false);
  const [focused, setFocused] = useState(false);
  const [highlighted, setHighlighted] = useState(-1);
  const containerRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const listboxId = useId();

  const trimmed = query.trim();
  const { results, loading: searching, error } = useLocationSearch(open ? query : '');
  const showDropdown = open && trimmed.length >= 2;

  useEffect(() => {
    function onClickOutside(e: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
        setHighlighted(-1);
      }
    }
    document.addEventListener('mousedown', onClickOutside);
    return () => document.removeEventListener('mousedown', onClickOutside);
  }, []);

  const close = () => {
    setOpen(false);
    setHighlighted(-1);
  };

  const selectMatch = (m: LocationMatch) => {
    onSelect(m);
    setQuery('');
    close();
  };

  const submitFreeText = () => {
    if (!trimmed) return;
    onSubmitFreeText(trimmed);
    setQuery('');
    close();
  };

  const confirmSelection = () => {
    if (highlighted >= 0 && highlighted < results.length) {
      selectMatch(results[highlighted]);
    } else {
      submitFreeText();
    }
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Escape') {
      if (open) {
        e.preventDefault();
        close();
      }
      return;
    }
    if (!open || results.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setHighlighted((h) => (h + 1) % results.length);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setHighlighted((h) => (h <= 0 ? results.length - 1 : h - 1));
    }
  };

  const dotColor = hasError ? ERROR_DOT : ACCENT;
  const activeOptionId =
    showDropdown && highlighted >= 0 && highlighted < results.length
      ? `${listboxId}-option-${highlighted}`
      : undefined;

  return (
    <div ref={containerRef} style={{ position: 'relative' }}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          confirmSelection();
        }}
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 9,
          background: t.glass,
          border: `1px solid ${focused ? ACCENT : hasError ? ERROR_DOT : t.border}`,
          boxShadow: focused ? `0 0 0 3px ${dark ? 'oklch(0.68 0.16 235 / 0.3)' : 'oklch(0.68 0.16 235 / 0.2)'}` : 'none',
          borderRadius: 12,
          padding: '7px 8px 7px 14px',
          minWidth,
          transition: 'border-color 0.15s, box-shadow 0.15s',
        }}
      >
        <div
          style={{
            width: 6,
            height: 6,
            borderRadius: '50%',
            background: dotColor,
            boxShadow: `0 0 8px ${dotColor}`,
            animation: loading ? 'pulseDot 1.1s ease-in-out infinite' : 'none',
            flexShrink: 0,
          }}
        />
        <input
          ref={inputRef}
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setOpen(true);
            setHighlighted(-1);
          }}
          onFocus={() => {
            setFocused(true);
            setOpen(true);
          }}
          onBlur={() => setFocused(false)}
          onKeyDown={handleKeyDown}
          placeholder={placeholder}
          aria-label="Search for a city"
          role="combobox"
          aria-expanded={showDropdown}
          aria-controls={listboxId}
          aria-autocomplete="list"
          aria-activedescendant={activeOptionId}
          aria-invalid={hasError || undefined}
          autoComplete="off"
          maxLength={100}
          style={{
            border: 'none',
            outline: 'none',
            background: 'transparent',
            color: t.text,
            fontSize: 14,
            fontWeight: 500,
            width: '100%',
            minWidth: 0,
            fontFamily: 'var(--font-space-grotesk), Space Grotesk, sans-serif',
          }}
        />
        <button
          type="button"
          onClick={() => {
            if (query.trim()) {
              confirmSelection();
            } else {
              inputRef.current?.focus();
              setOpen(true);
            }
          }}
          title="Search"
          aria-label="Search"
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            width: 30,
            height: 30,
            color: t.text2,
            background: 'transparent',
            border: 'none',
            borderRadius: 8,
            padding: 0,
            flexShrink: 0,
            cursor: 'pointer',
          }}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <line x1="21" y1="21" x2="16.65" y2="16.65" />
          </svg>
        </button>
      </form>

      {showDropdown && (
        <div
          id={listboxId}
          role="listbox"
          aria-label="Place suggestions"
          style={{
            position: 'absolute',
            top: 'calc(100% + 8px)',
            left: 0,
            right: 0,
            background: t.glass,
            border: `1px solid ${t.border}`,
            borderRadius: 12,
            overflow: 'hidden',
            zIndex: 40,
            boxShadow: dark ? '0 16px 40px rgba(0, 0, 0, 0.5)' : '0 16px 40px rgba(20, 30, 50, 0.18)',
          }}
        >
          {searching ? (
            <div role="status" style={{ padding: '11px 15px', fontSize: 13, color: t.text3 }}>
              Searching…
            </div>
          ) : error ? (
            <div role="alert" style={{ padding: '11px 15px', fontSize: 13, color: dark ? 'oklch(0.8 0.14 25)' : 'oklch(0.5 0.16 25)' }}>
              {error}
            </div>
          ) : results.length === 0 ? (
            <div role="status" style={{ padding: '11px 15px', fontSize: 13, color: t.text3 }}>
              No matching places found.
            </div>
          ) : (
            results.map((r, i) => (
              <div
                key={`${r.name}-${r.lat}-${r.lon}`}
                id={`${listboxId}-option-${i}`}
                role="option"
                aria-selected={highlighted === i}
                // mousedown (not click) fires before the input would blur, and
                // preventDefault keeps focus on the input.
                onMouseDown={(e) => {
                  e.preventDefault();
                  selectMatch(r);
                }}
                onMouseEnter={() => setHighlighted(i)}
                style={{
                  padding: '10px 15px',
                  cursor: 'pointer',
                  fontSize: 13.5,
                  background: highlighted === i ? t.trackBg : 'transparent',
                  borderBottom: i < results.length - 1 ? `1px solid ${t.borderSoft}` : 'none',
                }}
              >
                <span style={{ color: t.text }}>{r.name}</span>
                {(r.admin1 || r.country) && (
                  <span style={{ color: t.text3 }}> · {[r.admin1, r.country].filter(Boolean).join(', ')}</span>
                )}
              </div>
            ))
          )}
        </div>
      )}
    </div>
  );
}
