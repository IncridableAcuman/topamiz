import type { Listing } from '@/features/listings/types'

export const REPORT_REASONS = ['spam', 'fake', 'scam', 'prohibited', 'offensive', 'contact_info', 'duplicate', 'other'] as const
export type ListingReportReason = (typeof REPORT_REASONS)[number]
export type ReportStatus = 'open' | 'actioned' | 'dismissed'

export type Dashboard = {
  users: { total: number; new_7d: number; suspended: number; blocked: number; staff: number }
  listings: { active_lost: number; active_found: number; returned: number; removed: number; new_7d: number; reported: number; open_appeals: number }
  claims: { open_claims: number; approved: number; flagged: number; open_disputes: number }
  payments: { paid: number; paid_amount: number; commission: number; pending_payout: number; refund_requested: number }
  messaging: { conversations: number; messages_7d: number; open_reports: number; handovers_completed: number; handovers_stalled: number }
}

export type MatchQuality = {
  buckets: { from: number; suggestions: number; confirmed: number; reported: number }[]
  reasons: { reason: string; reports: number; avg_score: number }[]
  weights: Record<string, number>
  min_score: number
  email_score: number
}

export type ListingReport = {
  id: string
  /** null: an automatic flag (prohibited-item words). */
  reporter_id: string | null
  reason: ListingReportReason
  note: string | null
  status: ReportStatus
  created_at: string
  reviewed_at: string | null
}

export type ReportedListing = {
  listing: Listing
  reports: number
  reasons: ListingReportReason[]
  first_at: string
  last_at: string
  /** Orders the queue (scam/prohibited weigh most); never hides a listing by itself. */
  priority: number
  auto_flagged: boolean
}

export type AppealStatus = 'open' | 'accepted' | 'rejected'
export type Appeal = {
  id: string
  listing_id: string
  reason: string
  evidence: string
  status: AppealStatus
  resolution: string | null
  created_at: string
  reviewed_at: string | null
}
export type StaffAppeal = Appeal & { listing: Listing }
export type StaffListing = { listing: Listing; reports: ListingReport[] }

export type StaffMessage = {
  id: number
  kind: 'text' | 'system'
  body: string
  sender_role: 'owner' | 'finder' | null
  sender_id: string | null
  created_at: string
}

export type MessageReportReason = 'spam' | 'abuse' | 'scam' | 'off_platform' | 'other' | 'contact_detected'

export type MessageReport = {
  id: string
  reason: MessageReportReason
  note: string | null
  status: ReportStatus
  /** null: an automatic flag (off-platform contact in the text). */
  reporter_id: string | null
  conversation_id: string
  message: StaffMessage
  created_at: string
  reviewed_at: string | null
}

export type MessageReportDetail = MessageReport & { claim_id: string; context: StaffMessage[] }

export type StaffHandover = {
  claim_id: string
  status: 'pending' | 'handed_over' | 'completed' | 'cancelled'
  failed_attempts: number
  handed_over_at: string | null
  completed_at: string | null
  reminded_at: string | null
  created_at: string
}

export type StaffConversation = {
  id: string
  claim_id: string
  status: 'open' | 'closed'
  owner_id: string
  finder_id: string
  messages: StaffMessage[]
  handover: StaffHandover | null
}

export type UserRole = 'user' | 'moderator' | 'admin'
export type UserStatus = 'active' | 'suspended' | 'blocked'

export type AdminUser = {
  id: string
  email: string
  full_name: string
  role: UserRole
  status: UserStatus
  email_verified: boolean
  phone_verified: boolean
  avatar_url: string | null
  last_login_at: string | null
  created_at: string
}

export type UserPage = { items: AdminUser[]; total: number; page: number; page_size: number }

export type AuditLog = {
  id: number
  actor_id: string | null
  action: string
  target_type: string
  target_id: string
  ip: string
  user_agent: string
  metadata: Record<string, unknown>
  created_at: string
}

export type Paged<T> = { items: T[]; page: number; has_more: boolean }

/** Share of suggestions in a band that an approved claim confirmed. */
export function precision(b: { suggestions: number; confirmed: number }): number | null {
  return b.suggestions === 0 ? null : Math.round((b.confirmed / b.suggestions) * 100)
}

/** GET /api/v1/admin/system — one API instance, admin only, no personal data. */
export interface SystemStatus {
  version: string
  uptime_seconds: number
  goroutines: number
  heap_mib: number
  sys_mib: number
  gc_cycles: number
  db: { max_conns: number; total_conns: number; acquired_conns: number; idle_conns: number; wait_count: number; wait_ms_total: number; ping_ms: number }
  matching: { pending: number; retrying: number; oldest_seconds: number }
  payments: { mode: 'disabled' | 'sandbox' | 'live'; fiscal_receipt: boolean; ip_allowlist: boolean }
}
