import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { json, makeListing, mockApi, page } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

function mockMeta(ok = true) {
  return mockApi(ok ? {} : { 'GET /api/v1/meta': () => json(503) })
}

describe('HomePage', () => {
  it('renders every landing section', () => {
    mockMeta()
    renderApp('/')
    expect(screen.getByRole('heading', { level: 1, name: /Topamiz/i })).toBeInTheDocument()
    expect(screen.getByRole('search', { name: /qidirish/i })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /yo‘qotdingizmi\?/i })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /topib oldingizmi/i })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /To‘rt qadamda/i })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /Nimani qidiryapsiz/i })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /Yaqinda qo‘shilganlar/i })).toBeInTheDocument()
    expect(screen.getByRole('contentinfo')).toBeInTheDocument()
  })

  it('shows the latest real listings and filters them by kind', async () => {
    const api = mockApi({
      'GET /api/v1/listings': ({ url }) =>
        json(200, page(url.searchParams.get('kind') === 'found' ? [makeListing({ id: 'f1', kind: 'found', title: 'Kalitlar' })] : [makeListing()])),
    })
    const user = userEvent.setup()
    renderApp('/')
    expect(await screen.findByRole('link', { name: /Qora Samsung telefon/ })).toHaveAttribute('href', '/listings/l1')
    await user.click(screen.getByRole('tab', { name: 'Topilgan' }))
    expect(await screen.findByRole('link', { name: /Kalitlar/ })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /Qora Samsung/ })).not.toBeInTheDocument()
    expect(api.calls.some((c) => c.key === 'GET /api/v1/listings')).toBe(true)
  })

  it('invites the first post when there are no listings yet', async () => {
    mockMeta()
    renderApp('/')
    expect(await screen.findByText('Hali e’lonlar yo‘q')).toBeInTheDocument()
  })

  it('lists categories from the API, linking to filtered feeds', async () => {
    mockMeta()
    renderApp('/')
    expect(await screen.findByRole('link', { name: 'Hamyonlar' })).toHaveAttribute('href', '/lost?category=wallets')
  })

  it('search navigates to the selected listing type with query params', async () => {
    mockMeta()
    const user = userEvent.setup()
    const { router } = renderApp('/')
    const form = screen.getByRole('search')
    await user.click(within(form).getByRole('radio', { name: 'Topilganlar' }))
    await user.type(within(form).getByPlaceholderText(/qora iPhone/i), 'qora hamyon')
    await within(form).findByRole('option', { name: 'Xorazm viloyati' })
    await user.selectOptions(within(form).getByRole('combobox'), 'khorezm')
    await user.click(within(form).getByRole('button', { name: /Qidirish/ }))
    expect(router.state.location.pathname).toBe('/found')
    expect(new URLSearchParams(router.state.location.search).get('q')).toBe('qora hamyon')
    expect(new URLSearchParams(router.state.location.search).get('region')).toBe('khorezm')
  })

  it('shows API status from /api/v1/meta', async () => {
    mockMeta()
    renderApp('/')
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('v1.2.3'))
  })

  it('shows API outage gracefully', async () => {
    mockMeta(false)
    renderApp('/')
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent(/aloqa yo‘q/))
  })
})

describe('routing', () => {
  it('renders the 404 page for unknown routes', () => {
    mockMeta()
    renderApp('/no-such-page')
    expect(screen.getByRole('heading', { name: /yo‘qolib qolibdi/ })).toBeInTheDocument()
  })
})
