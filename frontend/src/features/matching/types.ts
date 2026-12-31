import type { Listing, ListingKind } from '@/features/listings/types'

export type FactorKey = 'category' | 'title' | 'description' | 'color' | 'brand' | 'model' | 'location' | 'date'
export type Verdict = 'match' | 'partial' | 'mismatch' | 'unknown'

export type Factor = {
  key: FactorKey
  weight: number
  points: number
  verdict: Verdict
  lost?: string
  found?: string
  shared?: string[]
  km?: number
  days?: number
}

export type MatchStatus = 'suggested' | 'confirmed' | 'rejected'
export type MatchFeedback = 'dismissed' | 'reported'
export type ReportReason = 'different_item' | 'different_place' | 'different_time' | 'other'

export type Match = {
  id: string
  score: number
  status: MatchStatus
  confirmed: boolean
  side: ListingKind
  feedback: MatchFeedback | null
  algorithm: string
  factors: Factor[]
  outdated: boolean
  listing: Listing
  other: Listing
  created_at: string
  updated_at: string
}

export type SimilarItem = { score: number; listing: Listing }
