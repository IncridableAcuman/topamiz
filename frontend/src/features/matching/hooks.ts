import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import type { Match, ReportReason, SimilarItem } from './types'

type Items<T> = { items: T[] }
export type MatchView = 'active' | 'hidden'
const viewQs = (v: MatchView) => (v === 'hidden' ? '?view=hidden' : '')

export const matchKeys = {
  all: ['matches'] as const,
  mine: (v: MatchView) => ['matches', 'mine', v] as const,
  listing: (id: string, v: MatchView) => ['matches', 'listing', id, v] as const,
  detail: (id: string) => ['matches', 'detail', id] as const,
  similar: (id: string) => ['similar', id] as const,
}

export const useMyMatches = (view: MatchView = 'active') =>
  useQuery({ queryKey: matchKeys.mine(view), queryFn: () => api.get<Items<Match>>(`/api/v1/me/matches${viewQs(view)}`), select: (d) => d.items })

export const useListingMatches = (listingId: string, enabled: boolean, view: MatchView = 'active') =>
  useQuery({
    queryKey: matchKeys.listing(listingId, view),
    queryFn: () => api.get<Items<Match>>(`/api/v1/listings/${listingId}/matches${viewQs(view)}`),
    select: (d) => d.items,
    enabled,
  })

export const useMatch = (id: string | undefined) =>
  useQuery({ queryKey: matchKeys.detail(id ?? ''), queryFn: () => api.get<Match>(`/api/v1/matches/${id}`), enabled: !!id })

export const useSimilar = (listingId: string, enabled = true) =>
  useQuery({
    queryKey: matchKeys.similar(listingId),
    queryFn: () => api.get<Items<SimilarItem>>(`/api/v1/listings/${listingId}/similar`),
    select: (d) => d.items,
    enabled,
    staleTime: 60_000,
  })

function useMatchMutation<V>(id: string, fn: (v: V) => Promise<Match>) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: (m) => {
      qc.setQueryData(matchKeys.detail(id), m)
      void qc.invalidateQueries({ queryKey: ['matches', 'mine'] })
      void qc.invalidateQueries({ queryKey: ['matches', 'listing'] })
    },
  })
}

export const useDismissMatch = (id: string) => useMatchMutation<void>(id, () => api.post<Match>(`/api/v1/matches/${id}/dismiss`))
export const useRestoreMatch = (id: string) => useMatchMutation<void>(id, () => api.post<Match>(`/api/v1/matches/${id}/restore`))
export const useReportMatch = (id: string) =>
  useMatchMutation<{ reason: ReportReason; comment: string }>(id, (b) => api.post<Match>(`/api/v1/matches/${id}/report`, b))
