import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ME, authResponse, json, makeClaim, makePayment, makeReward, mockApi } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

const signedIn = (user: Record<string, unknown> = ME) => ({ 'POST /api/v1/auth/refresh': () => json(200, authResponse('t', user as typeof ME)) })
const approved = (role: 'claimant' | 'finder') =>
  makeClaim({ status: 'approved', role, flags: [], expires_at: null, can: { approve: false, reject: false, ask: false, answer: false, cancel: false, dispute: true } })
const R = '/api/v1/claims/c1/reward'

afterEach(() => vi.unstubAllGlobals())

describe('Reward negotiation', () => {
  it('lets the owner offer a whole-so‘m amount and refuses card numbers in the note', async () => {
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('claimant')),
      [`GET ${R}`]: () => json(200, makeReward({ can: { offer: true, accept: false, waive: false, cancel: false, pay: false } })),
      [`POST ${R}/offers`]: ({ body }) => {
        const b = body as { amount: number; note?: string }
        if (b.note?.includes('8600')) return json(422, { error: { code: 'validation_failed', message: 'x', fields: { note: 'Karta yoki telefon raqamini yozmang' } } })
        return json(200, makeReward({ status: 'negotiating', amount: b.amount, proposed_by: 'owner', rounds: 1, commission: b.amount / 10, finder_amount: (b.amount * 9) / 10,
          can: { offer: true, accept: false, waive: false, cancel: true, pay: false } }))
      },
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    expect(within(panel).getByText(/mukofot taklif qiling/)).toBeInTheDocument()
    expect(within(panel).getByText(/Karta raqami yoki telefoningizni yozmang/)).toBeInTheDocument()

    const amount = within(panel).getByLabelText('Mukofot summasi (so‘m)')
    await user.type(amount, '500')
    await user.click(within(panel).getByRole('button', { name: 'Taklif yuborish' }))
    expect(within(panel).getByRole('alert')).toHaveTextContent(/1 000 so'm – 50 000 000 so'm/)
    expect(api.count(`POST ${R}/offers`)).toBe(0)

    await user.clear(amount)
    await user.type(amount, '150000')
    expect(amount).toHaveValue('150 000')
    await user.type(within(panel).getByLabelText('Izoh (ixtiyoriy)'), '8600 1234 5678 9012')
    await user.click(within(panel).getByRole('button', { name: 'Taklif yuborish' }))
    expect(await within(panel).findByRole('alert')).toHaveTextContent('Karta yoki telefon raqamini yozmang')

    await user.clear(within(panel).getByLabelText('Izoh (ixtiyoriy)'))
    await user.click(within(panel).getByRole('button', { name: 'Taklif yuborish' }))
    await waitFor(() => expect(api.count(`POST ${R}/offers`)).toBe(2))
    expect(api.calls.filter((c) => c.key === `POST ${R}/offers`)[1].body).toEqual({ amount: 15_000_000 })
    expect(await within(panel).findByText('Sizning taklifingiz')).toBeInTheDocument()
    expect(within(panel).getByText('Ikkinchi tomon javobini kutyapmiz.')).toBeInTheDocument()
  })

  it('shows the finder the 10% breakdown and accepts the exact amount', async () => {
    const offer = makeReward({
      role: 'finder', status: 'negotiating', amount: 10_000_000, proposed_by: 'owner', rounds: 1, commission: 1_000_000, finder_amount: 9_000_000,
      can: { offer: true, accept: true, waive: true, cancel: false, pay: false },
    })
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('finder')),
      [`GET ${R}`]: () => json(200, offer),
      [`POST ${R}/accept`]: () => json(200, { ...offer, status: 'agreed', agreed_at: '2026-12-31T10:00:00Z', can: { offer: false, accept: false, waive: true, cancel: false, pay: false } }),
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    expect(within(panel).getByText('Buyum egasi taklifi')).toBeInTheDocument()
    expect(within(panel).getByText('Platforma komissiyasi (10%)')).toBeInTheDocument()
    expect(within(panel).getByText("− 10 000 so'm")).toBeInTheDocument()
    expect(within(panel).getByText("90 000 so'm")).toBeInTheDocument()
    expect(within(panel).getByRole('button', { name: 'Qarshi taklif' })).toBeInTheDocument()

    await user.click(within(panel).getByRole('button', { name: "Qabul qilish — 100 000 so'm" }))
    await waitFor(() => expect(api.count(`POST ${R}/accept`)).toBe(1))
    expect(api.calls.find((c) => c.key === `POST ${R}/accept`)!.body).toEqual({ amount: 10_000_000 })
    expect(await within(panel).findByText('Buyum egasining to‘lovi kutilmoqda.')).toBeInTheDocument()
  })

  it('lets the finder return the item for free after confirming', async () => {
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('finder')),
      [`GET ${R}`]: () => json(200, makeReward({ role: 'finder', can: { offer: false, accept: false, waive: true, cancel: false, pay: false } })),
      [`POST ${R}/waive`]: () => json(200, makeReward({ role: 'finder', status: 'free', id: 'r1' })),
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    await user.click(within(panel).getByRole('button', { name: 'Bepul qaytaraman' }))
    const dialog = await screen.findByRole('alertdialog')
    expect(within(dialog).getByText(/ortga qaytarib bo‘lmaydi/)).toBeInTheDocument()
    await user.click(within(dialog).getByRole('button', { name: 'Bepul qaytaraman' }))
    await waitFor(() => expect(api.count(`POST ${R}/waive`)).toBe(1))
    expect(await within(panel).findByText(/mukofotsiz qaytaradi/)).toBeInTheDocument()
  })
})

