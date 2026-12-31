import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useAuthStore } from '@/features/auth/store'
import { useRealtimeStore } from '@/features/realtime/store'
import { api } from '@/lib/api'

export type MatchNotificationData = {
  match_id: string
  listing_id: string
  listing_title: string
  other_title: string
  other_kind: 'lost' | 'found'
  score: number
}

export type AppNotification = {
  id: string
  kind: 'match.new' | string
  data: MatchNotificationData | Record<string, unknown>
  read: boolean
  created_at: string
}

type Page = { items: AppNotification[]; page: number; has_more: boolean; unread: number }

/** Fallback while the WebSocket is down; otherwise new notifications are pushed. */
const POLL_MS = 60_000

export const notificationKeys = { unread: ['notifications', 'unread'] as const, list: ['notifications', 'list'] as const }

export function useUnreadCount() {
  const signedIn = useAuthStore((s) => s.status === 'authenticated')
  const live = useRealtimeStore((s) => s.connected)
  return useQuery({
    queryKey: notificationKeys.unread,
    queryFn: () => api.get<{ unread: number }>('/api/v1/me/notifications/unread-count'),
    select: (d) => d.unread,
    enabled: signedIn,
    refetchInterval: live ? false : POLL_MS,
    refetchIntervalInBackground: false,
  })
}

export function useNotifications(enabled: boolean) {
  return useQuery({ queryKey: notificationKeys.list, queryFn: () => api.get<Page>('/api/v1/me/notifications'), enabled })
}

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) => api.post<void>('/api/v1/me/notifications/read', { ids }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['notifications'] })
    },
  })
}
