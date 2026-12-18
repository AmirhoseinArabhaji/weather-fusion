// Shared by the weather/forecast stream hooks. Both consume backend SSE
// endpoints with the same query shape and need the real HTTP status/body when
// the backend rejects the request before the stream opens (validation, rate
// limit, no providers). EventSource can't expose that, so this parses the
// stream by hand over fetch()/ReadableStream.

export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export interface StreamParams {
  city?: string;
  lat?: number;
  lon?: number;
  units?: 'metric' | 'imperial';
  days?: number;
}

export function buildStreamQuery(params: StreamParams): string {
  const query = new URLSearchParams();
  if (params.city) query.set('city', params.city);
  if (params.lat != null) query.set('lat', String(params.lat));
  if (params.lon != null) query.set('lon', String(params.lon));
  if (params.units) query.set('units', params.units);
  if (params.days != null) query.set('days', String(params.days));
  return query.toString();
}

export interface SSEHttpError {
  status: number;
  code?: string;
  message: string;
  details?: Record<string, string>;
  retryAfterSeconds?: number;
}

export interface SSEHandlers {
  onEvent: (event: string, data: string) => void;
  onHttpError: (err: SSEHttpError) => void;
  onNetworkError: () => void;
  /** Called once when the response body ends normally (not on abort/error). */
  onDone?: () => void;
}

// Matches the backend's response.Envelope shape:
// {"success":false,"error":{"code":...,"message":...,"details":...}}
interface ErrorEnvelope {
  error?: { code?: string; message?: string; details?: Record<string, string> };
}

export function parseRetryAfter(value: string | null): number | undefined {
  if (!value) return undefined;
  const trimmed = value.trim();
  if (/^\d+$/.test(trimmed)) return Number(trimmed);
  const date = Date.parse(trimmed);
  if (!Number.isNaN(date)) {
    const seconds = Math.ceil((date - Date.now()) / 1000);
    return seconds > 0 ? seconds : 0;
  }
  return undefined;
}

function parseFrame(frame: string, onEvent: SSEHandlers['onEvent']) {
  let event = 'message';
  const dataLines: string[] = [];
  for (const rawLine of frame.split(/\r?\n/)) {
    const line = rawLine.trimEnd();
    if (!line || line.startsWith(':')) continue;
    const colon = line.indexOf(':');
    if (colon < 0) continue;
    const field = line.slice(0, colon);
    let value = line.slice(colon + 1);
    if (value.startsWith(' ')) value = value.slice(1);
    if (field === 'event') event = value;
    else if (field === 'data') dataLines.push(value);
  }
  if (dataLines.length > 0) onEvent(event, dataLines.join('\n'));
}

/**
 * Reads a `text/event-stream` response by hand (gin's c.SSEvent format:
 * "event: name\ndata: json\n\n"), exposing real status/Retry-After/error body.
 * Calls onDone when the body ends normally, including a final frame that lacks
 * a trailing blank line.
 */
export async function streamSSE(url: string, handlers: SSEHandlers, signal: AbortSignal): Promise<void> {
  let res: Response;
  try {
    res = await fetch(url, { signal, headers: { Accept: 'text/event-stream' } });
  } catch {
    if (!signal.aborted) handlers.onNetworkError();
    return;
  }

  if (!res.ok) {
    let code: string | undefined;
    let message = `request failed (${res.status})`;
    let details: Record<string, string> | undefined;
    try {
      const body = (await res.json()) as ErrorEnvelope;
      code = body.error?.code;
      message = body.error?.message ?? message;
      details = body.error?.details;
    } catch {
      // non-JSON error body — keep the generic status-based message
    }
    handlers.onHttpError({
      status: res.status,
      code,
      message,
      details,
      retryAfterSeconds: parseRetryAfter(res.headers.get('Retry-After')),
    });
    return;
  }

  const reader = res.body?.getReader();
  if (!reader) {
    handlers.onNetworkError();
    return;
  }

  const decoder = new TextDecoder();
  let buffer = '';
  try {
    const boundary = /\r?\n\r?\n/;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      let match: RegExpExecArray | null;
      while ((match = boundary.exec(buffer)) !== null) {
        const frame = buffer.slice(0, match.index);
        buffer = buffer.slice(match.index + match[0].length);
        parseFrame(frame, handlers.onEvent);
      }
    }
    buffer += decoder.decode();
    if (buffer.trim()) parseFrame(buffer, handlers.onEvent);
    if (!signal.aborted) handlers.onDone?.();
  } catch {
    if (!signal.aborted) handlers.onNetworkError();
  }
}
