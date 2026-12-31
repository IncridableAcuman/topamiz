import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ME, authResponse, json, makeClaim, makeListing, mockApi } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

const signedIn = (user: Record<string, unknown> = ME) => ({ 'POST /api/v1/auth/refresh': () => json(200, authResponse('t', user as typeof ME)) })
const found = makeListing({ id: 'f1', kind: 'found', title: 'Samsung S23 topildi' })

describe('Claim form', () => {
  it('validates, links the suggested lost listing and submits the answers', async () => {
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/listings/f1': () => json(200, found),
      'GET /api/v1/listings/f1/claim-eligibility': () =>
        json(200, {
          can_claim: true,
          questions: ['G‘ilof qanday rangda?', 'Ekran fonida nima bor?'],
          lost_listings: [
            { id: 'l9', title: 'Boshqa e’lon', score: null },
            { id: 'l1', title: 'Qora Samsung telefon', score: 82 },
          ],
        }),
      'POST /api/v1/listings/f1/claims': () => json(201, makeClaim({ role: 'claimant', flags: [] })),
      'GET /api/v1/claims/c1': () => json(200, makeClaim({ role: 'claimant', flags: [] })),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/listings/f1/claim?lost=l1')
    expect(await screen.findByRole('heading', { name: 'Egalik arizasi' })).toBeInTheDocument()
    // The listing suggested by the match page is preselected.
    expect(screen.getByRole('radio', { name: /Qora Samsung telefon/ })).toBeChecked()

    await user.click(screen.getByRole('button', { name: 'Arizani yuborish' }))
    expect(screen.getAllByText('Javob bering')).toHaveLength(2)
    expect(screen.getByText('Kamida 20 belgi yozing')).toBeInTheDocument()
    expect(api.count('POST /api/v1/listings/f1/claims')).toBe(0)

    await user.type(screen.getByLabelText(/G‘ilof qanday rangda/), 'Ko‘k silikon')
    await user.type(screen.getByLabelText(/Ekran fonida/), 'Mushuk')
    await user.type(screen.getByLabelText('Buyum tavsifi va dalil'), 'Orqasida yulduzcha stiker bor, chekim ham saqlangan.')
    await user.click(screen.getByRole('checkbox'))
    await user.click(screen.getByRole('button', { name: 'Arizani yuborish' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/claims/c1'))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/listings/f1/claims')!.body).toEqual({
      answers: ['Ko‘k silikon', 'Mushuk'],
      proof: 'Orqasida yulduzcha stiker bor, chekim ham saqlangan.',
      lost_listing_id: 'l1',
    })
  })

  it('explains why a claim is not possible and links to the open claim', async () => {
    mockApi({
      ...signedIn(),
      'GET /api/v1/listings/f1': () => json(200, found),
      'GET /api/v1/listings/f1/claim-eligibility': () => json(200, { can_claim: false, reason: 'claim_exists', open_claim_id: 'c1', questions: [], lost_listings: [] }),
    })
    renderApp('/listings/f1/claim')
    expect(await screen.findByText('Sizda bu buyum bo‘yicha ochiq ariza bor.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Arizamni ko‘rish' })).toHaveAttribute('href', '/claims/c1')
  })
})

