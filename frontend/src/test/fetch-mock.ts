import { vi } from 'vitest'

type Handler = (req: { url: URL; init: RequestInit; body: unknown }) => Response | Promise<Response>

export const json = (status: number, body?: unknown) =>
  new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

export const apiError = (status: number, code: string, message = code, fields?: Record<string, string>) =>
  json(status, { error: { code, message, fields } })

export const META = { name: 'TOPAMIZ', version: '1.2.3', region: 'UZ', currency: 'UZS', locales: ['uz'] }

export const ME = {
  id: 'u1', email: 'ali@topamiz.uz', full_name: 'Ali Valiyev', phone: null, email_verified: true, phone_verified: false,
  role: 'user', status: 'active', avatar_url: null, locale: 'uz', created_at: '2026-12-01T10:00:00Z',
}

const names = (uz: string, ru: string, en: string) => ({ uz, ru, en })
export const CATEGORIES = [
  { id: 1, slug: 'phones', icon: 'smartphone', names: names('Telefonlar', 'Телефоны', 'Phones'), sensitive: false },
  { id: 3, slug: 'documents', icon: 'id-card', names: names('Hujjatlar', 'Документы', 'Documents'), sensitive: true },
  { id: 5, slug: 'wallets', icon: 'wallet', names: names('Hamyonlar', 'Кошельки', 'Wallets'), sensitive: false },
]
export const REGIONS = [
  { id: 1, slug: 'tashkent-city', names: names('Toshkent shahri', 'город Ташкент', 'Tashkent City') },
  { id: 8, slug: 'khorezm', names: names('Xorazm viloyati', 'Хорезмская область', 'Khorezm Region') },
]

export function makeListing(over: Record<string, unknown> = {}) {
  const c = CATEGORIES[0]
  const r = REGIONS[0]
  return {
    id: 'l1', kind: 'lost', status: 'active', expired: false, title: 'Qora Samsung telefon', description: 'Ko‘k g‘ilofda',
    category: { ...c, name: c.names.uz }, region: { ...r, name: r.names.uz }, place: 'Chilonzor metro',
    occurred_on: '2026-12-20', color: 'qora', brand: 'Samsung', images: [], images_hidden: false,
    owner: { id: 'u2', display_name: 'Vali A.', avatar_url: null, email_verified: true, phone_verified: false, member_since: '2026-01-10T00:00:00Z' },
    created_at: '2026-12-21T09:00:00Z', updated_at: '2026-12-21T09:00:00Z', expires_at: '2027-02-19T09:00:00Z', is_owner: false,
    ...over,
  }
}

export const page = (items: unknown[], has_more = false, p = 1) => ({ items, page: p, has_more })

export const authResponse = (token = 'access-1', user = ME) => ({ access_token: token, token_type: 'Bearer', expires_at: '2099-01-01T00:00:00Z', user })

/**
 * Routes fetch calls by "METHOD /path". Unmatched calls fail the test loudly.
 * Defaults: meta succeeds, refresh returns 401 (anonymous visitor), catalog
 * is served and the listing feed is empty.
 */
export function mockApi(routes: Record<string, Handler> = {}) {
  const all: Record<string, Handler> = {
    'GET /api/v1/meta': () => json(200, META),
    'POST /api/v1/auth/refresh': () => apiError(401, 'invalid_refresh_token'),
    'GET /api/v1/categories': () => json(200, { items: CATEGORIES }),
    'GET /api/v1/regions': () => json(200, { items: REGIONS }),
    'GET /api/v1/listings': () => json(200, page([])),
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
