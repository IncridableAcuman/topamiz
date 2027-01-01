export type RewardStatus = 'none' | 'negotiating' | 'agreed' | 'paid' | 'free' | 'cancelled' | 'refunded'
export type RewardRole = 'owner' | 'finder'
export type PaymentStatus = 'pending' | 'paid' | 'cancelled' | 'refund_requested' | 'refunded'
export type PayoutStatus = 'none' | 'pending_payout' | 'on_hold' | 'cancelled'

export type RewardEvent = {
  kind: string
  actor_role: 'owner' | 'finder' | 'staff' | 'system' | 'provider'
  amount: number | null
  note: string | null
  created_at: string
}

export type Payment = {
  id: string
  claim_id: string
  listing_title: string
  role: 'payer' | 'payee' | 'staff'
  provider: 'payme'
  status: PaymentStatus
  amount: number
  commission: number
  finder_amount: number
  payout_status: PayoutStatus
  paid_at: string | null
  refunded_at: string | null
  /** Fiscal receipt (ofd.soliq.uz) — payer and staff only, live payments. */
  receipt_url: string | null
  created_at: string
  updated_at: string
}

/** Money is integer tiyin (1 so'm = 100 tiyin). */
export type Reward = {
  id: string | null
  claim_id: string
  role: RewardRole
  status: RewardStatus
  amount: number | null
  proposed_by: RewardRole | null
  rounds: number
  max_rounds: number
  commission_bps: number
  commission: number | null
  finder_amount: number | null
  agreed_at: string | null
  events: RewardEvent[]
  payment: Payment | null
  can: { offer: boolean; accept: boolean; waive: boolean; cancel: boolean; pay: boolean }
  payments_enabled: boolean
  /** Payme test cabinet: no real money is taken. */
  payments_sandbox: boolean
  min_amount: number
  max_amount: number
}

export type PaymentStart = { payment: Payment; checkout_url: string }

/** "150 000" → 15 000 000 tiyin; anything that is not whole so'm → null. */
export function somToTiyin(input: string): number | null {
  const digits = input.replace(/[\s\u00a0]/g, '')
  if (!/^\d{1,9}$/.test(digits)) return null
  return Number(digits) * 100
}

/** Groups so'm digits as the user types: "150000" → "150 000". */
export function groupSom(input: string): string {
  const digits = input.replace(/\D/g, '').slice(0, 9)
  return digits.replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** Percentage from basis points: 1000 → "10", 1250 → "12.5". */
export const bpsToPercent = (bps: number) => String(bps / 100)
