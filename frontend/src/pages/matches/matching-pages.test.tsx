import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ME, authResponse, json, makeListing, makeMatch, mockApi, page } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

const signedIn = { 'POST /api/v1/auth/refresh': () => json(200, authResponse('t', ME)) }

describe('Match detail', () => {
  it('explains the score factor by factor and labels it as a suggestion, not proof', async () => {
    mockApi({ ...signedIn, 'GET /api/v1/matches/m1': () => json(200, makeMatch()) })
    renderApp('/matches/m1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Kuchli moslik' })).toBeInTheDocument()
    expect(screen.getByText('Algoritm taklifi')).toBeInTheDocument()
    expect(screen.queryByText('Tasdiqlangan moslik')).not.toBeInTheDocument()
    expect(screen.getByText(/Bu egalikning isboti emas/)).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /82% moslik/ })).toBeInTheDocument()
    // Localized, human explanations from the breakdown.
    expect(await screen.findByText('Bir xil toifa: Telefonlar')).toBeInTheDocument()
    expect(screen.getByText('Umumiy so‘zlar: samsung, qora')).toBeInTheDocument()
    expect(screen.getByText('Rang bir xil: qora / чёрный')).toBeInTheDocument()
    expect(await screen.findByText('Toshkent shahri — Xorazm viloyati, taxminan 95 km')).toBeInTheDocument()
    expect(screen.getByText('Sanalar yaqin: 1 kun farq')).toBeInTheDocument()
    expect(screen.getByText('Bir tomonda tavsif yo‘q')).toBeInTheDocument()
    // Both listings side by side; the owner can claim the found item from here.
    expect(screen.getByText('Samsung S23 topildi')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Egalik arizasini yuborish' })).toHaveAttribute('href', '/listings/f1/claim?lost=l1')
  })

  it('shows confirmed matches distinctly', async () => {
    mockApi({ ...signedIn, 'GET /api/v1/matches/m1': () => json(200, makeMatch({ status: 'confirmed', confirmed: true })) })
    renderApp('/matches/m1')
    expect(await screen.findByText('Tasdiqlangan moslik')).toBeInTheDocument()
    expect(screen.queryByText('Algoritm taklifi')).not.toBeInTheDocument()
  })

  it('reports a wrong match with a reason', async () => {
    const api = mockApi({
      ...signedIn,
      'GET /api/v1/matches/m1': () => json(200, makeMatch()),
      'POST /api/v1/matches/m1/report': () => json(200, makeMatch({ feedback: 'reported' })),
    })
    const user = userEvent.setup()
    renderApp('/matches/m1')
    await user.click(await screen.findByRole('button', { name: 'Noto‘g‘ri moslik' }))
    const dialog = await screen.findByRole('alertdialog')
    await user.click(within(dialog).getByRole('radio', { name: 'Joy umuman mos emas' }))
    await user.type(within(dialog).getByLabelText('Izoh'), 'Men Xorazmda bo‘lmaganman')
    await user.click(within(dialog).getByRole('button', { name: 'Yuborish' }))
    await waitFor(() => expect(api.count('POST /api/v1/matches/m1/report')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/matches/m1/report')!.body).toEqual({ reason: 'different_place', comment: 'Men Xorazmda bo‘lmaganman' })
    expect(await screen.findByText('Siz bu moslikni noto‘g‘ri deb belgilagansiz.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Noto‘g‘ri moslik' })).not.toBeInTheDocument()
  })

  it('dismisses and restores', async () => {
    let fb: string | null = null
    const api = mockApi({
      ...signedIn,
      'GET /api/v1/matches/m1': () => json(200, makeMatch({ feedback: fb })),
      'POST /api/v1/matches/m1/dismiss': () => ((fb = 'dismissed'), json(200, makeMatch({ feedback: fb }))),
      'POST /api/v1/matches/m1/restore': () => ((fb = null), json(200, makeMatch({ feedback: fb }))),
    })
    const user = userEvent.setup()
    renderApp('/matches/m1')
    await user.click(await screen.findByRole('button', { name: 'Yashirish' }))
    await user.click(await screen.findByRole('button', { name: 'Qaytarish' }))
    expect(await screen.findByRole('button', { name: 'Yashirish' })).toBeInTheDocument()
    expect(api.count('POST /api/v1/matches/m1/dismiss')).toBe(1)
    expect(api.count('POST /api/v1/matches/m1/restore')).toBe(1)
  })

  it('treats a stranger’s match as not found', async () => {
    mockApi({ ...signedIn, 'GET /api/v1/matches/zz': () => json(404, { error: { code: 'match_not_found', message: 'Moslik topilmadi' } }) })
    renderApp('/matches/zz')
    expect(await screen.findByText('U o‘chirilgan yoki sizga tegishli emas.')).toBeInTheDocument()
  })
})

