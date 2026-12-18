import { afterEach, describe, expect, it, vi } from 'vitest';
import { buildStreamQuery, parseRetryAfter, streamSSE, type SSEHandlers } from './sse';

function streamedResponse(chunks: string[], init: ResponseInit = {}): Response {
  const encoder = new TextEncoder();
  return new Response(
    new ReadableStream({
      start(controller) {
        for (const chunk of chunks) controller.enqueue(encoder.encode(chunk));
        controller.close();
      },
    }),
    init,
  );
}

function makeHandlers() {
  const events: [string, string][] = [];
  const handlers: SSEHandlers & { events: [string, string][] } = {
    events,
    onEvent: vi.fn((event: string, data: string) => {
      events.push([event, data]);
    }),
    onHttpError: vi.fn(),
    onNetworkError: vi.fn(),
    onDone: vi.fn(),
  };
  return handlers;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('streamSSE', () => {
  it('parses CRLF frames split across chunks and calls onDone', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        streamedResponse([
          'event:provider\r\nda',
          'ta:{"provider":"open-meteo","status":"ok"}\r\n\r\nevent:done\ndata:{}\n\n',
        ]),
      ),
    );
    const handlers = makeHandlers();
    await streamSSE('http://api/weather', handlers, new AbortController().signal);
    expect(handlers.events).toEqual([
      ['provider', '{"provider":"open-meteo","status":"ok"}'],
      ['done', '{}'],
    ]);
    expect(handlers.onHttpError).not.toHaveBeenCalled();
    expect(handlers.onNetworkError).not.toHaveBeenCalled();
    expect(handlers.onDone).toHaveBeenCalledTimes(1);
  });

  it('processes a final frame without a trailing blank line', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(streamedResponse(['event:summary\ndata:{"summary":"Clear and mild."}'])),
    );
    const handlers = makeHandlers();
    await streamSSE('http://api/weather', handlers, new AbortController().signal);
    expect(handlers.events).toEqual([['summary', '{"summary":"Clear and mild."}']]);
    expect(handlers.onDone).toHaveBeenCalledTimes(1);
  });

  it('ignores comment lines and default event names', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(streamedResponse([': keep-alive\n\n', 'data:{"hello":true}\n\n'])),
    );
    const handlers = makeHandlers();
    await streamSSE('http://api/weather', handlers, new AbortController().signal);
    expect(handlers.events).toEqual([['message', '{"hello":true}']]);
  });

  it('exposes parsed HTTP error envelopes, details and Retry-After', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            success: false,
            error: { code: 'RATE_LIMITED', message: 'too many requests', details: { City: 'required' } },
          }),
          { status: 429, headers: { 'Content-Type': 'application/json', 'Retry-After': '120' } },
        ),
      ),
    );
    const handlers = makeHandlers();
    await streamSSE('http://api/weather', handlers, new AbortController().signal);
    expect(handlers.onHttpError).toHaveBeenCalledWith({
      status: 429,
      code: 'RATE_LIMITED',
      message: 'too many requests',
      details: { City: 'required' },
      retryAfterSeconds: 120,
    });
    expect(handlers.onEvent).not.toHaveBeenCalled();
    expect(handlers.onDone).not.toHaveBeenCalled();
  });

  it('falls back to a generic message for non-JSON error bodies', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('bad gateway', { status: 502 })));
    const handlers = makeHandlers();
    await streamSSE('http://api/weather', handlers, new AbortController().signal);
    expect(handlers.onHttpError).toHaveBeenCalledWith({
      status: 502,
      code: undefined,
      message: 'request failed (502)',
      details: undefined,
      retryAfterSeconds: undefined,
    });
  });

  it('calls onNetworkError on fetch/network failure but not after abort', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')));
    const handlers = makeHandlers();
    await streamSSE('http://api/weather', handlers, new AbortController().signal);
    expect(handlers.onNetworkError).toHaveBeenCalledTimes(1);

    const controller = new AbortController();
    controller.abort();
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new DOMException('Aborted', 'AbortError')));
    const aborted = makeHandlers();
    await streamSSE('http://api/weather', aborted, controller.signal);
    expect(aborted.onNetworkError).not.toHaveBeenCalled();
    expect(aborted.onDone).not.toHaveBeenCalled();
  });
});

describe('buildStreamQuery and parseRetryAfter', () => {
  it('builds query strings with only present fields', () => {
    expect(buildStreamQuery({ lat: 10, lon: 20, units: 'metric', days: 5 })).toBe(
      'lat=10&lon=20&units=metric&days=5',
    );
    expect(buildStreamQuery({ city: 'Padua', units: 'metric' })).toBe('city=Padua&units=metric');
  });

  it('parses delta-seconds and HTTP dates', () => {
    expect(parseRetryAfter('120')).toBe(120);
    expect(parseRetryAfter(null)).toBeUndefined();
    expect(parseRetryAfter('not-a-date')).toBeUndefined();
    const future = new Date(Date.now() + 30_000).toUTCString();
    const parsed = parseRetryAfter(future);
    expect(parsed).toBeGreaterThan(0);
    expect(parsed).toBeLessThanOrEqual(30);
  });
});
