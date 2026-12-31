import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ME, apiError, authResponse, json, makeListing, mockApi, page } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

const signedIn = (user = ME) => ({ 'POST /api/v1/auth/refresh': () => json(200, authResponse('t', user)) })

describe('BrowsePage', () => {
  it('reads filters from the URL, sends them to the API and syncs changes back', async () => {
    const api = mockApi({
      'GET /api/v1/listings': ({ url }) =>
        json(200, page(url.searchParams.get('category') === 'wallets' ? [makeListing({ id: 'w', title: 'Jigarrang hamyon' })] : [makeListing()], false)),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/lost?region=khorezm')
    expect(await screen.findByRole('heading', { level: 1, name: /Yo‘qolgan buyumlar/ })).toBeInTheDocument()
    expect(await screen.findByText('Qora Samsung telefon')).toBeInTheDocument()
    expect(screen.getByText('1 ta e’lon')).toBeInTheDocument()
    const first = api.calls.find((c) => c.key === 'GET /api/v1/listings')!
    expect(first).toBeTruthy()

    await user.click(await screen.findByRole('button', { name: 'Hamyonlar' }))
    expect(await screen.findByText('Jigarrang hamyon')).toBeInTheDocument()
    const params = new URLSearchParams(router.state.location.search)
    expect(params.get('category')).toBe('wallets')
    expect(params.get('region')).toBe('khorezm')
    const urls = api.spy.mock.calls.map(([u]) => new URL(String(u))).filter((u) => u.pathname === '/api/v1/listings')
    expect(urls.at(-1)!.searchParams.get('kind')).toBe('lost')
    expect(urls.at(-1)!.searchParams.get('region')).toBe('khorezm')
  })

  it('loads more pages and shows an empty state with a reset', async () => {
    mockApi({
      'GET /api/v1/listings': ({ url }) =>
        url.searchParams.get('q')
          ? json(200, page([]))
          : url.searchParams.get('page') === '2'
            ? json(200, page([makeListing({ id: 'b', title: 'Ikkinchi sahifa' })], false, 2))
            : json(200, page([makeListing()], true)),
    })
    const user = userEvent.setup()
    renderApp('/found')
    expect(await screen.findByText('1+ e’lon')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Yana ko‘rsatish' }))
    expect(await screen.findByText('Ikkinchi sahifa')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Yana ko‘rsatish' })).not.toBeInTheDocument()

    await user.type(screen.getByRole('searchbox'), 'yo‘q narsa')
    expect(await screen.findByText('Hech narsa topilmadi')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Filtrlarni tozalash/ }))
    expect(await screen.findByText('Qora Samsung telefon')).toBeInTheDocument()
  })
})

describe('ListingDetailPage', () => {
  it('shows public details without owner-only data; guests are sent to sign in to claim', async () => {
    mockApi({ 'GET /api/v1/listings/l1': () => json(200, makeListing({ kind: 'found' })) })
    renderApp('/listings/l1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Qora Samsung telefon' })).toBeInTheDocument()
    expect(screen.getByText('Chilonzor metro')).toBeInTheDocument()
    expect(screen.getByText('Vali A.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Bu meniki' })).toHaveAttribute('href', `/login?next=${encodeURIComponent('/listings/l1/claim')}`)
    expect(screen.queryByText(/Maxfiy tasdiqlash/)).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /Tahrirlash/ })).not.toBeInTheDocument()
  })

  it('explains hidden photos for sensitive found items', async () => {
    mockApi({ 'GET /api/v1/listings/l1': () => json(200, makeListing({ kind: 'found', images_hidden: true })) })
    renderApp('/listings/l1')
    expect(await screen.findByText(/faqat topgan insonga ko‘rinadi/)).toBeInTheDocument()
  })

  it('renders a not-found state for missing listings', async () => {
    mockApi({ 'GET /api/v1/listings/nope': () => apiError(404, 'not_found') })
    renderApp('/listings/nope')
    expect(await screen.findByText('E’lon topilmadi')).toBeInTheDocument()
  })

  it('lets the owner see private details and close the listing with a reason', async () => {
    let closedWith: unknown
    const own = makeListing({ is_owner: true, private_details: 'IMEI 4821' })
    mockApi({
      ...signedIn(),
      'GET /api/v1/listings/l1': () => json(200, own),
      'POST /api/v1/listings/l1/close': ({ body }) => {
        closedWith = body
        return json(200, { ...own, status: 'closed', close_reason: 'self_resolved' })
      },
    })
    const user = userEvent.setup()
    renderApp('/listings/l1')
    expect(await screen.findByText('IMEI 4821')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Yopish' }))
    const dialog = await screen.findByRole('alertdialog')
    await user.click(within(dialog).getByRole('radio', { name: 'O‘zim hal qildim' }))
    await user.click(within(dialog).getByRole('button', { name: 'E’lonni yopish' }))
    await waitFor(() => expect(closedWith).toEqual({ reason: 'self_resolved' }))
    expect(await screen.findByText('Bu e’lon yopilgan.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Qayta faollashtirish/ })).toBeInTheDocument()
  })
})

describe('PostListingPage', () => {
  it('asks unverified users to confirm their email first', async () => {
    mockApi({ ...signedIn({ ...ME, email_verified: false }) })
    renderApp('/post')
    expect(await screen.findByRole('heading', { name: 'Avval emailingizni tasdiqlang' })).toBeInTheDocument()
  })

  it('walks through the steps, validates, and publishes with private details', async () => {
    let sent: Record<string, unknown> | undefined
    const api = mockApi({
      ...signedIn(),
      'POST /api/v1/listings': ({ body }) => {
        sent = body as Record<string, unknown>
        return json(201, makeListing({ id: 'new', is_owner: true, kind: 'found', title: 'Kalitlar to‘plami' }))
      },
      'GET /api/v1/listings/new': () => json(200, makeListing({ id: 'new', is_owner: true, kind: 'found', title: 'Kalitlar to‘plami' })),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/post')
    await user.click(await screen.findByRole('button', { name: /Buyum topib oldim/ }))

    // Step 2: validation blocks progress.
    await user.click(screen.getByRole('button', { name: /Davom etish/ }))
    expect(await screen.findByText('Sarlavhani kiriting (kamida 3 belgi)')).toBeInTheDocument()
    expect(screen.getByText('Toifani tanlang', { selector: 'p' })).toBeInTheDocument()

    await user.type(screen.getByLabelText('Sarlavha'), 'Kalitlar to‘plami')
    await screen.findByRole('option', { name: 'Hamyonlar' })
    await user.selectOptions(screen.getByLabelText('Toifa'), 'wallets')
    await user.selectOptions(screen.getByLabelText('Viloyat'), 'tashkent-city')
    // Enter on a middle step advances instead of publishing.
    await user.type(screen.getByLabelText('Aniq joy'), 'Metro{Enter}')
    expect(await screen.findByLabelText('Faqat sizga ko‘rinadi')).toBeInTheDocument()
    expect(api.count('POST /api/v1/listings')).toBe(0)

    await user.type(screen.getByLabelText('Faqat sizga ko‘rinadi'), 'Brelokda qizil yulduz')
    await user.click(screen.getByRole('button', { name: /Davom etish/ }))
    await user.click(await screen.findByRole('button', { name: 'E’lonni joylash' }))

    await waitFor(() => expect(router.state.location.pathname).toBe('/listings/new'))
    expect(sent).toMatchObject({
      kind: 'found',
      title: 'Kalitlar to‘plami',
      category: 'wallets',
      region: 'tashkent-city',
      place: 'Metro',
      private_details: 'Brelokda qizil yulduz',
      color: null,
    })
  })

  it('starts on the details step when the kind comes from the URL', async () => {
    mockApi({ ...signedIn() })
    renderApp('/post?kind=lost')
    expect(await screen.findByLabelText('Qachon yo‘qotdingiz?')).toBeInTheDocument()
  })
})

describe('MyListingsPage', () => {
  it('lists own listings with status filters', async () => {
    mockApi({
      ...signedIn(),
      'GET /api/v1/me/listings': () =>
        json(200, page([makeListing({ is_owner: true }), makeListing({ id: 'c', is_owner: true, status: 'closed', title: 'Eski sumka' })])),
    })
    const user = userEvent.setup()
    renderApp('/account/listings')
    expect(await screen.findByText('Eski sumka')).toBeInTheDocument()
    expect(screen.getByText('Qora Samsung telefon')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Yopilgan/ }))
    expect(screen.queryByText('Qora Samsung telefon')).not.toBeInTheDocument()
    expect(screen.getByText('Eski sumka')).toBeInTheDocument()
  })
})

describe('language sync', () => {
  it('saves a UI language that differs from the account locale', async () => {
    let saved: unknown
    mockApi({
      ...signedIn({ ...ME, locale: 'ru' }),
      'PUT /api/v1/me/locale': ({ body }) => {
        saved = body
        return json(200, { ...ME, locale: 'uz' })
      },
    })
    renderApp('/')
    await waitFor(() => expect(saved).toEqual({ locale: 'uz' }))
  })
})
