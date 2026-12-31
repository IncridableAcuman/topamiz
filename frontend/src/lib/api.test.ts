import { describe, expect, it, vi } from 'vitest'
import { API_URL, api, ApiError } from './api'

function mockFetch(res: Response | Error) {
  return vi.spyOn(globalThis, 'fetch').mockImplementation(async () => {
    if (res instanceof Error) throw res
    return res
  })
}

describe('api client', () => {
  it('returns parsed JSON and sends credentials', async () => {
    const spy = mockFetch(new Response(JSON.stringify({ ok: true }), { status: 200 }))
    await expect(api.get('/api/v1/meta')).resolves.toEqual({ ok: true })
    const [url, init] = spy.mock.calls[0]
    expect(url).toBe(`${API_URL}/api/v1/meta`)
    expect(init?.credentials).toBe('include')
  })

  it('serializes JSON bodies', async () => {
    const spy = mockFetch(new Response(null, { status: 204 }))
    await api.post('/x', { a: 1 })
    const init = spy.mock.calls[0][1]!
    expect(init.body).toBe('{"a":1}')
    expect((init.headers as Record<string, string>)['Content-Type']).toBe('application/json')
  })

  it('maps the error envelope to ApiError', async () => {
    mockFetch(
      new Response(JSON.stringify({ error: { code: 'validation_failed', message: 'Xato', fields: { email: 'required' } }, request_id: 'r1' }), {
        status: 422,
      }),
    )
    const err = await api.get('/x').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 422, code: 'validation_failed', message: 'Xato', fields: { email: 'required' }, requestId: 'r1' })
  })

  it('handles non-JSON error bodies', async () => {
    mockFetch(new Response('<html>bad gateway</html>', { status: 502 }))
    await expect(api.get('/x')).rejects.toMatchObject({ status: 502, code: 'http_error' })
  })

  it('reports network failures in Uzbek', async () => {
    mockFetch(new TypeError('Failed to fetch'))
    await expect(api.get('/x')).rejects.toMatchObject({ status: 0, code: 'network_error' })
  })
})