describe('Paying', () => {
  it('sends the owner to the Payme checkout', async () => {
    const assign = vi.fn()
    vi.stubGlobal('location', { ...window.location, assign })
    const agreed = makeReward({ status: 'agreed', amount: 10_000_000, proposed_by: 'owner', commission: 1_000_000, finder_amount: 9_000_000,
      can: { offer: false, accept: false, waive: false, cancel: true, pay: true } })
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('claimant')),
      [`GET ${R}`]: () => json(200, agreed),
      [`POST ${R}/payments`]: () => json(201, { payment: makePayment(), checkout_url: 'https://checkout.test.paycom.uz/abc' }),
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    expect(within(panel).getByText(/Sinov rejimi/)).toBeInTheDocument()
    await user.click(within(panel).getByRole('button', { name: "Payme orqali to‘lash — 100 000 so'm" }))
    await waitFor(() => expect(assign).toHaveBeenCalledWith('https://checkout.test.paycom.uz/abc'))
    expect(api.count(`POST ${R}/payments`)).toBe(1)
  })

  it('live payments: no sandbox note; the owner gets the fiscal receipt link', async () => {
    const receipt = 'https://ofd.soliq.uz/check?t=EP1&r=91'
    mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('claimant')),
      [`GET ${R}`]: () => json(200, makeReward({ status: 'paid', amount: 10_000_000, commission: 1_000_000, finder_amount: 9_000_000, payments_sandbox: false,
        payment: makePayment({ status: 'paid', payout_status: 'pending_payout', paid_at: '2026-12-31T10:05:00Z', receipt_url: receipt }) })),
    })
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    const link = within(panel).getByRole('link', { name: 'Fiskal chek' })
    expect(link).toHaveAttribute('href', receipt)
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
    expect(within(panel).queryByText(/Sinov rejimi/)).not.toBeInTheDocument()
  })

  it('explains when online payment is not enabled', async () => {
    mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('claimant')),
      [`GET ${R}`]: () => json(200, makeReward({ status: 'agreed', amount: 10_000_000, commission: 1_000_000, finder_amount: 9_000_000, payments_enabled: false,
        can: { offer: false, accept: false, waive: false, cancel: true, pay: false } })),
    })
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    expect(within(panel).getByText(/Onlayn to‘lov hozircha yoqilmagan/)).toBeInTheDocument()
    expect(within(panel).queryByRole('button', { name: /Payme/ })).not.toBeInTheDocument()
  })

  it('tells the finder their share is held until payouts are approved', async () => {
    mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, approved('finder')),
      [`GET ${R}`]: () => json(200, makeReward({ role: 'finder', status: 'paid', amount: 10_000_000, commission: 1_000_000, finder_amount: 9_000_000,
        payment: makePayment({ role: 'payee', status: 'paid', payout_status: 'pending_payout', paid_at: '2026-12-31T10:05:00Z' }) })),
    })
    renderApp('/claims/c1')
    const panel = await screen.findByRole('region', { name: /Mukofot/ })
    expect(within(panel).getByText("Mukofot to‘landi. Sizning ulushingiz: 90 000 so'm")).toBeInTheDocument()
    expect(within(panel).getByText(/qonuniy model tasdiqlangach/)).toBeInTheDocument()
  })

  it('waits on the return page until Payme confirms', async () => {
    let status = 'pending'
    mockApi({ ...signedIn(), 'GET /api/v1/payments/p1': () => json(200, makePayment({ status })) })
    renderApp('/payments/p1')
    expect(await screen.findByText(/Payme natijasini kutyapmiz/)).toBeInTheDocument()
    status = 'paid'
    expect(await screen.findByText("To‘lov muvaffaqiyatli! 100 000 so'm qabul qilindi.", {}, { timeout: 8000 })).toBeInTheDocument()
   }, 10_000)

  it('lists payment history with roles', async () => {
    mockApi({
      ...signedIn(),
      'GET /api/v1/me/payments': () => json(200, { items: [makePayment({ status: 'paid', payout_status: 'pending_payout' }), makePayment({ id: 'p2', role: 'payee', status: 'refunded' })] }),
    })
    renderApp('/account/payments')
    expect(await screen.findByText('Siz to‘lovchi')).toBeInTheDocument()
    expect(screen.getByText('Sizga')).toBeInTheDocument()
    expect(screen.getByText('To‘lab berish kutilmoqda')).toBeInTheDocument()
    expect(screen.getByText('Qaytarilgan')).toBeInTheDocument()
  })
})

