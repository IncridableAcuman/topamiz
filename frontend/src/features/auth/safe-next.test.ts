import { describe, expect, it } from 'vitest'
import { safeNext } from './safe-next'

describe('safeNext', () => {
  it('allows local paths and rejects open redirects', () => {
    expect(safeNext('/account/security')).toBe('/account/security')
    expect(safeNext('/post?kind=lost')).toBe('/post?kind=lost')
    for (const bad of [null, '', 'https://evil.example', '//evil.example', '/\\evil.example', 'javascript:alert(1)']) {
      expect(safeNext(bad)).toBe('/account')
    }
  })
})