describe('Listing detail panels', () => {
  it('shows the owner algorithmic suggestions', async () => {
    mockApi({
      ...signedIn,
      'GET /api/v1/listings/l1': () => json(200, makeListing({ is_owner: true, private_details: 'IMEI 4821' })),
      'GET /api/v1/listings/l1/matches': () => json(200, { items: [makeMatch()] }),
    })
    renderApp('/listings/l1')
    const section = await screen.findByRole('region', { name: /Mos kelishi mumkin/ })
    expect(await within(section).findByText('Samsung S23 topildi')).toBeInTheDocument()
    expect(within(section).getByText('Algoritm taklifi')).toBeInTheDocument()
    expect(within(section).getByRole('link', { name: /Samsung S23 topildi/ })).toHaveAttribute('href', '/matches/m1')
  })

  it('shows visitors similar listings instead of matches', async () => {
    const api = mockApi({
      'GET /api/v1/listings/l1': () => json(200, makeListing()),
      'GET /api/v1/listings/l1/similar': () => json(200, { items: [{ score: 61, listing: makeListing({ id: 's2', title: 'Samsung qora' }) }] }),
    })
    renderApp('/listings/l1')
    expect(await screen.findByRole('heading', { name: 'O‘xshash e’lonlar' })).toBeInTheDocument()
    expect(await screen.findByText('Samsung qora')).toBeInTheDocument()
    expect(api.count('GET /api/v1/listings/l1/matches')).toBe(0)
  })
})

describe('Advanced search', () => {
  it('sends date, colour, brand and sort filters and keeps them in the URL', async () => {
    const api = mockApi({ 'GET /api/v1/listings': () => json(200, page([makeListing()])) })
    const user = userEvent.setup()
    const { router } = renderApp('/found?color=black')
    // Opens itself when the URL already has advanced filters.
    const colour = await screen.findByRole('combobox', { name: 'Rang' })
    expect(colour).toHaveValue('black')
    await user.selectOptions(colour, 'blue')
    await user.type(screen.getByRole('textbox', { name: 'Brend' }), 'Apple')
    await user.selectOptions(screen.getByRole('combobox', { name: 'Saralash' }), 'occurred')
    await waitFor(() => {
      const p = new URLSearchParams(router.state.location.search)
      expect([p.get('color'), p.get('brand'), p.get('sort')]).toEqual(['blue', 'Apple', 'occurred'])
    })
    await waitFor(() => {
      const last = api.spy.mock.calls.map(([u]) => new URL(String(u))).filter((u) => u.pathname === '/api/v1/listings').at(-1)!
      expect(last.searchParams.get('brand')).toBe('Apple')
      expect(last.searchParams.get('color')).toBe('blue')
      expect(last.searchParams.get('kind')).toBe('found')
    })
    // "Best match" needs a keyword.
    expect(screen.getByRole('option', { name: 'Eng mos' })).toBeDisabled()
  })

  it('switches to the map and filters by a region from it', async () => {
    mockApi({
      'GET /api/v1/listings/stats/regions': () =>
        json(200, {
          items: [{ region: { id: 8, slug: 'khorezm', name: 'Xorazm viloyati', names: { uz: 'Xorazm viloyati', ru: '', en: '' } }, lat: 41.55, lng: 60.63, count: 3 }],
        }),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/lost')
    await user.click(await screen.findByRole('button', { name: 'Xarita' }))
    const bubble = await screen.findByRole('button', { name: 'Xorazm viloyati: 3 ta e’lon' })
    await user.click(bubble)
    await waitFor(() => expect(new URLSearchParams(router.state.location.search).get('region')).toBe('khorezm'))
    expect(new URLSearchParams(router.state.location.search).get('view')).toBe('map')
  })
})

describe('Notifications', () => {
  it('shows the unread count, lists matches and opens one', async () => {
    const n = { id: 'n1', kind: 'match.new', read: false, created_at: '2026-12-30T10:00:00Z', data: { match_id: 'm1', listing_id: 'l1', listing_title: 'Qora Samsung', other_title: 'Samsung S23 topildi', other_kind: 'found', score: 82 } }
    const api = mockApi({
      ...signedIn,
      'GET /api/v1/me/notifications/unread-count': () => json(200, { unread: 1 }),
      'GET /api/v1/me/notifications': () => json(200, { items: [n], page: 1, has_more: false, unread: 1 }),
      'POST /api/v1/me/notifications/read': () => new Response(null, { status: 204 }),
      'GET /api/v1/matches/m1': () => json(200, makeMatch()),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/')
    const bells = await screen.findAllByRole('button', { name: /Bildirishnomalar: 1 ta yangi/ })
    await user.click(bells[0])
    await user.click(await screen.findByText('«Qora Samsung» uchun mos topilma: «Samsung S23 topildi»'))
    await waitFor(() => expect(router.state.location.pathname).toBe('/matches/m1'))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/me/notifications/read')!.body).toEqual({ ids: ['n1'] })
  })
})

describe('My matches', () => {
  it('lists suggestions and the hidden tab', async () => {
    mockApi({
      ...signedIn,
      'GET /api/v1/me/matches': ({ url }) =>
        json(200, { items: url.searchParams.get('view') === 'hidden' ? [] : [makeMatch()] }),
    })
    const user = userEvent.setup()
    renderApp('/account/matches')
    expect(await screen.findByText('Samsung S23 topildi')).toBeInTheDocument()
    expect(screen.getByText(/«Qora Samsung telefon» uchun/)).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: 'Yashirilganlar' }))
    expect(await screen.findByText('Yashirilgan moslik yo‘q')).toBeInTheDocument()
  })
})
