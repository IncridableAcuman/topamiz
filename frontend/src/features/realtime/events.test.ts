import { QueryClient } from '@tanstack/react-query'
import { describe, expect, it, vi } from 'vitest'
import { chatKeys } from '@/features/messaging/hooks'
import { applyEvent } from './events'
import { realtimeURL } from './use-realtime'

function client() {
  const qc = new QueryClient()
  const spy = vi.spyOn(qc, 'invalidateQueries').mockResolvedValue()
  const keys = () => spy.mock.calls.map((c) => JSON.stringify(c[0]?.queryKey))
  return { qc, keys }
}

describe('applyEvent', () => {
  it('refreshes notifications on notification.new', () => {
    const { qc, keys } = client()
    applyEvent(qc, { type: 'notification.new', data: { kind: 'claim.new' } })
    expect(keys()).toEqual([JSON.stringify(['notifications'])])
  })

  it('refreshes the chat list, unread count and conversation on message.new', () => {
    const { qc, keys } = client()
    applyEvent(qc, { type: 'message.new', data: { conversation_id: 'c1', message_id: 7 } })
    expect(keys()).toEqual(expect.arrayContaining([JSON.stringify(['chat', 'list']), JSON.stringify(chatKeys.unread), JSON.stringify(chatKeys.conversation('c1'))]))
  })

  it('refreshes the handover on handover.updated', () => {
    const { qc, keys } = client()
    applyEvent(qc, { type: 'handover.updated', data: { claim_id: 'k1' } })
    expect(keys()).toEqual([JSON.stringify(chatKeys.handover('k1')), JSON.stringify(chatKeys.byClaim('k1'))])
  })

  it('ignores unknown events', () => {
    const { qc, keys } = client()
    applyEvent(qc, { type: 'something.else' })
    expect(keys()).toEqual([])
  })
})

describe('realtimeURL', () => {
  it('switches the scheme and escapes the ticket', () => {
    expect(realtimeURL('a.b+c', 'https://api.topamiz.uz')).toBe('wss://api.topamiz.uz/api/v1/realtime?ticket=a.b%2Bc')
    expect(realtimeURL('t', 'http://localhost:8080')).toBe('ws://localhost:8080/api/v1/realtime?ticket=t')
    // Same-origin build: the page's own host (jsdom: http://localhost:3000).
    expect(realtimeURL('t', '')).toBe(`${window.location.origin.replace(/^http/, 'ws')}/api/v1/realtime?ticket=t`)
  })
})
