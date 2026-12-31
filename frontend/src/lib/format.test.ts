import { describe, expect, it } from 'vitest'
import { formatDate, formatDateTime, formatUZS, parseDateOnly, toDateOnly } from './format'

describe('formatUZS', () => {
  it('formats tiyin as grouped so‘m without floats', () => {
    expect(formatUZS(30_000_000)).toBe("300 000 so'm")
    expect(formatUZS(10_000_000_00)).toBe("10 000 000 so'm")
    expect(formatUZS(99)).toBe("0 so'm")
    expect(formatUZS(0)).toBe("0 so'm")
  })

  it('uses the currency name of the language', () => {
    expect(formatUZS(30_000_000, 'ru')).toBe('300 000 сум')
    expect(formatUZS(30_000_000, 'en')).toBe('300 000 UZS')
  })
})

describe('formatDateTime', () => {
  const now = new Date(2026, 11, 31, 12, 0)

  it('uses Uzbek month names', () => {
    expect(formatDateTime(new Date(2026, 11, 31, 9, 5), 'uz', now)).toBe('31-dekabr, 09:05')
    expect(formatDateTime(new Date(2025, 0, 2, 18, 30), 'uz', now)).toBe('2-yanvar 2025-yil, 18:30')
  })

  it('uses Intl for Russian and English', () => {
    expect(formatDateTime(new Date(2026, 11, 31, 9, 5), 'ru', now)).toMatch(/31 декабря.*09:05/)
    expect(formatDateTime(new Date(2026, 11, 31, 9, 5), 'en', now)).toMatch(/31 December.*09:05/)
  })
})

describe('formatDate', () => {
  const now = new Date(2026, 11, 31)
  it('formats calendar dates per language', () => {
    expect(formatDate(new Date(2026, 11, 14), 'uz', now)).toBe('14-dekabr')
    expect(formatDate(new Date(2025, 0, 2), 'uz', now)).toBe('2-yanvar 2025-yil')
    expect(formatDate(new Date(2026, 11, 14), 'en', now)).toBe('14 December')
    expect(formatDate(new Date(2026, 11, 14), 'ru', now)).toBe('14 декабря')
  })
  it('round-trips date-only strings without a timezone shift', () => {
    expect(toDateOnly(parseDateOnly('2026-03-09'))).toBe('2026-03-09')
  })
})
