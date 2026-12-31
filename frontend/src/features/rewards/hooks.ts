import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import type { Payment, PaymentStart, Reward } from './types'

type Items<T> = { items: T[] }

export const rewardKeys = {
  reward: (claimId: string) => ['reward', claimId] as const,
  payment: (id: string) => ['payment', id] as const,
  history: ['payments', 'mine'] as const,
  staff: ['staff-payments'] as const,
  commission: ['staff-commission'] as const,
}

const base = (claimId: string) => `/api/v1/claims/${claimId}/reward`

export const useReward = (claimId: string, enabled = true) =>
  useQuery({ queryKey: rewardKeys.reward(claimId), queryFn: () => api.get<Reward>(base(claimId)), enabled })

function useRewardAction<B>(claimId: string, path: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: B) => api.post<Reward>(`${base(claimId)}${path}`, body ?? {}),
    onSuccess: (r) => {
      qc.setQueryData(rewardKeys.reward(claimId), r)
      void qc.invalidateQueries({ queryKey: rewardKeys.history })
    },
  })
}

export const useProposeReward = (claimId: string) => useRewardAction<{ amount: number; note?: string }>(claimId, '/offers')
export const useAcceptReward = (claimId: string) => useRewardAction<{ amount: number }>(claimId, '/accept')
export const useWaiveReward = (claimId: string) => useRewardAction<{ note?: string }>(claimId, '/waive')
export const useCancelReward = (claimId: string) => useRewardAction<undefined>(claimId, '/cancel')

/** Starts (or resumes) the payment; the caller sends the payer to checkout_url. */
export const useStartPayment = (claimId: string) => useMutation({ mutationFn: () => api.post<PaymentStart>(`${base(claimId)}/payments`) })

/** Polls while the provider has not reported back. */
export const usePayment = (id: string | undefined) =>
  useQuery({
    queryKey: rewardKeys.payment(id ?? ''),
    queryFn: () => api.get<Payment>(`/api/v1/payments/${id}`),
    enabled: !!id,
    refetchInterval: (q) => (q.state.data?.status === 'pending' && q.state.dataUpdateCount < 60 ? 3000 : false),
  })

export const usePaymentHistory = () =>
  useQuery({ queryKey: rewardKeys.history, queryFn: () => api.get<Items<Payment>>('/api/v1/me/payments'), select: (d) => d.items })

// ------------------------------------------------------------------ staff

export const useStaffPayments = (status: string, page: number) =>
  useQuery({
    queryKey: [...rewardKeys.staff, status, page],
    queryFn: () => api.get<Items<Payment> & { page: number; has_more: boolean }>(`/api/v1/admin/payments?status=${status}&page=${page}`),
    placeholderData: keepPreviousData,
  })

export const useCommission = () =>
  useQuery({ queryKey: rewardKeys.commission, queryFn: () => api.get<{ bps: number }>('/api/v1/admin/settings/commission'), select: (d) => d.bps })

export function useSetCommission() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (bps: number) => api.put<{ bps: number }>('/api/v1/admin/settings/commission', { bps }),
    onSuccess: (d) => qc.setQueryData(rewardKeys.commission, d),
  })
}

export function useRequestRefund() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) => api.post<Payment>(`/api/v1/admin/payments/${id}/refund-request`, { reason }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: rewardKeys.staff }),
  })
}
