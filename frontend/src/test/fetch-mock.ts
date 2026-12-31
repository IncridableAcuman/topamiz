import { vi } from 'vitest'

type Handler = (req: { url: URL; init: RequestInit; body: unknown }) => Response | Promise<Response>

export const json = (status: number, body?: unknown) =>
  new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

export const apiError = (status: number, code: string, message = code, fields?: Record<string, string>) =>
  json(status, { error: { code, message, fields } })

export const META = { name: 'TOPAMIZ', version: '1.2.3', region: 'UZ', currency: 'UZS', locales: ['uz'] }

export const ME = {
  id: 'u1', email: 'ali@topamiz.uz', full_name: 'Ali Valiyev', phone: null, email_verified: true, phone_verified: false,
  role: 'user', status: 'active', avatar_url: null, created_at: '2026-12-01T10:00:00Z',
}

export const authResponse = (token = 'access-1', user = ME) => ({ access_token: token, token_type: 'Bearer', expires_at: '2099-01-01T00:00:00Z', user })

/**
 * Routes fetch calls by "METHOD /path". Unmatched calls fail the test loudly.
 * Defaults: meta succeeds, refresh returns 401 (anonymous visitor).
 */
export function mockApi(routes: Record<string, Handler> = {}) {
  const all: Record<string, Handler> = {
    'GET /api/v1/meta': () => json(200, META),
    'POST /api/v1/auth/refresh': () => apiError(401, 'invalid_refresh_token'),
    ...routes,
  }
  const calls: { key: string; init: RequestInit; body: unknown }[] = []
  const spy = vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init = {}) => {
    const url = new URL(String(input))
    const key = `${init.method ?? 'GET'} ${url.pathname}`
    const body = typeof init.body === 'string' ? JSON.parse(init.body) : init.body
    calls.push({ key, init, body })
    const h = all[key]
    if (!h) throw new Error(`Unmocked request: ${key}`)
    return h({ url, init, body })
  })
  return { spy, calls, count: (key: string) => calls.filter((c) => c.key === key).length }
}
