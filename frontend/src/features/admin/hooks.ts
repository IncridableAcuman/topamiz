import { keepPreviousData, useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listingKeys } from '@/features/listings/hooks'
import { api, ApiError } from '@/lib/api'
import type {
  SystemStatus,
  AdminUser,
  Appeal,
  AppealStatus,
  StaffAppeal,
  AuditLog,
  Dashboard,
  ListingReportReason,
  MatchQuality,
  MessageReport,
  MessageReportDetail,
  Paged,
  ReportedListing,
  ReportStatus,
  StaffConversation,
  StaffHandover,
  StaffListing,
  UserPage,
  UserRole,
  UserStatus,
} from './types'

export const adminKeys = {
  all: ['admin'] as const,
  dashboard: ['admin', 'dashboard'] as const,
  listings: ['admin', 'listings'] as const,
  messages: ['admin', 'message-reports'] as const,
  users: ['admin', 'users'] as const,
  audit: ['admin', 'audit'] as const,
  appeals: ['admin', 'appeals'] as const,
}

const qs = (o: Record<string, string | number | undefined>) =>
  new URLSearchParams(Object.entries(o).filter(([, v]) => v !== undefined && v !== '').map(([k, v]) => [k, String(v)])).toString()

export const useDashboard = () => useQuery({ queryKey: adminKeys.dashboard, queryFn: () => api.get<Dashboard>('/api/v1/admin/dashboard') })
export const useSystemStatus = (enabled: boolean) =>
  useQuery({ queryKey: [...adminKeys.all, 'system'], queryFn: () => api.get<SystemStatus>('/api/v1/admin/system'), refetchInterval: 15_000, enabled })
export const useMatchQuality = () => useQuery({ queryKey: [...adminKeys.all, 'quality'], queryFn: () => api.get<MatchQuality>('/api/v1/admin/matching/quality') })
export const useStalledHandovers = () =>
  useQuery({ queryKey: [...adminKeys.all, 'stalled'], queryFn: () => api.get<{ items: StaffHandover[] }>('/api/v1/admin/handovers/stalled'), select: (d) => d.items })

// ------------------------------------------------------------ listings

export const useReportedListings = (status: ReportStatus, page: number) =>
  useQuery({
    queryKey: [...adminKeys.listings, status, page],
    queryFn: () => api.get<Paged<ReportedListing>>(`/api/v1/admin/listings/reported?${qs({ status, page })}`),
    placeholderData: keepPreviousData,
  })

export const useStaffListing = (id: string | undefined) =>
  useQuery({ queryKey: [...adminKeys.listings, 'detail', id], queryFn: () => api.get<StaffListing>(`/api/v1/admin/listings/${id}`), enabled: !!id })

function useListingAction<V>(id: string, fn: (v: V) => Promise<StaffListing>) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: (d) => {
      qc.setQueryData([...adminKeys.listings, 'detail', id], d)
      void qc.invalidateQueries({ queryKey: adminKeys.all })
      void qc.invalidateQueries({ queryKey: listingKeys.all })
    },
  })
}

export const useRemoveListing = (id: string) =>
  useListingAction<{ reason: ListingReportReason; note: string }>(id, (b) => api.post<StaffListing>(`/api/v1/admin/listings/${id}/remove`, b))
export const useRestoreListing = (id: string) => useListingAction<void>(id, () => api.post<StaffListing>(`/api/v1/admin/listings/${id}/restore`))
export const useDismissListingReports = (id: string) =>
  useListingAction<void>(id, () => api.post<StaffListing>(`/api/v1/admin/listings/${id}/dismiss-reports`))

/** A user's report about someone else's listing. */
export const useReportListing = (id: string) =>
  useMutation({ mutationFn: (b: { reason: ListingReportReason; note: string }) => api.post<void>(`/api/v1/listings/${id}/report`, b) })

// ------------------------------------------------------------ appeals

/** The owner's latest appeal on their removed listing (404 → none yet). */
export const useMyAppeal = (listingId: string, enabled: boolean) =>
  useQuery({
    queryKey: ['appeal', listingId],
    queryFn: () =>
      api.get<Appeal>(`/api/v1/listings/${listingId}/appeal`).catch((e: unknown) => {
        if (e instanceof ApiError && e.status === 404) return null
        throw e
      }),
    enabled,
  })

