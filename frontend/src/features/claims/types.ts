import type { PublicProfile } from '@/features/auth/types'
import type { Listing } from '@/features/listings/types'

export type ClaimStatus = 'pending' | 'info_requested' | 'approved' | 'rejected' | 'cancelled' | 'expired'
export type ClaimRole = 'claimant' | 'finder' | 'staff'
export type ClaimFlag = 'new_account' | 'many_rejections' | 'many_claims' | 'no_lost_listing' | 'weak_match' | 'busy_listing'
export type RejectReason = 'wrong_answers' | 'insufficient_proof' | 'suspicious' | 'other'
export type DecisionReason = RejectReason | 'other_approved' | 'listing_closed'
export type DisputeReason = 'wrongly_rejected' | 'false_claim' | 'fraud' | 'other'
export type DisputeStatus = 'open' | 'investigating' | 'resolved' | 'dismissed'
export type DisputeOutcome = 'upheld' | 'overturned'

export type QA = {
  position: number
  round: number
  question: string
  answer: string | null
  asked_at: string
  answered_at: string | null
}

export type ClaimEvent = {
  kind: string
  actor_role: 'claimant' | 'finder' | 'staff' | 'system'
  data: Record<string, unknown>
  created_at: string
}

export type Dispute = {
  id: string
  claim_id: string
  opener_role: 'claimant' | 'finder'
  mine: boolean
  reason: DisputeReason
  description: string | null
  status: DisputeStatus
  outcome: DisputeOutcome | null
  resolution: string | null
  resolved_at: string | null
  created_at: string
  updated_at: string
}

export type Claim = {
  id: string
  status: ClaimStatus
  role: ClaimRole
  listing: Listing | null
  lost_listing: Listing | null
  claimant: PublicProfile | null
  questions: QA[]
  proof: string
  flags: ClaimFlag[]
  match_id: string | null
  match_score: number | null
  decision_reason: DecisionReason | null
  decision_note: string | null
  decided_at: string | null
  expires_at: string | null
  events: ClaimEvent[]
  disputes: Dispute[]
  can: { approve: boolean; reject: boolean; ask: boolean; answer: boolean; cancel: boolean; dispute: boolean }
  created_at: string
  updated_at: string
}

export type ClaimSummary = Pick<Claim, 'id' | 'status' | 'role' | 'listing' | 'claimant' | 'flags' | 'expires_at' | 'created_at' | 'updated_at'>

export type Eligibility = {
  can_claim: boolean
  reason?: string
  open_claim_id?: string
  questions: string[]
  lost_listings: { id: string; title: string; score: number | null }[]
}

export type StaffDispute = { dispute: Dispute; claim: Claim }

export const OPEN_STATUSES: ClaimStatus[] = ['pending', 'info_requested']
export const isOpen = (s: ClaimStatus) => OPEN_STATUSES.includes(s)

export const cleanQuestions = (qs: string[]) => qs.map((q) => q.trim()).filter(Boolean)
