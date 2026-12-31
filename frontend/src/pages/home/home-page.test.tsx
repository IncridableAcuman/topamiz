import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { renderApp } from '@/test/render'

function mockMeta(ok = true) {
  return vi.spyOn(globalThis, 'fetch').mockImplementation(async () =>
    ok
      ? new Response(JSON.stringify({ name: 'TOPAMIZ', version: '1.2.3', region: 'UZ', currency: 'UZS', locales: ['uz'] }), { status: 200 })
      : new Response('', { status: 503 }),
  )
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

  it('marks sample listings and filters them by kind', async () => {
    mockMeta()
    const user = userEvent.setup()
    renderApp('/')
    const all = screen.getAllByText('Namuna').length
    expect(all).toBeGreaterThan(0)
    await user.click(screen.getByRole('tab', { name: 'Topilgan' }))
    const filtered = screen.getAllByRole('article')
    expect(filtered.length).toBeLessThan(all)
    filtered.forEach((card) => expect(within(card).getByText('Topilgan')).toBeInTheDocument())
  })

  it('search navigates to the selected listing type with query params', async () => {
    mockMeta()
    const user = userEvent.setup()
    const { router } = renderApp('/')
    const form = screen.getByRole('search')
    await user.click(within(form).getByRole('radio', { name: 'Topilganlar' }))
    await user.type(within(form).getByPlaceholderText(/qora iPhone/i), 'qora hamyon')
    await user.selectOptions(within(form).getByRole('combobox'), 'xorazm')
    await user.click(within(form).getByRole('button', { name: /Qidirish/ }))
    expect(router.state.location.pathname).toBe('/found')
    expect(new URLSearchParams(router.state.location.search).get('q')).toBe('qora hamyon')
    expect(new URLSearchParams(router.state.location.search).get('region')).toBe('xorazm')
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
