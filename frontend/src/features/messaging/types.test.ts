import { describe, expect, it } from 'vitest'
import { type Message, findExternalContact, mergeMessages, normalizeCode, spacedCode } from './types'

const msg = (id: number, extra: Partial<Message> = {}): Message => ({
  id,
  conversation_id: 'c',
  kind: 'text',
  body: `m${id}`,
  sender_role: 'owner',
  mine: false,
  created_at: '2026-12-31T10:00:00Z',
  ...extra,
})

describe('mergeMessages', () => {
  it('orders by id and drops duplicates', () => {
    expect(mergeMessages([msg(1), msg(3)], [msg(2), msg(3)]).map((m) => m.id)).toEqual([1, 2, 3])
  })

  it('replaces the optimistic copy with the stored message', () => {
    const draft = msg(Date.now(), { mine: true, client_id: 'x', pending: true })
    const merged = mergeMessages([msg(1), draft], [msg(5, { mine: true, client_id: 'x' })])
    expect(merged.map((m) => [m.id, !!m.pending])).toEqual([
      [1, false],
      [5, false],
    ])
  })

  it('keeps unsent messages after stored ones', () => {
    const failed = msg(1, { client_id: 'y', failed: true })
    expect(mergeMessages([failed], [msg(9)]).map((m) => m.id)).toEqual([9, 1])
  })
})

describe('handover code helpers', () => {
  it('keeps six digits', () => {
    expect(normalizeCode('12 3-45a678')).toBe('123456')
  })
  it('spaces a full code', () => {
    expect(spacedCode('123456')).toBe('123 456')
    expect(spacedCode('12')).toBe('12')
  })
})

describe('findExternalContact', () => {
  it('flags links, handles and emails but not ordinary text', () => {
    expect(findExternalContact('telegramdan yozing t.me/alijon_uz')).toBe('telegram')
    expect(findExternalContact('menga @alijon_uz ga yozing')).toBe('telegram')
    expect(findExternalContact('instagram.com/ali.valiyev')).toBe('instagram')
    expect(findExternalContact('wa.me/998901234567')).toBe('whatsapp')
    expect(findExternalContact('ali.valiyev@gmail.com')).toBe('email')
    expect(findExternalContact('https://example.com/photo.jpg')).toBe('link')
    expect(findExternalContact('Ertaga soat 15:00 da metro yonida uchrashamiz')).toBeNull()
    expect(findExternalContact('Orqasida @ belgisi bor')).toBeNull()
  })
})
