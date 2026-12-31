import { describe, expect, it } from 'vitest'
import { formatUZS } from './format'

describe('formatUZS', () => {
  it('formats tiyin as grouped so‘m without floats', () => {
    expect(formatUZS(30_000_000)).toBe("300 000 so'm")
    expect(formatUZS(10_000_000_00)).toBe("10 000 000 so'm")
    expect(formatUZS(99)).toBe("0 so'm")
    expect(formatUZS(0)).toBe("0 so'm")
  })
})
