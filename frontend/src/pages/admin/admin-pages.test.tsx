import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { precision } from '@/features/admin/types'
import { ME, authResponse, json, makeListing, mockApi } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

const as = (role: string) => ({ 'POST /api/v1/auth/refresh': () => json(200, authResponse('t', { ...ME, role } as typeof ME)) })

const dashboard = {
  users: { total: 120, new_7d: 9, suspended: 1, blocked: 2, staff: 3 },
  listings: { active_lost: 40, active_found: 31, returned: 12, removed: 4, new_7d: 15, reported: 2, open_appeals: 1 },
  claims: { open_claims: 7, approved: 20, flagged: 1, open_disputes: 3 },
  payments: { paid: 5, paid_amount: 25_000_000, commission: 2_500_000, pending_payout: 4_500_000, refund_requested: 0 },
  messaging: { conversations: 18, messages_7d: 210, open_reports: 1, handovers_completed: 9, handovers_stalled: 0 },
}
const quality = { buckets: [{ from: 70, suggestions: 10, confirmed: 4, reported: 1 }], reasons: [], weights: { category: 20 }, min_score: 40, email_score: 70 }

describe('precision', () => {
  it('is the confirmed share of suggestions, or null without data', () => {
    expect(precision({ suggestions: 10, confirmed: 4 })).toBe(40)
    expect(precision({ suggestions: 0, confirmed: 0 })).toBeNull()
  })
})

