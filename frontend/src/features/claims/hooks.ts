import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import type { Claim, ClaimSummary, Dispute, DisputeReason, Eligibility, RejectReason, StaffDispute } from './types'

type Items<T> = { items: T[] }
const L = '/api/v1/listings'

export const claimKeys = {
  all: ['claims'] as const,
  detail: (id: string) => ['claims', 'detail', id] as const,
  mine: (role: 'sent' | 'received') => ['claims', 'mine', role] as const,
  listing: (id: string) => ['claims', 'listing', id] as const,
  eligibility: (id: string) => ['claims', 'eligibility', id] as const,
  questions: (id: string) => ['claims', 'questions', id] as const,
  staff: ['staff-disputes'] as const,
}

export const useEligibility = (listingId: string, enabled = true) =>
  useQuery({ queryKey: claimKeys.eligibility(listingId), queryFn: () => api.get<Eligibility>(`${L}/${listingId}/claim-eligibility`), enabled, staleTime: 0 })

export const useListingQuestions = (listingId: string, enabled: boolean) =>
  useQuery({
    queryKey: claimKeys.questions(listingId),
    queryFn: () => api.get<{ questions: string[] }>(`${L}/${listingId}/questions`),
    select: (d) => d.questions,
    enabled,
  })

export function useSetQuestions(listingId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (questions: string[]) => api.put<{ questions: string[] }>(`${L}/${listingId}/questions`, { questions }),
    onSuccess: (d) => qc.setQueryData(claimKeys.questions(listingId), d),
  })
}

export const setQuestions = (listingId: string, questions: string[]) => api.put<{ questions: string[] }>(`${L}/${listingId}/questions`, { questions })

export function useSubmitClaim(listingId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { answers: string[]; proof: string; lost_listing_id?: string }) => api.post<Claim>(`${L}/${listingId}/claims`, body),
    onSuccess: (c) => {
      qc.setQueryData(claimKeys.detail(c.id), c)
      void qc.invalidateQueries({ queryKey: claimKeys.all })
    },
  })
}

export const useClaim = (id: string | undefined) =>
  useQuery({ queryKey: claimKeys.detail(id ?? ''), queryFn: () => api.get<Claim>(`/api/v1/claims/${id}`), enabled: !!id })

export const useMyClaims = (role: 'sent' | 'received') =>
  useQuery({ queryKey: claimKeys.mine(role), queryFn: () => api.get<Items<ClaimSummary>>(`/api/v1/me/claims?role=${role}`), select: (d) => d.items })

export const useListingClaims = (listingId: string, enabled: boolean) =>
  useQuery({
    queryKey: claimKeys.listing(listingId),
    queryFn: () => api.get<Items<ClaimSummary>>(`${L}/${listingId}/claims`),
    select: (d) => d.items,
    enabled,
  })

function useClaimAction<V>(id: string, fn: (v: V) => Promise<Claim>) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: (c) => {
      qc.setQueryData(claimKeys.detail(id), c)
      void qc.invalidateQueries({ queryKey: ['claims', 'mine'] })
      void qc.invalidateQueries({ queryKey: ['claims', 'listing'] })
      void qc.invalidateQueries({ queryKey: ['matches'] })
    },
  })
}

const C = (id: string) => `/api/v1/claims/${id}`
export const useApproveClaim = (id: string) => useClaimAction<{ note: string }>(id, (b) => api.post<Claim>(`${C(id)}/approve`, b))
export const useRejectClaim = (id: string) => useClaimAction<{ reason: RejectReason; note: string }>(id, (b) => api.post<Claim>(`${C(id)}/reject`, b))
export const useAskClaim = (id: string) => useClaimAction<{ questions: string[] }>(id, (b) => api.post<Claim>(`${C(id)}/questions`, b))
export const useAnswerClaim = (id: string) =>
  useClaimAction<{ answers: { position: number; answer: string }[] }>(id, (b) => api.post<Claim>(`${C(id)}/answers`, b))
export const useCancelClaim = (id: string) => useClaimAction<void>(id, () => api.post<Claim>(`${C(id)}/cancel`))

export function useOpenDispute(claimId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (b: { reason: DisputeReason; description: string }) => api.post<Dispute>(`${C(claimId)}/disputes`, b),
    onSuccess: () => void qc.invalidateQueries({ queryKey: claimKeys.detail(claimId) }),
  })
}

// ----------------------------------------------------------------- staff

export const useStaffDisputes = (status: string, page = 1) =>
  useQuery({
    queryKey: [...claimKeys.staff, status, page],
    queryFn: () => api.get<{ items: Dispute[]; page: number; has_more: boolean }>(`/api/v1/admin/disputes?status=${status}&page=${page}`),
    placeholderData: keepPreviousData,
  })

export const useStaffDispute = (id: string | undefined) =>
  useQuery({ queryKey: [...claimKeys.staff, 'detail', id], queryFn: () => api.get<StaffDispute>(`/api/v1/admin/disputes/${id}`), enabled: !!id, staleTime: 0 })

function useStaffAction<V>(id: string, fn: (v: V) => Promise<StaffDispute>) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: (d) => {
      qc.setQueryData([...claimKeys.staff, 'detail', id], d)
      void qc.invalidateQueries({ queryKey: claimKeys.staff })
    },
  })
}

export const useInvestigate = (id: string) => useStaffAction<void>(id, () => api.post<StaffDispute>(`/api/v1/admin/disputes/${id}/investigate`))
export const useResolve = (id: string) =>
  useStaffAction<{ outcome: 'upheld' | 'overturned' | 'dismissed'; resolution: string }>(id, (b) => api.post<StaffDispute>(`/api/v1/admin/disputes/${id}/resolve`, b))
