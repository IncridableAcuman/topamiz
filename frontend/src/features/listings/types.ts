import type { ListingReportReason } from '@/features/admin/types'
import type { PublicProfile } from '@/features/auth/types'
import type { Names } from '@/features/catalog/catalog'

export type ListingKind = 'lost' | 'found'
export type ListingStatus = 'active' | 'closed' | 'removed'
export type CloseReason = 'returned' | 'self_resolved' | 'not_relevant'

export type ListingImage = { id: string; url: string; thumb_url: string; width: number; height: number }

export type Listing = {
  id: string
  kind: ListingKind
  status: ListingStatus
  expired: boolean
  title: string
  description: string
  category: { id: number; slug: string; icon: string; name: string; names: Names; sensitive: boolean }
  region: { id: number; slug: string; name: string; names: Names }
  place: string
  occurred_on: string
  color: string | null
  brand: string | null
  images: ListingImage[]
  images_hidden: boolean
  owner: PublicProfile | null
  created_at: string
  updated_at: string
  expires_at: string
  is_owner: boolean
  private_details?: string
  close_reason?: CloseReason | null
  closed_at?: string | null
  /** Moderator removal: shown to the owner (and staff) only. */
  removed_reason?: ListingReportReason | null
  removed_note?: string | null
  removed_at?: string | null
}

export type ListingPage = { items: Listing[]; page: number; has_more: boolean }

export type ListingInput = {
  kind?: ListingKind
  title: string
  description: string
  category: string
  region: string
  place: string
  occurred_on: string
  color: string | null
  brand: string | null
  private_details: string
}

export type ListingSort = 'newest' | 'oldest' | 'occurred' | 'relevance'

export type ListingFilter = {
  kind?: ListingKind
  category?: string
  region?: string
  q?: string
  date_from?: string
  date_to?: string
  color?: string
  brand?: string
  sort?: ListingSort
}

export type RegionCount = { region: { id: number; slug: string; name: string; names: Names }; lat: number; lng: number; count: number }
