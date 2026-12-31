import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { useAuthTransition } from '@/features/auth/transition'
import { apiError, authResponse, json, ME, mockApi } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

/** Records every overlay state ("login:done:Ali", ...) for the duration of a test. */
function recordTransitions() {
  const seen: string[] = []
  const unsub = useAuthTransition.subscribe((s) => {
    if (s.kind) seen.push(`${s.kind}:${s.phase}${s.name ? `:${s.name}` : ''}`)
  })
  return { seen, unsub }
}

describe('LoginPage', () => {
  it('validates fields on the client', async () => {
    mockApi()
    const user = userEvent.setup()
    renderApp('/login')
    await user.click(await screen.findByRole('button', { name: 'Kirish' }))
    expect(await screen.findByText('Emailni kiriting')).toBeInTheDocument()
    expect(screen.getByText('Parolni kiriting')).toBeInTheDocument()
    expect(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
  })

  it('shows the server error for wrong credentials', async () => {
    mockApi({ 'POST /api/v1/auth/login': () => apiError(401, 'invalid_credentials', "Email yoki parol noto'g'ri") })
    const user = userEvent.setup()
    renderApp('/login')
    await user.type(await screen.findByLabelText('Email'), 'ali@topamiz.uz')
    await user.type(screen.getByLabelText('Parol'), 'wrongpass1')
    await user.click(screen.getByRole('button', { name: 'Kirish' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Email yoki parol noto'g'ri")
  })

  it('logs in and returns to the requested page', async () => {
    const m = mockApi({ 'POST /api/v1/auth/login': () => json(200, authResponse()) })
    const user = userEvent.setup()
    const { router } = renderApp('/login?next=%2Faccount%2Fsecurity')
    await user.type(await screen.findByLabelText('Email'), ' ali@topamiz.uz ')
    await user.type(screen.getByLabelText('Parol'), 'parol2026x')
    m.spy.mockClear()
    mockApi({ 'POST /api/v1/auth/login': () => json(200, authResponse()), 'GET /api/v1/auth/sessions': () => json(200, { items: [] }) })
    const t = recordTransitions()
    await user.click(screen.getByRole('button', { name: 'Kirish' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/account/security'))
    expect(await screen.findByRole('heading', { name: 'Ali Valiyev' })).toBeInTheDocument()
    expect(t.seen).toContain('login:done:Ali') // "Xush kelibsiz, Ali!"
    await waitFor(() => expect(screen.queryByTestId('auth-transition')).not.toBeInTheDocument())
    t.unsub()
  })

  it('keeps a signed-in user away from /login and /register', async () => {
    mockApi({ 'POST /api/v1/auth/refresh': () => json(200, authResponse()) })
    const { router } = renderApp('/login')
    await waitFor(() => expect(router.state.location.pathname).toBe('/account'))
    await router.navigate('/register')
    await waitFor(() => expect(router.state.location.pathname).toBe('/account'))
  })

  it('ignores an external ?next= (open redirect)', async () => {
    mockApi({ 'POST /api/v1/auth/login': () => json(200, authResponse()) })
    const user = userEvent.setup()
    const { router } = renderApp('/login?next=https%3A%2F%2Fevil.example')
    await user.type(await screen.findByLabelText('Email'), 'ali@topamiz.uz')
    await user.type(screen.getByLabelText('Parol'), 'parol2026x')
    await user.click(screen.getByRole('button', { name: 'Kirish' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/account'))
  })

  it('toggles password visibility', async () => {
    mockApi()
    const user = userEvent.setup()
    renderApp('/login')
    const input = await screen.findByLabelText('Parol')
    expect(input).toHaveAttribute('type', 'password')
    await user.click(screen.getByRole('button', { name: "Parolni ko'rsatish" }))
    expect(input).toHaveAttribute('type', 'text')
  })
})

describe('RegisterPage', () => {
  it('enforces the password policy and confirmation', async () => {
    mockApi()
    const user = userEvent.setup()
    renderApp('/register')
    await user.type(await screen.findByLabelText('Ism va familiya'), 'Ali Valiyev')
    await user.type(screen.getByLabelText('Email'), 'ali@topamiz.uz')
    await user.type(screen.getByLabelText('Parol'), 'onlyletters')
    await user.type(screen.getByLabelText('Parolni takrorlang'), 'different1')
    await user.click(screen.getByRole('button', { name: 'Hisob yaratish' }))
    expect(await screen.findByText("Parolda kamida bitta harf va bitta raqam bo'lishi kerak")).toBeInTheDocument()
    expect(screen.getByText('Parollar mos kelmadi')).toBeInTheDocument()
    expect(screen.getByText('Shartlarga rozilik bildiring')).toBeInTheDocument()
    expect(within(screen.getByRole('list', { name: 'Parol talablari' })).getByText(/Kamida bitta raqam/)).toHaveTextContent('bajarilmagan')
  })

  it('signs a new account in and goes to the profile, not to /login', async () => {
    const m = mockApi({ 'POST /api/v1/auth/register': () => json(201, authResponse('new', { ...ME, email_verified: false })) })
    const user = userEvent.setup()
    const { router } = renderApp('/register')
    await user.type(await screen.findByLabelText('Ism va familiya'), 'Ali Valiyev')
    await user.type(screen.getByLabelText('Email'), 'ali@topamiz.uz')
    await user.type(screen.getByLabelText('Parol'), 'parol2026x')
    await user.type(screen.getByLabelText('Parolni takrorlang'), 'parol2026x')
    await user.click(screen.getByRole('checkbox'))
    const t = recordTransitions()
    await user.click(screen.getByRole('button', { name: 'Hisob yaratish' }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/account'))
    expect(await screen.findByText(/Emailingiz tasdiqlanmagan/)).toBeInTheDocument()
    expect(t.seen).toContain('register:done:Ali')
    expect(m.count('POST /api/v1/auth/login')).toBe(0)
    t.unsub()
  })

  it('asks to check the inbox when the email is already registered', async () => {
    const m = mockApi({ 'POST /api/v1/auth/register': () => json(202, { message: 'ok' }) })
    const user = userEvent.setup()
    renderApp('/register')
    await user.type(await screen.findByLabelText('Ism va familiya'), 'Ali Valiyev')
    await user.type(screen.getByLabelText('Email'), 'ali@topamiz.uz')
    await user.type(screen.getByLabelText('Parol'), 'parol2026x')
    await user.type(screen.getByLabelText('Parolni takrorlang'), 'parol2026x')
    await user.click(screen.getByRole('checkbox'))
    await user.click(screen.getByRole('button', { name: 'Hisob yaratish' }))
    expect(await screen.findByRole('heading', { name: 'Emailingizni tekshiring' })).toBeInTheDocument()
    expect(m.calls.find((c) => c.key === 'POST /api/v1/auth/register')!.body).toEqual({ full_name: 'Ali Valiyev', email: 'ali@topamiz.uz', password: 'parol2026x' })
  })

  it('maps server field errors onto inputs', async () => {
    mockApi({ 'POST /api/v1/auth/register': () => apiError(422, 'validation_failed', 'xato', { email: "Email manzili noto'g'ri" }) })
    const user = userEvent.setup()
    renderApp('/register')
    await user.type(await screen.findByLabelText('Ism va familiya'), 'Ali Valiyev')
    await user.type(screen.getByLabelText('Email'), 'ali@topamiz.uz')
    await user.type(screen.getByLabelText('Parol'), 'parol2026x')
    await user.type(screen.getByLabelText('Parolni takrorlang'), 'parol2026x')
    await user.click(screen.getByRole('checkbox'))
    await user.click(screen.getByRole('button', { name: 'Hisob yaratish' }))
    expect(await screen.findByText("Email manzili noto'g'ri")).toBeInTheDocument()
  })
})

describe('route guards', () => {
  it('redirects anonymous visitors to login with next', async () => {
    mockApi()
    const { router } = renderApp('/account/security')
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
    expect(router.state.location.search).toBe('?next=%2Faccount%2Fsecurity')
  })

  it('restores the session from the refresh cookie on load', async () => {
    mockApi({ 'POST /api/v1/auth/refresh': () => json(200, authResponse()) })
    const { router } = renderApp('/account')
    expect(await screen.findByRole('heading', { name: 'Ali Valiyev' })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/account')
  })

  it('sends signed-in users away from the login page', async () => {
    mockApi({ 'POST /api/v1/auth/refresh': () => json(200, authResponse()) })
    const { router } = renderApp('/login')
    await waitFor(() => expect(router.state.location.pathname).toBe('/account'))
  })
})

describe('email links', () => {
  it('reset page without a token shows the invalid-link state', async () => {
    mockApi()
    renderApp('/reset-password')
    expect(await screen.findByRole('heading', { name: 'Havola yaroqsiz' })).toBeInTheDocument()
  })

  it('verifies the email exactly once', async () => {
    const m = mockApi({ 'POST /api/v1/auth/verify-email': () => json(200, { message: 'ok', email: 'ali@topamiz.uz' }) })
    const { router } = renderApp('/verify-email?token=abc')
    expect(await screen.findByRole('heading', { name: 'Email tasdiqlandi' }, { timeout: 4000 })).toBeInTheDocument()
    expect(m.count('POST /api/v1/auth/verify-email')).toBe(1)
    expect(m.calls.find((c) => c.key === 'POST /api/v1/auth/verify-email')!.body).toEqual({ token: 'abc' })
    expect(router.state.location.search).toBe('') // token scrubbed from the address bar
  })
})

describe('header', () => {
  it('shows the account menu and logs out', async () => {
    const m = mockApi({
      'POST /api/v1/auth/refresh': () => json(200, authResponse('t', { ...ME, email_verified: false })),
      'POST /api/v1/auth/logout': () => json(204),
    })
    const user = userEvent.setup()
    const { router } = renderApp('/account')
    const t = recordTransitions()
    expect(await screen.findByText(/Emailingiz tasdiqlanmagan/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Hisob menyusi' }))
    await user.click(await screen.findByRole('menuitem', { name: /Chiqish/ }))
    await waitFor(() => expect(screen.getAllByRole('link', { name: 'Kirish' }).length).toBeGreaterThan(0))
    expect(m.count('POST /api/v1/auth/logout')).toBe(1)
    // Lands on the home page with a farewell, never on /login.
    expect(router.state.location.pathname).toBe('/')
    expect(t.seen).toEqual(expect.arrayContaining(['logout:working', 'logout:done']))
    t.unsub()
  })
})

describe('account deletion', () => {
  it('needs the password, shows server refusals and signs out on success', async () => {
    let calls = 0
    mockApi({
      'POST /api/v1/auth/refresh': () => json(200, authResponse()),
      'GET /api/v1/auth/sessions': () => json(200, { items: [] }),
      'POST /api/v1/auth/delete-account': () => {
        calls++
        if (calls === 1) return apiError(422, 'validation_failed', 'Xato', { password: "Joriy parol noto'g'ri" })
        if (calls === 2) return apiError(409, 'account_busy', 'Hisobni o‘chirishdan oldin ochiq arizalarni yakunlang')
        return new Response(null, { status: 204 })
      },
    })
    const user = userEvent.setup()
    const { router } = renderApp('/account/security')
    await user.click(await screen.findByRole('button', { name: 'Hisobni o‘chirish' }))
    const dialog = await screen.findByRole('alertdialog')
    const submit = within(dialog).getByRole('button', { name: 'Ha, o‘chirish' })
    expect(submit).toBeDisabled()
    await user.type(within(dialog).getByLabelText('Parol'), 'notogri-parol')
    await user.click(submit)
    expect(await within(dialog).findByText("Joriy parol noto'g'ri")).toBeInTheDocument()
    await user.click(submit)
    expect(await within(dialog).findByText(/ochiq arizalarni yakunlang/)).toBeInTheDocument()
    await user.click(submit)
    await waitFor(() => expect(router.state.location.pathname).toBe('/'))
    expect(calls).toBe(3)
  })
})