export function useSubmitAppeal(listingId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (b: { reason: string; evidence: string }) => api.post<Appeal>(`/api/v1/listings/${listingId}/appeal`, b),
    onSuccess: (a) => qc.setQueryData(['appeal', listingId], a),
  })
}

export const useStaffAppeals = (status: AppealStatus, page: number) =>
  useQuery({
    queryKey: [...adminKeys.appeals, status, page],
    queryFn: () => api.get<Paged<StaffAppeal>>(`/api/v1/admin/appeals?${qs({ status, page })}`),
    placeholderData: keepPreviousData,
  })

export function useResolveAppeal() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...b }: { id: string; outcome: 'accepted' | 'rejected'; note: string }) => api.post<StaffAppeal>(`/api/v1/admin/appeals/${id}/resolve`, b),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.all })
      void qc.invalidateQueries({ queryKey: listingKeys.all })
    },
  })
}

// ------------------------------------------------------------ chat

export const useMessageReports = (status: ReportStatus, page: number) =>
  useQuery({
    queryKey: [...adminKeys.messages, status, page],
    queryFn: () => api.get<Paged<MessageReport>>(`/api/v1/admin/message-reports?${qs({ status, page })}`),
    placeholderData: keepPreviousData,
  })

/** Opening a report is audited on the server, so it is fetched once per visit. */
export const useMessageReport = (id: string | undefined) =>
  useQuery({
    queryKey: [...adminKeys.messages, 'detail', id],
    queryFn: () => api.get<MessageReportDetail>(`/api/v1/admin/message-reports/${id}`),
    enabled: !!id,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  })

export function useReviewMessageReport(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (b: { outcome: 'actioned' | 'dismissed'; note: string }) => api.post<MessageReportDetail>(`/api/v1/admin/message-reports/${id}/review`, b),
    onSuccess: (d) => {
      qc.setQueryData([...adminKeys.messages, 'detail', id], d)
      void qc.invalidateQueries({ queryKey: adminKeys.messages })
      void qc.invalidateQueries({ queryKey: adminKeys.dashboard })
    },
  })
}

/** Whole chat of a disputed claim: loaded only on an explicit click (audited). */
export const useStaffConversation = (claimID: string, enabled: boolean) =>
  useQuery({
    queryKey: [...adminKeys.all, 'conversation', claimID],
    queryFn: () => api.get<StaffConversation>(`/api/v1/admin/claims/${claimID}/conversation`),
    enabled,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    retry: false,
  })

// ------------------------------------------------------------ users

export const useAdminUsers = (f: { query: string; role: string; status: string; page: number }) =>
  useQuery({
    queryKey: [...adminKeys.users, f],
    queryFn: () => api.get<UserPage>(`/api/v1/admin/users?${qs({ ...f, page_size: 20 })}`),
    placeholderData: keepPreviousData,
  })

export function useSetUserStatus() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...b }: { id: string; status: UserStatus; reason: string }) => api.patch<AdminUser>(`/api/v1/admin/users/${id}/status`, b),
    onSuccess: () => void qc.invalidateQueries({ queryKey: adminKeys.all }),
  })
}

export function useSetUserRole() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, role }: { id: string; role: UserRole }) => api.patch<AdminUser>(`/api/v1/admin/users/${id}/role`, { role }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: adminKeys.all }),
  })
}

// ------------------------------------------------------------ audit

export const useAuditLogs = (f: { action: string; target_type: string; target_id: string; actor_id: string }) =>
  useInfiniteQuery({
    queryKey: [...adminKeys.audit, f],
    queryFn: ({ pageParam }) => api.get<{ items: AuditLog[]; has_more: boolean }>(`/api/v1/admin/audit-logs?${qs({ ...f, limit: 50, before: pageParam })}`),
    initialPageParam: undefined as number | undefined,
    getNextPageParam: (last) => (last.has_more ? last.items[last.items.length - 1]?.id : undefined),
  })
