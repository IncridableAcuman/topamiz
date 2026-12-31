import type { PublicProfile } from '@/features/auth/types'

export type ChatRole = 'owner' | 'finder'

export type Message = {
  id: number
  conversation_id: string
  kind: 'text' | 'system'
  /** Text, or for system messages a key such as "handover.completed". */
  body: string
  sender_role: ChatRole | null
  mine: boolean
  client_id?: string
  /** Off-platform contact found in the text; both sides see a warning. */
  contact_warning?: ContactKind
  created_at: string
  /** Client only: still sending / failed. */
  pending?: boolean
  failed?: boolean
}

export type Conversation = {
  id: string
  claim_id: string
  role: ChatRole
  status: 'open' | 'closed'
  listing: { id: string; kind: 'lost' | 'found'; title: string; status: string } | null
  other: PublicProfile | null
  last_message: Message | null
  unread: number
  other_read_id: number
  last_message_at: string
  handover_status?: HandoverStatus
}

export type MessagePage = { items: Message[]; has_more: boolean }
export type ConversationPage = { items: Conversation[]; page: number; has_more: boolean }

export type HandoverStatus = 'none' | 'pending' | 'handed_over' | 'completed' | 'cancelled'

export type Handover = {
  claim_id: string
  role: ChatRole
  status: HandoverStatus
  /** Only for the owner, while a code is live. */
  code?: string
  code_expires_at: string | null
  code_issued: boolean
  attempts_left: number
  locked: boolean
  handed_over_at: string | null
  completed_at: string | null
  reward_status: string
  blocked: 'reward_unsettled' | null
  can: { issue_code: boolean; verify: boolean; confirm: boolean }
}

export type ReportReason = 'spam' | 'abuse' | 'scam' | 'off_platform' | 'other'
export const REPORT_REASONS: ReportReason[] = ['off_platform', 'scam', 'abuse', 'spam', 'other']

export const MAX_BODY = 2000

/** Keeps only digits, up to six: "12 34-5" → "12345". */
export const normalizeCode = (s: string) => s.replace(/\D/g, '').slice(0, 6)

/** "123456" → "123 456" for reading aloud. */
export const spacedCode = (code: string) => (code.length === 6 ? `${code.slice(0, 3)} ${code.slice(3)}` : code)

/**
 * Merges messages from the server into the list: by id, oldest first. A
 * stored message replaces the optimistic copy with the same client_id.
 */
export function mergeMessages(current: Message[], incoming: Message[]): Message[] {
  const local = (m: Message) => (m.pending || m.failed) && m.client_id
  const key = (m: Message) => (local(m) ? `c:${m.client_id}` : `m:${m.id}`)
  const map = new Map<string, Message>()
  for (const m of current) map.set(key(m), m)
  for (const m of incoming) {
    if (m.client_id) map.delete(`c:${m.client_id}`)
    map.set(`m:${m.id}`, m)
  }
  // Optimistic messages stay after every stored one, in the order sent.
  return [...map.values()].sort((a, b) => (local(a) ? 1 : 0) - (local(b) ? 1 : 0) || a.id - b.id)
}

export type ContactKind = 'telegram' | 'instagram' | 'whatsapp' | 'email' | 'link'

// Mirrors backend contactguard.FindExternal: warns while typing (the server decides).
const EXTERNAL: [ContactKind, RegExp][] = [
  ['telegram', /\b(?:t\.me|telegram\.(?:me|dog)|tg:\/\/)\S*/i],
  ['instagram', /\b(?:instagram\.com|instagr\.am|ig\.me)\/\S+/i],
  ['whatsapp', /\b(?:wa\.me|api\.whatsapp\.com|chat\.whatsapp\.com)\/\S*/i],
  ['email', /\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b/i],
  ['telegram', /(?:^|[\s(,;:])@[A-Za-z][A-Za-z0-9_.]{4,31}\b/],
  ['link', /\b(?:https?:\/\/|www\.)\S+/i],
]

export function findExternalContact(text: string): ContactKind | null {
  for (const [kind, re] of EXTERNAL) if (re.test(text)) return kind
  return null
}
