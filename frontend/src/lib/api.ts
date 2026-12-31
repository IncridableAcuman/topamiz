import i18n from '@/i18n'

/**
 * Thin fetch wrapper for the TOPAMIZ API. Every module's API hooks go
 * through `api`, so auth headers, error parsing and timeouts live in one place.
 */
export const API_URL = (import.meta.env.VITE_API_URL as string | undefined) ?? 'http://localhost:8080'

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly fields?: Record<string, string>
  readonly requestId?: string

  constructor(status: number, code: string, message: string, fields?: Record<string, string>, requestId?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields
    this.requestId = requestId
  }
}

type ErrorEnvelope = {
  error?: { code?: string; message?: string; fields?: Record<string, string> }
  request_id?: string
}

export type RequestOptions = Omit<RequestInit, 'body'> & {
  body?: unknown
  timeoutMs?: number
  /** Don't attach the access token or try to refresh on 401 (auth endpoints). */
  skipAuth?: boolean
}

/**
 * Hooks installed by the auth feature. Kept as late-bound callbacks so this
 * module has no dependency on the auth store.
 */
export type AuthHooks = {
  getToken: () => string | null
  /** Single-flight refresh; resolves to a new access token or null. */
  refresh: () => Promise<string | null>
  /** Called when a request is rejected and the session cannot be refreshed. */
  onExpired: () => void
}

let authHooks: AuthHooks | null = null

export function configureAuth(hooks: AuthHooks | null) {
  authHooks = hooks
}

export async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const token = opts.skipAuth ? null : (authHooks?.getToken() ?? null)
  try {
    return await rawRequest<T>(path, opts, token)
  } catch (err) {
    if (!(err instanceof ApiError) || err.status !== 401 || opts.skipAuth || !authHooks || !token) throw err
    const fresh = await authHooks.refresh()
    if (!fresh) {
      authHooks.onExpired()
      throw err
    }
    return rawRequest<T>(path, opts, fresh)
  }
}

async function rawRequest<T>(path: string, opts: RequestOptions, token: string | null): Promise<T> {
  const { body, timeoutMs = 15_000, headers, signal, skipAuth: _skip, ...init } = opts
  const isForm = typeof FormData !== 'undefined' && body instanceof FormData
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(new DOMException('Request timed out', 'TimeoutError')), timeoutMs)
  signal?.addEventListener('abort', () => controller.abort(signal.reason), { once: true })

  let res: Response
  try {
    res = await fetch(`${API_URL}${path}`, {
      ...init,
      credentials: 'include',
      signal: controller.signal,
      headers: {
        Accept: 'application/json',
        // Lets the API distinguish our requests from cross-site form posts (CSRF).
        'X-Requested-With': 'topamiz',
        // The API localizes error and validation messages from this.
        'Accept-Language': i18n.resolvedLanguage ?? 'uz',
        ...(body !== undefined && !isForm ? { 'Content-Type': 'application/json' } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...headers,
      },
      body: body === undefined ? undefined : isForm ? (body as FormData) : JSON.stringify(body),
    })
  } catch (err) {
    if (err instanceof DOMException && (err.name === 'TimeoutError' || controller.signal.reason?.name === 'TimeoutError')) {
      throw new ApiError(0, 'timeout', i18n.t('errors.timeout'))
    }
    if (err instanceof DOMException && err.name === 'AbortError') throw err
    throw new ApiError(0, 'network_error', i18n.t('errors.network'))
  } finally {
    clearTimeout(timer)
  }

  if (res.status === 204) return undefined as T

  const text = await res.text()
  const data: unknown = text ? safeJSON(text) : undefined

  if (!res.ok) {
    const env = (data ?? {}) as ErrorEnvelope
    throw new ApiError(
      res.status,
      env.error?.code ?? 'http_error',
      env.error?.message ?? i18n.t('errors.requestFailed', { status: res.status }),
      env.error?.fields,
      env.request_id ?? res.headers.get('X-Request-ID') ?? undefined,
    )
  }
  return data as T
}

function safeJSON(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

export const api = {
  get: <T>(path: string, opts?: RequestOptions) => request<T>(path, { ...opts, method: 'GET' }),
  post: <T>(path: string, body?: unknown, opts?: RequestOptions) => request<T>(path, { ...opts, method: 'POST', body }),
  put: <T>(path: string, body?: unknown, opts?: RequestOptions) => request<T>(path, { ...opts, method: 'PUT', body }),
  patch: <T>(path: string, body?: unknown, opts?: RequestOptions) => request<T>(path, { ...opts, method: 'PATCH', body }),
  delete: <T>(path: string, opts?: RequestOptions) => request<T>(path, { ...opts, method: 'DELETE' }),
}