describe('Staff payments', () => {
  it('lets only admins change the commission; moderators request refunds', async () => {
    const api = mockApi({
      ...signedIn({ ...ME, role: 'moderator' }),
      'GET /api/v1/admin/settings/commission': () => json(200, { bps: 1000 }),
      'GET /api/v1/admin/payments': () => json(200, { items: [makePayment({ role: 'staff', status: 'paid', payout_status: 'pending_payout' })], page: 1, has_more: false }),
      'POST /api/v1/admin/payments/p1/refund-request': () => json(200, makePayment({ role: 'staff', status: 'refund_requested' })),
    })
    const user = userEvent.setup()
    renderApp('/admin/payments')
    expect(await screen.findByLabelText('Foiz (0–30)')).toBeDisabled()
    expect(screen.getByText('Faqat administrator o‘zgartira oladi')).toBeInTheDocument()
    await user.click(await screen.findByRole('button', { name: 'Qaytarishni so‘rash' }))
    await user.type(screen.getByLabelText(/Sabab/), 'Firibgarlik tasdiqlandi')
    await user.click(screen.getByRole('button', { name: 'Qaytarishni so‘rash' }))
    await waitFor(() => expect(api.count('POST /api/v1/admin/payments/p1/refund-request')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/admin/payments/p1/refund-request')!.body).toEqual({ reason: 'Firibgarlik tasdiqlandi' })
  })

  it('saves a new rate for admins in basis points', async () => {
    const api = mockApi({
      ...signedIn({ ...ME, role: 'admin' }),
      'GET /api/v1/admin/settings/commission': () => json(200, { bps: 1000 }),
      'GET /api/v1/admin/payments': () => json(200, { items: [], page: 1, has_more: false }),
      'PUT /api/v1/admin/settings/commission': ({ body }) => json(200, body),
    })
    const user = userEvent.setup()
    renderApp('/admin/payments')
    const input = await screen.findByLabelText('Foiz (0–30)')
    await waitFor(() => expect(input).toHaveValue('10'))
    await user.clear(input)
    await user.type(input, '12.5')
    await user.click(screen.getByRole('button', { name: 'Saqlash' }))
    await waitFor(() => expect(api.count('PUT /api/v1/admin/settings/commission')).toBe(1))
    expect(api.calls.find((c) => c.key === 'PUT /api/v1/admin/settings/commission')!.body).toEqual({ bps: 1250 })
  })
})
