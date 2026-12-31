import { describe, expect, it } from 'vitest'
import { formatDateTimeUz, formatUZS } from './format'

describe('formatUZS', () => {
  it('formats tiyin as grouped so‘m without floats', () => {
    expect(formatUZS(30_000_000)).toBe("300 000 so'm")
    expect(formatUZS(10_000_000_00)).toBe("10 000 000 so'm")
    expect(formatUZS(99)).toBe("0 so'm")
    expect(formatUZS(0)).toBe("0 so'm")
  })
})

describe('formatDateTimeUz', () => {
  it('uses Uzbek month names', () => {
    const now = new Date(2026, 11, 31, 12, 0)
    expect(formatDateTimeUz(new Date(2026, 11, 31, 9, 5), now)).toBe('31-dekabr, 09:05')
    expect(formatDateTimeUz(new Date(2025, 0, 2, 18, 30), now)).toBe('2-yanvar 2025-yil, 18:30')
  })
})
