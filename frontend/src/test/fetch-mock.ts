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
  { id: 1, slug: 'tashkent-city', names: names('Toshkent shahri', 'город Ташкент', 'Tashkent City'), lat: 41.3111, lng: 69.2797 },
  { id: 8, slug: 'khorezm', names: names('Xorazm viloyati', 'Хорезмская область', 'Khorezm Region'), lat: 41.5506, lng: 60.6317 },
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

export function makeMatch(over: Record<string, unknown> = {}) {
  return {
    id: 'm1', score: 82, status: 'suggested', confirmed: false, side: 'lost', feedback: null, algorithm: 'v1', outdated: false,
    factors: [
      { key: 'category', weight: 15, points: 15, verdict: 'match', lost: 'phones', found: 'phones' },
      { key: 'title', weight: 20, points: 14, verdict: 'partial', shared: ['samsung', 'qora'] },
      { key: 'description', weight: 10, points: 3, verdict: 'unknown' },
      { key: 'color', weight: 12, points: 12, verdict: 'match', lost: 'qora', found: 'чёрный' },
      { key: 'brand', weight: 13, points: 13, verdict: 'match', lost: 'Samsung', found: 'Samsung' },
      { key: 'model', weight: 10, points: 10, verdict: 'match', shared: ['s23'] },
      { key: 'location', weight: 12, points: 8.4, verdict: 'partial', lost: 'tashkent-city', found: 'khorezm', km: 95 },
      { key: 'date', weight: 8, points: 8, verdict: 'match', days: 1 },
    ],
    listing: makeListing({ id: 'l1', is_owner: true }),
    other: makeListing({ id: 'f1', kind: 'found', title: 'Samsung S23 topildi', is_owner: false }),
    created_at: '2026-12-22T09:00:00Z', updated_at: '2026-12-22T09:00:00Z',
    ...over,
  }
}

export function makeClaim(over: Record<string, unknown> = {}) {
  return {
    id: 'c1', status: 'pending', role: 'finder',
    listing: makeListing({ id: 'f1', kind: 'found', title: 'Samsung S23 topildi', is_owner: true, private_details: 'Orqasida yulduzcha stiker' }),
    lost_listing: makeListing({ id: 'l1', title: 'Qora Samsung telefon' }),
    claimant: { id: 'u3', display_name: 'Ali V.', avatar_url: null, email_verified: true, phone_verified: false, member_since: '2026-12-29T00:00:00Z' },
    questions: [
      { position: 0, round: 0, question: 'G‘ilof qanday rangda?', answer: 'Ko‘k silikon', asked_at: '2026-12-30T10:00:00Z', answered_at: '2026-12-30T10:00:00Z' },
    ],
    proof: 'Orqasida yulduzcha stiker bor, ekran fonida mushuk.',
    flags: ['new_account'], match_id: 'm1', match_score: 82,
    decision_reason: null, decision_note: null, decided_at: null, expires_at: '2027-01-13T10:00:00Z',
    events: [{ kind: 'submitted', actor_role: 'claimant', data: {}, created_at: '2026-12-30T10:00:00Z' }],
    disputes: [],
    can: { approve: true, reject: true, ask: true, answer: false, cancel: false, dispute: false },
    created_at: '2026-12-30T10:00:00Z', updated_at: '2026-12-30T10:00:00Z',
    ...over,
  }
}

export function makeReward(over: Record<string, unknown> = {}) {
  return {
    id: null, claim_id: 'c1', role: 'owner', status: 'none', amount: null, proposed_by: null, rounds: 0, max_rounds: 10,
    commission_bps: 1000, commission: null, finder_amount: null, agreed_at: null, events: [], payment: null,
    can: { offer: false, accept: false, waive: false, cancel: false, pay: false },
    payments_enabled: true, payments_sandbox: true, min_amount: 100_000, max_amount: 5_000_000_000,
    ...over,
  }
}

export function makePayment(over: Record<string, unknown> = {}) {
  return {
    id: 'p1', claim_id: 'c1', listing_title: 'Samsung S23 topildi', role: 'payer', provider: 'payme', status: 'pending',
    amount: 10_000_000, commission: 1_000_000, finder_amount: 9_000_000, payout_status: 'none',
    paid_at: null, refunded_at: null, receipt_url: null, created_at: '2026-12-31T10:00:00Z', updated_at: '2026-12-31T10:00:00Z',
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
    const h = all[key] ?? fallback(key)
    if (!h) throw new Error(`Unmocked request: ${key}`)
    return h({ url, init, body })
  })
  return { spy, calls, count: (key: string) => calls.filter((c) => c.key === key).length }
}

// Secondary panels most tests don't care about: empty unless overridden.
function fallback(key: string): Handler | undefined {
  if (/^GET \/api\/v1\/listings\/[^/]+\/(similar|matches)$/.test(key)) return () => json(200, { items: [] })
  if (/^GET \/api\/v1\/listings\/[^/]+\/claim-eligibility$/.test(key)) return () => json(200, { can_claim: true, questions: [], lost_listings: [] })
  if (/^GET \/api\/v1\/listings\/[^/]+\/questions$/.test(key)) return () => json(200, { questions: [] })
  if (/^GET \/api\/v1\/listings\/[^/]+\/claims$/.test(key)) return () => json(200, { items: [] })
  if (/^GET \/api\/v1\/claims\/[^/]+\/reward$/.test(key)) return () => json(200, makeReward())
  if (key === 'GET /api/v1/me/notifications/unread-count') return () => json(200, { unread: 0 })
  if (key === 'GET /api/v1/listings/stats/regions') return () => json(200, { items: [] })
  return undefined
}
