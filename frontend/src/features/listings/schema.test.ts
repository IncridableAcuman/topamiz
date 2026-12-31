import { describe, expect, it } from 'vitest'
import { listingSchema, toInput } from './schema'

const base = {
  kind: 'lost' as const,
  title: 'Qora telefon',
  category: 'phones',
  description: '',
  region: 'tashkent-city',
  place: '',
  occurred_on: '2026-01-05',
  color: '',
  brand: ' ',
  private_details: '',
}

describe('listingSchema', () => {
  it('accepts a minimal listing and maps blanks to null', () => {
    const v = listingSchema.parse(base)
    expect(toInput(v, true)).toMatchObject({ kind: 'lost', color: null, brand: null })
    expect(toInput(v, false)).not.toHaveProperty('kind')
  })
  it('rejects short titles, missing choices and future dates', () => {
    const r = listingSchema.safeParse({ ...base, title: 'ab', category: '', occurred_on: '2999-01-01' })
    expect(r.success).toBe(false)
    const msgs = r.error!.issues.map((i) => i.message)
    expect(msgs).toEqual(expect.arrayContaining(['listings.form.titleRequired', 'listings.form.chooseCategory', 'listings.form.dateFuture']))
  })
})
