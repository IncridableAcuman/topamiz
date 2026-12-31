import type { QueryClient } from '@tanstack/react-query'
import { catchUp, chatKeys } from '@/features/messaging/hooks'

export type RealtimeEvent = { type: string; data?: Record<string, unknown> }

const str = (v: unknown) => (typeof v === 'string' ? v : '')

/**
 * Applies a server event to the query cache. Events are only hints: data is
 * always fetched again through the API, which checks access.
 */
export function applyEvent(qc: QueryClient, ev: RealtimeEvent) {
  const d = ev.data ?? {}
  switch (ev.type) {
    case 'notification.new':
      void qc.invalidateQueries({ queryKey: ['notifications'] })
      break
    case 'message.new': {
      const id = str(d.conversation_id)
      if (id) void catchUp(qc, id).catch(() => qc.invalidateQueries({ queryKey: chatKeys.thread(id) }))
      void qc.invalidateQueries({ queryKey: ['chat', 'list'] })
      void qc.invalidateQueries({ queryKey: chatKeys.unread })
      if (id) void qc.invalidateQueries({ queryKey: chatKeys.conversation(id) })
      break
    }
    case 'conversation.read': {
      const id = str(d.conversation_id)
      if (id) void qc.invalidateQueries({ queryKey: chatKeys.conversation(id) })
      void qc.invalidateQueries({ queryKey: ['chat', 'list'] })
      void qc.invalidateQueries({ queryKey: chatKeys.unread })
      break
    }
    case 'conversation.updated':
      void qc.invalidateQueries({ queryKey: chatKeys.all })
      if (str(d.claim_id)) void qc.invalidateQueries({ queryKey: ['claims'] })
      break
    case 'handover.updated': {
      const claimId = str(d.claim_id)
      if (claimId) {
        void qc.invalidateQueries({ queryKey: chatKeys.handover(claimId) })
        void qc.invalidateQueries({ queryKey: chatKeys.byClaim(claimId) })
      }
      break
    }
    case 'resync':
      // Events may have been missed while the server reconnected.
      void qc.invalidateQueries({ queryKey: ['notifications'] })
      void qc.invalidateQueries({ queryKey: chatKeys.all })
      void qc.invalidateQueries({ queryKey: ['handover'] })
      for (const q of qc.getQueryCache().findAll({ queryKey: ['chat', 'thread'] })) {
        const id = q.queryKey[2]
        if (typeof id === 'string') void catchUp(qc, id).catch(() => undefined)
      }
      break
  }
}
