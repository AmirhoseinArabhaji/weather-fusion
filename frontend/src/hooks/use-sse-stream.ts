'use client';

import { useEffect, useRef, useState } from 'react';
import { streamSSE } from '@/lib/sse';

export type StreamStatus = 'idle' | 'connecting' | 'streaming' | 'done' | 'error';

export interface BaseStreamState {
  status: StreamStatus;
  error: string | null;
  rateLimited: boolean;
  retryAfterSeconds: number | null;
}

/**
 * Shared fetch/ReadableStream SSE lifecycle for both weather stream hooks.
 * `reduce` handles each parsed JSON event; the hook handles connecting state,
 * aborts on unmount/URL change, HTTP/network errors, Retry-After, and clean EOF.
 */
export function useSSEStream<S extends BaseStreamState>(
  url: string | null,
  initialState: S,
  reduce: (state: S, event: string, parsed: unknown) => S,
): S {
  const [state, setState] = useState<S>(initialState);
  const reduceRef = useRef(reduce);
  const initialRef = useRef(initialState);

  useEffect(() => {
    reduceRef.current = reduce;
  });

  useEffect(() => {
    if (!url) return;
    const controller = new AbortController();
    const connecting: S = {
      ...initialRef.current,
      status: 'connecting',
      error: null,
      rateLimited: false,
      retryAfterSeconds: null,
    };
    queueMicrotask(() => {
      if (!controller.signal.aborted) setState(connecting);
    });

    void streamSSE(
      url,
      {
        onEvent: (event, data) => {
          let parsed: unknown;
          try {
            parsed = JSON.parse(data);
          } catch {
            return; // ignore a malformed individual event, keep the stream alive
          }
          setState((s) => reduceRef.current(s, event, parsed));
        },
        onHttpError: (err) => {
          const detail = err.details ? Object.values(err.details).join('; ') : '';
          setState((s) => ({
            ...s,
            status: 'error',
            error: detail ? `${err.message}: ${detail}` : err.message,
            rateLimited: err.code === 'RATE_LIMITED',
            retryAfterSeconds: err.retryAfterSeconds ?? null,
          }));
        },
        onNetworkError: () => {
          setState((s) => ({
            ...s,
            status: 'error',
            error: 'Connection lost. Please try again.',
          }));
        },
        onDone: () => {
          setState((s) => (s.status === 'error' ? s : { ...s, status: 'done' }));
        },
      },
      controller.signal,
    );

    return () => controller.abort();
  }, [url]);

  return state;
}
