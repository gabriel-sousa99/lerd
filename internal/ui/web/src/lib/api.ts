// Windows localhost forwarding can select an unreachable IPv6 listener in WSL.
// Keep the dashboard API on explicit IPv4 loopback, separate from nginx.
import { m } from '../paraglide/messages.js';

export const apiBase =
  typeof location !== 'undefined' && location.hostname === 'lerd.localhost'
    ? 'http://127.0.0.1:7073'
    : '';

export function apiUrl(path: string): string {
  if (path.startsWith('http://') || path.startsWith('https://')) return path;
  return apiBase + path;
}

// CSRF header injected on every mutating call. The value is irrelevant —
// the server only checks that the header is present, because a cross-origin
// no-cors POST from a malicious page can't set a custom header without a
// CORS preflight that our origin allowlist would reject. See
// internal/ui/remote_control.go:csrfHeader.
const CSRF_HEADER = 'X-Lerd-CSRF';

const MUTATING_METHODS = new Set(['POST', 'PUT', 'DELETE', 'PATCH']);

function withCSRFHeader(init?: RequestInit): RequestInit | undefined {
  const method = (init?.method ?? 'GET').toUpperCase();
  if (!MUTATING_METHODS.has(method)) return init;
  const headers = new Headers(init?.headers);
  if (!headers.has(CSRF_HEADER)) headers.set(CSRF_HEADER, '1');
  return { ...(init ?? {}), headers };
}

export async function apiFetch(path: string, init?: RequestInit): Promise<Response> {
  return fetch(apiUrl(path), withCSRFHeader(init));
}

export async function apiJson<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await apiFetch(path, init);
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  return res.json() as Promise<T>;
}

// sharing holds the reads sharedJson has on their way.
const sharing = new Map<string, Promise<unknown>>();

// sharedJson is apiJson for what several stores load at the same moment on
// start (settings, status, icons): callers that ask while a read of the path is
// on its way share it. Nothing is kept once it lands, and each caller gets its
// own copy, so one store changing its answer never reaches another.
export async function sharedJson<T>(path: string): Promise<T> {
  let pending = sharing.get(path);
  if (!pending) {
    pending = apiJson(path).finally(() => sharing.delete(path));
    sharing.set(path, pending);
  }
  return structuredClone(await pending) as T;
}

/**
 * Decode a response that handlers sometimes return as JSON envelopes and
 * sometimes as plain-text error bodies (via http.Error). Returns the parsed
 * JSON when possible; otherwise wraps the text body as { ok:false, error }.
 */
export async function decodeJSONResult<T extends { ok?: boolean; error?: string }>(
  res: Response
): Promise<T> {
  return decodeJSONText<T>(await res.text(), `${res.status} ${res.statusText}`);
}

// decodeJSONText is the body half of decodeJSONResult, split out for callers
// that hold the text without a Response, such as an XHR upload.
export function decodeJSONText<T extends { ok?: boolean; error?: string }>(
  text: string,
  status: string
): T {
  if (text) {
    try {
      return JSON.parse(text) as T;
    } catch {
      /* fall through to text-body envelope */
    }
  }
  const fallback: { ok: boolean; error: string } = { ok: false, error: text.trim() || status };
  return fallback as T;
}

export function wsUrl(path: string): string {
  const u = new URL(apiUrl(path), location.href);
  u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:';
  return u.toString();
}

export interface ActionResult {
  ok: boolean;
  error?: string;
  message?: string;
}

// sendAction calls an action endpoint, with body as JSON when given, and folds a
// network failure into the same { ok, error } shape the endpoint answers with.
export async function sendAction(path: string, method: 'POST' | 'PUT', body?: unknown): Promise<ActionResult> {
  try {
    const init: RequestInit = { method };
    if (body !== undefined) {
      init.headers = { 'Content-Type': 'application/json' };
      init.body = JSON.stringify(body);
    }
    const res = await apiFetch(path, init);
    const data = (await res.json()) as ActionResult;
    return { ok: Boolean(data.ok), error: data.error, message: data.message };
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : m.common_requestFailed() };
  }
}

export function postAction(path: string, body?: unknown): Promise<ActionResult> {
  return sendAction(path, 'POST', body);
}
