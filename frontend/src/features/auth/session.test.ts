import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { api } from '@/lib/api'
import { apiError, authResponse, json, mockApi } from '@/test/fetch-mock'
import { initAuth, refreshSession, resetAuthForTests } from './session'
import { useAuthStore } from './store'

beforeEach(() => resetAuthForTests())
afterEach(() => resetAuthForTests())

describe('refreshSession', () => {
  it('shares one request between concurrent callers', async () => {
    const m = mockApi({ 'POST /api/v1/auth/refresh': () => json(200, authResponse('t1')) })
    const [a, b] = await Promise.all([refreshSession(), refreshSession()])
    expect(a).toBe('t1')
    expect(b).toBe('t1')
    expect(m.count('POST /api/v1/auth/refresh')).toBe(1)
    expect(useAuthStore.getState()).toMatchObject({ status: 'authenticated', accessToken: 't1' })
  })

  it('retries when another tab is refreshing (409)', async () => {
    let n = 0
    mockApi({ 'POST /api/v1/auth/refresh': () => (++n === 1 ? apiError(409, 'refresh_in_progress') : json(200, authResponse('t2'))) })
    await expect(refreshSession()).resolves.toBe('t2')
    expect(n).toBe(2)
  })

  it('clears the session when the refresh token is rejected', async () => {
    useAuthStore.setState({ status: 'authenticated', accessToken: 'old', user: authResponse().user as never })
    mockApi()
    await expect(refreshSession()).resolves.toBeNull()
    expect(useAuthStore.getState()).toMatchObject({ status: 'anonymous', accessToken: null, user: null })
  })
})

describe('api client with auth', () => {
  it('attaches the token, refreshes once on 401 and retries', async () => {
    let meCalls = 0
    const m = mockApi({
      'POST /api/v1/auth/refresh': () => json(200, authResponse('fresh')),
      'GET /api/v1/me': ({ init }) => {
        meCalls++
        const auth = (init.headers as Record<string, string>).Authorization
        return auth === 'Bearer fresh' ? json(200, { ok: true }) : apiError(401, 'unauthenticated')
      },
    })
    useAuthStore.setState({ status: 'authenticated', accessToken: 'stale', user: null })
    initAuth()
    await m.spy.mock.results[0]?.value // initial bootstrap refresh
    useAuthStore.setState({ accessToken: 'stale' })

    await expect(api.get('/api/v1/me')).resolves.toEqual({ ok: true })
    expect(meCalls).toBe(2)
  })

  it('signs out when the refresh also fails', async () => {
    mockApi({ 'GET /api/v1/me': () => apiError(401, 'unauthenticated') })
    initAuth()
    await new Promise((r) => setTimeout(r, 0))
    useAuthStore.setState({ status: 'authenticated', accessToken: 'stale', user: null })
    await expect(api.get('/api/v1/me')).rejects.toMatchObject({ status: 401 })
    expect(useAuthStore.getState().status).toBe('anonymous')
  })

  it('does not attach tokens or refresh for skipAuth requests', async () => {
    const m = mockApi({ 'POST /api/v1/auth/login': () => apiError(401, 'invalid_credentials') })
    useAuthStore.setState({ accessToken: 'tok' })
    initAuth()
    await new Promise((r) => setTimeout(r, 0))
    const before = m.count('POST /api/v1/auth/refresh')
    await expect(api.post('/api/v1/auth/login', {}, { skipAuth: true })).rejects.toMatchObject({ code: 'invalid_credentials' })
    const login = m.calls.find((c) => c.key === 'POST /api/v1/auth/login')!
    expect((login.init.headers as Record<string, string>).Authorization).toBeUndefined()
    expect(m.count('POST /api/v1/auth/refresh')).toBe(before)
  })

  it('sends FormData without a JSON content type', async () => {
    const m = mockApi({ 'PUT /api/v1/me/avatar': () => json(200, {}) })
    const fd = new FormData()
    fd.append('file', new Blob(['x']), 'a.png')
    await api.put('/api/v1/me/avatar', fd)
    const call = m.calls.find((c) => c.key === 'PUT /api/v1/me/avatar')!
    expect(call.init.body).toBeInstanceOf(FormData)
    expect((call.init.headers as Record<string, string>)['Content-Type']).toBeUndefined()
    expect((call.init.headers as Record<string, string>)['X-Requested-With']).toBe('topamiz')
  })
})
