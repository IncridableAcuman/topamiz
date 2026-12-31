import { type QueryClient, keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useAuthStore } from '@/features/auth/store'
import { useRealtimeStore } from '@/features/realtime/store'
import { api } from '@/lib/api'
import { type Conversation, type ConversationPage, type Handover, type Message, type MessagePage, type ReportReason, mergeMessages } from './types'

export const chatKeys = {
  all: ['chat'] as const,
  list: (page: number) => ['chat', 'list', page] as const,
  unread: ['chat', 'unread'] as const,
  conversation: (id: string) => ['chat', 'conversation', id] as const,
  byClaim: (claimId: string) => ['chat', 'claim', claimId] as const,
  thread: (id: string) => ['chat', 'thread', id] as const,
  handover: (claimId: string) => ['handover', claimId] as const,
}

const C = '/api/v1/conversations'

export const useConversations = (page = 1) =>
  useQuery({ queryKey: chatKeys.list(page), queryFn: () => api.get<ConversationPage>(`/api/v1/me/conversations?page=${page}`), placeholderData: keepPreviousData })

/** Polls only while the realtime connection is down. */
export function useUnreadMessages() {
  const signedIn = useAuthStore((s) => s.status === 'authenticated')
  const live = useRealtimeStore((s) => s.connected)
  return useQuery({
    queryKey: chatKeys.unread,
    queryFn: () => api.get<{ unread: number }>('/api/v1/me/conversations/unread-count'),
    select: (d) => d.unread,
    enabled: signedIn,
    refetchInterval: live ? false : 60_000,
    refetchIntervalInBackground: false,
  })
}

export const useConversation = (id: string | undefined) =>
  useQuery({ queryKey: chatKeys.conversation(id ?? ''), queryFn: () => api.get<Conversation>(`${C}/${id}`), enabled: !!id })

/** The conversation of a claim; 404 until the claim is approved. */
export const useClaimConversation = (claimId: string, enabled = true) =>
  useQuery({ queryKey: chatKeys.byClaim(claimId), queryFn: () => api.get<Conversation>(`/api/v1/claims/${claimId}/conversation`), enabled, retry: false })

/**
 * The thread keeps every page loaded so far; new messages are appended by
 * catchUp (after a realtime event) instead of refetching the whole list.
 */
export const useThread = (id: string | undefined) =>
  useQuery({
    queryKey: chatKeys.thread(id ?? ''),
    queryFn: () => api.get<MessagePage>(`${C}/${id}/messages`),
    enabled: !!id,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  })

const lastStored = (items: Message[]) => items.reduce((max, m) => (m.pending || m.failed ? max : Math.max(max, m.id)), 0)

/** Fetches messages newer than the last one held and merges them in. */
export async function catchUp(qc: QueryClient, id: string) {
  const cur = qc.getQueryData<MessagePage>(chatKeys.thread(id))
  if (!cur) return
  let after = lastStored(cur.items)
  for (let i = 0; i < 10; i++) {
    const page = await api.get<MessagePage>(`${C}/${id}/messages?after=${after}&limit=100`)
    qc.setQueryData<MessagePage>(chatKeys.thread(id), (old) => (old ? { ...old, items: mergeMessages(old.items, page.items) } : old))
    if (!page.has_more || page.items.length === 0) break
    after = page.items[page.items.length - 1].id
  }
}

export async function loadOlder(qc: QueryClient, id: string) {
  const cur = qc.getQueryData<MessagePage>(chatKeys.thread(id))
  const first = cur?.items.find((m) => !m.pending && !m.failed)
  if (!cur || !first) return
  const page = await api.get<MessagePage>(`${C}/${id}/messages?before=${first.id}`)
  qc.setQueryData<MessagePage>(chatKeys.thread(id), (old) => (old ? { items: mergeMessages(old.items, page.items), has_more: page.has_more } : old))
}

/**
 * Sends optimistically. The client_id makes a retry after a network error
 * safe: the server stores the message once.
 */
export function useSendMessage(id: string) {
  const qc = useQueryClient()
  const key = chatKeys.thread(id)
  const patch = (f: (items: Message[]) => Message[]) => qc.setQueryData<MessagePage>(key, (old) => (old ? { ...old, items: f(old.items) } : old))
  return useMutation({
    mutationFn: ({ body, clientId }: { body: string; clientId: string }) => api.post<Message>(`${C}/${id}/messages`, { body, client_id: clientId }),
    onMutate: ({ body, clientId }) => {
      const draft: Message = { id: Date.now(), conversation_id: id, kind: 'text', body, sender_role: null, mine: true, client_id: clientId, created_at: new Date().toISOString(), pending: true }
      patch((items) => mergeMessages(items.filter((m) => m.client_id !== clientId), [draft]))
    },
    onSuccess: (m) => {
      patch((items) => mergeMessages(items, [m]))
      void qc.invalidateQueries({ queryKey: ['chat', 'list'] })
    },
    onError: (_e, { clientId }) => patch((items) => items.map((m) => (m.client_id === clientId && m.pending ? { ...m, pending: false, failed: true } : m))),
  })
}

export const discardFailed = (qc: QueryClient, id: string, clientId: string) =>
  qc.setQueryData<MessagePage>(chatKeys.thread(id), (old) => (old ? { ...old, items: old.items.filter((m) => m.client_id !== clientId || !m.failed) } : old))

export function useMarkConversationRead(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (messageId: number) => api.post<void>(`${C}/${id}/read`, { message_id: messageId }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: chatKeys.unread })
      void qc.invalidateQueries({ queryKey: ['chat', 'list'] })
    },
  })
}

export const useReportMessage = () =>
  useMutation({ mutationFn: ({ id, reason, note }: { id: number; reason: ReportReason; note?: string }) => api.post<void>(`/api/v1/messages/${id}/report`, { reason, note }) })

// ---------------------------------------------------------------- handover

const H = (claimId: string) => `/api/v1/claims/${claimId}/handover`

export const useHandover = (claimId: string, enabled = true) =>
  useQuery({ queryKey: chatKeys.handover(claimId), queryFn: () => api.get<Handover>(H(claimId)), enabled })

function useHandoverAction<B>(claimId: string, path: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: B) => api.post<Handover>(`${H(claimId)}${path}`, body ?? undefined),
    onSuccess: (h) => {
      qc.setQueryData(chatKeys.handover(claimId), h)
      void qc.invalidateQueries({ queryKey: chatKeys.all })
    },
    onError: () => void qc.invalidateQueries({ queryKey: chatKeys.handover(claimId) }),
  })
}

export const useIssueCode = (claimId: string) => useHandoverAction<undefined>(claimId, '/code')
export const useVerifyCode = (claimId: string) => useHandoverAction<{ code: string }>(claimId, '/verify')
export const useConfirmHandover = (claimId: string) => useHandoverAction<undefined>(claimId, '/confirm')