describe('Claim detail — finder', () => {
  it('shows answers next to the finder’s secret, warnings, and approves', async () => {
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, makeClaim()),
      'POST /api/v1/claims/c1/approve': () =>
        json(200, makeClaim({ status: 'approved', expires_at: null, can: { approve: false, reject: false, ask: false, answer: false, cancel: false, dispute: true } })),
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    expect(await screen.findByText('Topilmangizga ariza')).toBeInTheDocument()
    expect(screen.getByText('Ko‘k silikon')).toBeInTheDocument()
    expect(screen.getByText('Sizning maxfiy belgilaringiz')).toBeInTheDocument()
    expect(screen.getByText('Orqasida yulduzcha stiker')).toBeInTheDocument()
    expect(screen.getByText('Akkaunt yaqinda yaratilgan')).toBeInTheDocument()
    expect(screen.getByText(/Algoritm mosligi: 82%/)).toBeInTheDocument()
    expect(screen.getByText(/egalikni isbotlamaydi/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Tasdiqlash' }))
    const dialog = await screen.findByRole('alertdialog')
    await user.type(within(dialog).getByLabelText('Izoh (ixtiyoriy)'), 'Javoblar to‘g‘ri')
    await user.click(within(dialog).getByRole('button', { name: 'Tasdiqlash' }))
    await waitFor(() => expect(api.count('POST /api/v1/claims/c1/approve')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/claims/c1/approve')!.body).toEqual({ note: 'Javoblar to‘g‘ri' })
    expect(await screen.findByText(/Siz bu arizani tasdiqladingiz/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Nizo ochish/ })).toBeInTheDocument()
  })

  it('rejects with a reason and asks follow-up questions', async () => {
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () => json(200, makeClaim()),
      'POST /api/v1/claims/c1/reject': () => json(200, makeClaim({ status: 'rejected', decision_reason: 'insufficient_proof', can: { approve: false, reject: false, ask: false, answer: false, cancel: false, dispute: true } })),
      'POST /api/v1/claims/c1/questions': () => json(200, makeClaim({ status: 'info_requested' })),
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    await user.click(await screen.findByRole('button', { name: 'Qo‘shimcha savol' }))
    let dialog = await screen.findByRole('alertdialog')
    const send = within(dialog).getByRole('button', { name: 'Yuborish' })
    expect(send).toBeDisabled()
    await user.type(within(dialog).getByPlaceholderText(/stiker bor/), 'Qopqoqda nima yozilgan?')
    await user.click(send)
    await waitFor(() => expect(api.count('POST /api/v1/claims/c1/questions')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/claims/c1/questions')!.body).toEqual({ questions: ['Qopqoqda nima yozilgan?'] })

    await user.click(await screen.findByRole('button', { name: 'Rad etish' }))
    dialog = await screen.findByRole('alertdialog')
    await user.click(within(dialog).getByRole('radio', { name: 'Dalil yetarli emas' }))
    await user.click(within(dialog).getByRole('button', { name: 'Rad etish' }))
    await waitFor(() => expect(api.count('POST /api/v1/claims/c1/reject')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/claims/c1/reject')!.body).toEqual({ reason: 'insufficient_proof', note: '' })
    expect(await screen.findByText('Dalil yetarli emas')).toBeInTheDocument()
  })
})

describe('Claim detail — claimant', () => {
  const asClaimant = (over: Record<string, unknown> = {}) =>
    makeClaim({
      role: 'claimant',
      flags: [],
      listing: makeListing({ id: 'f1', kind: 'found', title: 'Samsung S23 topildi' }),
      can: { approve: false, reject: false, ask: false, answer: false, cancel: true, dispute: false },
      ...over,
    })

  it('hides warnings, answers follow-ups and cancels', async () => {
    const followUp = { position: 1, round: 1, question: 'Qopqoqda nima yozilgan?', answer: null, asked_at: '2026-12-30T11:00:00Z', answered_at: null }
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () =>
        json(200, asClaimant({ status: 'info_requested', questions: [...makeClaim().questions, followUp], can: { approve: false, reject: false, ask: false, answer: true, cancel: true, dispute: false } })),
      'POST /api/v1/claims/c1/answers': () => json(200, asClaimant()),
      'POST /api/v1/claims/c1/cancel': () => json(200, asClaimant({ status: 'cancelled', can: { approve: false, reject: false, ask: false, answer: false, cancel: false, dispute: false } })),
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    expect(await screen.findByText('Sizning arizangiz')).toBeInTheDocument()
    expect(screen.queryByText('E’tibor bering')).not.toBeInTheDocument()
    expect(screen.queryByText('Sizning maxfiy belgilaringiz')).not.toBeInTheDocument()
    expect(screen.getByText(/qo‘shimcha savol berdi — javob bering/)).toBeInTheDocument()

    const form = screen.getByRole('heading', { name: 'Qo‘shimcha savollarga javob bering' }).closest('form')!
    await user.type(within(form).getByLabelText('Qopqoqda nima yozilgan?'), 'TOPAMIZ')
    await user.click(within(form).getByRole('button', { name: 'Javoblarni yuborish' }))
    await waitFor(() => expect(api.count('POST /api/v1/claims/c1/answers')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/claims/c1/answers')!.body).toEqual({ answers: [{ position: 1, answer: 'TOPAMIZ' }] })

    await user.click(await screen.findByRole('button', { name: 'Arizani bekor qilish' }))
    const dialog = await screen.findByRole('alertdialog')
    await user.click(within(dialog).getByRole('button', { name: 'Arizani bekor qilish' }))
    expect(await screen.findAllByText('Bekor qilindi')).not.toHaveLength(0)
  })

  it('opens a dispute on a rejected claim and tracks it', async () => {
    let disputes: unknown[] = []
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/claims/c1': () =>
        json(200, asClaimant({ status: 'rejected', decision_reason: 'wrong_answers', disputes, can: { approve: false, reject: false, ask: false, answer: false, cancel: false, dispute: disputes.length === 0 } })),
      'POST /api/v1/claims/c1/disputes': ({ body }) => {
        disputes = [{ id: 'd1', claim_id: 'c1', opener_role: 'claimant', mine: true, reason: 'wrongly_rejected', description: (body as { description: string }).description, status: 'open', outcome: null, resolution: null, resolved_at: null, created_at: '2026-12-31T10:00:00Z', updated_at: '2026-12-31T10:00:00Z' }]
        return json(201, disputes[0])
      },
    })
    const user = userEvent.setup()
    renderApp('/claims/c1')
    await user.click(await screen.findByRole('button', { name: /Nizo ochish/ }))
    const dialog = await screen.findByRole('alertdialog')
    expect(within(dialog).queryByRole('radio', { name: 'Ariza beruvchi egasi emas' })).not.toBeInTheDocument()
    const send = within(dialog).getByRole('button', { name: 'Nizoni yuborish' })
    await user.type(within(dialog).getByLabelText('Batafsil'), 'Qisqa')
    expect(send).toBeDisabled()
    await user.type(within(dialog).getByLabelText('Batafsil'), ' — chek va quti menda, javoblarim to‘g‘ri edi.')
    await user.click(send)
    await waitFor(() => expect(api.count('POST /api/v1/claims/c1/disputes')).toBe(1))
    expect(await screen.findByText('Nizo holati')).toBeInTheDocument()
    expect(screen.getByText('Ochiq')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Nizo ochish/ })).not.toBeInTheDocument()
  })
})

describe('Finder panel and lists', () => {
  it('lets the finder set verification questions on their found listing', async () => {
    const api = mockApi({
      ...signedIn(),
      'GET /api/v1/listings/f1': () => json(200, makeListing({ id: 'f1', kind: 'found', is_owner: true, private_details: 'Stiker' })),
      'GET /api/v1/listings/f1/claims': () => json(200, { items: [makeClaim()] }),
      'PUT /api/v1/listings/f1/questions': ({ body }) => json(200, body),
    })
    const user = userEvent.setup()
    renderApp('/listings/f1')
    expect(await screen.findByRole('heading', { name: /Egalik arizalari/ })).toBeInTheDocument()
    expect(await screen.findByText(/Ali V\. dan/)).toBeInTheDocument()
    await user.click(await screen.findByRole('button', { name: 'Savol qo‘shish' }))
    await user.type(screen.getByPlaceholderText(/ekran fonida nima/i), 'Ekran fonida nima bor?')
    await user.click(screen.getByRole('button', { name: 'Saqlash' }))
    await waitFor(() => expect(api.count('PUT /api/v1/listings/f1/questions')).toBe(1))
    expect(api.calls.find((c) => c.key === 'PUT /api/v1/listings/f1/questions')!.body).toEqual({ questions: ['Ekran fonida nima bor?'] })
  })

  it('shows received and sent claims', async () => {
    mockApi({
      ...signedIn(),
      'GET /api/v1/me/claims': ({ url }) =>
        json(200, { items: url.searchParams.get('role') === 'received' ? [makeClaim()] : [] }),
    })
    const user = userEvent.setup()
    renderApp('/account/claims')
    expect(await screen.findByText('Samsung S23 topildi')).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: 'Yuborilgan' }))
    expect(await screen.findByText('Siz hali ariza yubormagansiz')).toBeInTheDocument()
  })
})

describe('Staff', () => {
  it('blocks regular users', async () => {
    mockApi(signedIn())
    renderApp('/admin/disputes')
    expect(await screen.findByText('Bu sahifa faqat moderatorlar uchun')).toBeInTheDocument()
  })

  it('lets moderators investigate and resolve a dispute', async () => {
    const dispute = { id: 'd1', claim_id: 'c1', opener_role: 'claimant', mine: false, reason: 'wrongly_rejected', description: 'Chek menda bor, javoblar to‘g‘ri.', status: 'open', outcome: null, resolution: null, resolved_at: null, created_at: '2026-12-31T10:00:00Z', updated_at: '2026-12-31T10:00:00Z' }
    const claim = makeClaim({ role: 'staff', status: 'rejected', can: { approve: false, reject: false, ask: false, answer: false, cancel: false, dispute: false } })
    let state: Record<string, unknown> = { dispute, claim }
    const api = mockApi({
      ...signedIn({ ...ME, role: 'moderator' }),
      'GET /api/v1/admin/disputes': () => json(200, { items: [dispute], page: 1, has_more: false }),
      'GET /api/v1/admin/claims/flagged': () => json(200, { items: [] }),
      'GET /api/v1/admin/disputes/d1': () => json(200, state),
      'POST /api/v1/admin/disputes/d1/resolve': () => {
        state = { dispute: { ...dispute, status: 'resolved', outcome: 'overturned', resolution: 'Chek tasdiqladi.' }, claim: { ...claim, status: 'approved' } }
        return json(200, state)
      },
    })
    const user = userEvent.setup()
    renderApp('/admin/disputes')
    await user.click(await screen.findByRole('link', { name: /Arizam noto‘g‘ri rad etildi/ }))
    expect(await screen.findByText(/audit jurnaliga yozildi/)).toBeInTheDocument()
    expect(screen.getByText('Topgan insonning maxfiy belgilari')).toBeInTheDocument()
    await user.click(screen.getByRole('radio', { name: /Qarorni bekor qilish/ }))
    await user.type(screen.getByLabelText(/Xulosa/), 'Chek tasdiqladi.')
    await user.click(screen.getByRole('button', { name: 'Qarorni saqlash' }))
    await waitFor(() => expect(api.count('POST /api/v1/admin/disputes/d1/resolve')).toBe(1))
    expect(api.calls.find((c) => c.key === 'POST /api/v1/admin/disputes/d1/resolve')!.body).toEqual({ outcome: 'overturned', resolution: 'Chek tasdiqladi.' })
    expect(await screen.findByText('Qaror bekor qilindi')).toBeInTheDocument()
  })
})

describe('Claim notifications', () => {
  it('opens the claim from the bell', async () => {
    const n = { id: 'n1', kind: 'claim.new', read: false, created_at: '2026-12-30T10:00:00Z', data: { claim_id: 'c1', listing_id: 'f1', listing_title: 'Samsung S23 topildi' } }
    mockApi({
      ...signedIn(),
      'GET /api/v1/me/notifications/unread-count': () => json(200, { unread: 1 }),
      'GET /api/v1/me/notifications': () => json(200, { items: [n], page: 1, has_more: false, unread: 1 }),
      'POST /api/v1/me/notifications/read': () => new Response(null, { status: 204 }),
      'GET /api/v1/claims/c1': () => json(200, makeClaim()),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/')
    await user.click((await screen.findAllByRole('button', { name: /Bildirishnomalar: 1 ta yangi/ }))[0])
    await user.click(await screen.findByText('«Samsung S23 topildi» topilmangizga egalik arizasi keldi'))
    await waitFor(() => expect(router.state.location.pathname).toBe('/claims/c1'))
  })
})