describe('Admin panel', () => {
  it('shows queues and counts; the audit tab is for admins only', async () => {
    mockApi({
      ...as('moderator'),
      'GET /api/v1/admin/dashboard': () => json(200, dashboard),
      'GET /api/v1/admin/matching/quality': () => json(200, quality),
      'GET /api/v1/admin/handovers/stalled': () => json(200, { items: [] }),
    })
    renderApp('/admin')
    expect(await screen.findByRole('heading', { name: 'Boshqaruv paneli' })).toBeInTheDocument()
    expect(await screen.findByRole('link', { name: /E’lon shikoyatlari\s*2/ })).toHaveAttribute('href', '/admin/reports')
    expect(screen.getByRole('link', { name: /Ochiq nizolar\s*3/ })).toBeInTheDocument()
    expect(await screen.findByText('40%')).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Audit jurnali' })).not.toBeInTheDocument()
  })

  it('lets a moderator remove a reported listing with a reason', async () => {
    const listing = makeListing({ id: 'l1', kind: 'found', title: 'Shubhali e’lon' })
    let state = {
      listing,
      reports: [{ id: 'r1', reporter_id: 'u2', reason: 'scam', note: 'Pul so‘rayapti', status: 'open', created_at: '2026-12-31T10:00:00Z', reviewed_at: null }],
    }
    const api = mockApi({
      ...as('moderator'),
      'GET /api/v1/admin/listings/reported': () =>
        json(200, { items: [{ listing, reports: 1, reasons: ['scam'], first_at: '2026-12-31T10:00:00Z', last_at: '2026-12-31T10:00:00Z', priority: 3, auto_flagged: false }], page: 1, has_more: false }),
      'GET /api/v1/admin/listings/l1': () => json(200, state),
      'POST /api/v1/admin/listings/l1/remove': () => {
        state = { listing: { ...listing, status: 'removed', removed_reason: 'scam' } as typeof listing, reports: state.reports.map((r) => ({ ...r, status: 'actioned' })) }
        return json(200, state)
      },
    })
    const user = userEvent.setup()
    renderApp('/admin/reports')
    await user.click(await screen.findByRole('link', { name: /Shubhali e’lon/ }))
    expect(await screen.findByText('Pul so‘rayapti')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Olib tashlash' }))
    await user.click(await screen.findByRole('radio', { name: 'Soxta e’lon' }))
    await user.type(screen.getByLabelText('Egasi uchun izoh'), 'Rasm internetdan olingan')
    await user.click(screen.getAllByRole('button', { name: 'Olib tashlash' }).at(-1)!)
    await waitFor(() => expect(api.count('POST /api/v1/admin/listings/l1/remove')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/admin/listings/l1/remove')!.body).toEqual({ reason: 'fake', note: 'Rasm internetdan olingan' })
    expect(await screen.findByRole('button', { name: 'Qayta tiklash' })).toBeInTheDocument()
  })

  it('requires a reason before suspending a user', async () => {
    const u = { id: 'u9', email: 'spam@example.uz', full_name: 'Spam Bot', role: 'user', status: 'active', email_verified: false, phone_verified: false, avatar_url: null, last_login_at: null, created_at: '2026-12-01T10:00:00Z' }
    const api = mockApi({
      ...as('moderator'),
      'GET /api/v1/admin/users': () => json(200, { items: [u], total: 1, page: 1, page_size: 20 }),
      'PATCH /api/v1/admin/users/u9/status': () => json(200, { ...u, status: 'suspended' }),
    })
    const user = userEvent.setup()
    renderApp('/admin/users')
    await user.click(await screen.findByRole('button', { name: 'Boshqarish' }))
    await user.click(await screen.findByRole('radio', { name: 'Vaqtincha to‘xtatish' }))
    // Moderators don't get the role switch.
    expect(screen.queryByRole('radio', { name: 'Admin' })).not.toBeInTheDocument()
    const save = screen.getByRole('button', { name: 'Saqlash' })
    expect(save).toBeDisabled()
    await user.type(screen.getByLabelText('Sabab'), 'Spam e’lonlar')
    await user.click(save)
    await waitFor(() => expect(api.count('PATCH /api/v1/admin/users/u9/status')).toBe(1))
    expect(api.calls.find((c) => c.key === 'PATCH /api/v1/admin/users/u9/status')!.body).toEqual({ status: 'suspended', reason: 'Spam e’lonlar' })
  })
})

describe('Appeals', () => {
  it('a moderator accepts an owner’s appeal; rejecting needs a note', async () => {
    const listing = makeListing({ id: 'l9', title: 'Olib tashlangan hamyon', status: 'removed', removed_reason: 'fake' } as never)
    const appeal = { id: 'a1', listing_id: 'l9', reason: 'Bu haqiqiy e’lon, chekni ko‘rsata olaman', evidence: 'Chek 00123', status: 'open', resolution: null, created_at: '2026-12-31T10:00:00Z', reviewed_at: null }
    let resolved: unknown = null
    mockApi({
      ...as('moderator'),
      'GET /api/v1/admin/appeals': () => json(200, { items: resolved ? [] : [{ ...appeal, listing }], page: 1, has_more: false }),
      'POST /api/v1/admin/appeals/a1/resolve': ({ body }) => {
        resolved = body
        return json(200, { ...appeal, status: 'accepted', listing: { ...listing, status: 'active' } })
      },
    })
    const user = userEvent.setup()
    renderApp('/admin/appeals')
    expect(await screen.findByText('Bu haqiqiy e’lon, chekni ko‘rsata olaman')).toBeInTheDocument()
    expect(screen.getByText(/Chek 00123/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Rad etish' }))
    const dialog = await screen.findByRole('alertdialog')
    expect(within(dialog).getByRole('button', { name: 'Rad etish' })).toBeDisabled()
    await user.click(within(dialog).getByRole('button', { name: 'Bekor qilish' }))
    await user.click(screen.getByRole('button', { name: 'Qabul qilish' }))
    await user.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Qabul qilish' }))
    await waitFor(() => expect(resolved).toEqual({ outcome: 'accepted', note: '' }))
    expect(await screen.findByText('E’tiroz yo‘q')).toBeInTheDocument()
  })
})

describe('Listing report', () => {
  it('lets a signed-in visitor report someone else’s listing', async () => {
    const api = mockApi({
      ...as('user'),
      'GET /api/v1/listings/l2': () => json(200, makeListing({ id: 'l2', title: 'Kalitlar', is_owner: false })),
      'GET /api/v1/listings/l2/similar': () => json(200, { items: [] }),
      'POST /api/v1/listings/l2/report': () => new Response(null, { status: 204 }),
    })
    const user = userEvent.setup()
    renderApp('/listings/l2')
    await user.click(await screen.findByRole('button', { name: 'Shikoyat qilish' }))
    await user.click(await screen.findByRole('radio', { name: 'Telefon yoki kontakt yozilgan' }))
    await user.click(screen.getByRole('button', { name: 'Yuborish' }))
    await waitFor(() => expect(api.count('POST /api/v1/listings/l2/report')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/listings/l2/report')!.body).toEqual({ reason: 'contact_info', note: '' })
  })
})

const system = {
  version: 'v1.2.3', uptime_seconds: 93_780, goroutines: 42, heap_mib: 64.2, sys_mib: 120, gc_cycles: 17,
  db: { max_conns: 10, total_conns: 4, acquired_conns: 1, idle_conns: 3, wait_count: 0, wait_ms_total: 0, ping_ms: 1.4 },
  matching: { pending: 2, retrying: 0, oldest_seconds: 900 },
  payments: { mode: 'live', fiscal_receipt: true, ip_allowlist: false },
}

describe('System page', () => {
  it('shows the instance, database, queue and payment mode to admins; flags what is over the threshold', async () => {
    mockApi({ ...as('admin'), 'GET /api/v1/admin/system': () => json(200, system) })
    renderApp('/admin/system')
    expect(await screen.findByText('v1.2.3')).toBeInTheDocument()
    expect(screen.getByText('1 kun 2 soat')).toBeInTheDocument()
    expect(screen.getByText('1 / 10')).toBeInTheDocument()
    expect(screen.getByText('Haqiqiy pul (live)')).toBeInTheDocument()
    // Oldest queue entry 15 min (> 5 min) and no Payme allowlist are warnings.
    expect(screen.getByText('15 daq')).toHaveClass('text-destructive')
    const allowlist = screen.getByText('Payme IP cheklovi').parentElement!
    expect(within(allowlist).getByText('O‘chiq')).toHaveClass('text-destructive')
  })

  it('is admin only: moderators get no tab and no request', async () => {
    const api = mockApi({ ...as('moderator'), 'GET /api/v1/admin/dashboard': () => json(200, dashboard) })
    renderApp('/admin/system')
    expect(await screen.findByText('Bu sahifa faqat adminlar uchun')).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Tizim' })).not.toBeInTheDocument()
    expect(api.count('GET /api/v1/admin/system')).toBe(0)
  })
})
