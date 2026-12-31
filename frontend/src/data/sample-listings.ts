/**
 * Illustrative listings for the landing page until the listings API
 * exists (Phase 2). Rendered with a visible "Namuna" badge so nobody
 * mistakes them for real posts. Titles/places live in i18n (`samples.<id>`).
 */
import type { CategorySlug } from './categories'

export type ListingKind = 'lost' | 'found'

export type SampleListing = {
  id: 's1' | 's2' | 's3' | 's4' | 's5' | 's6'
  kind: ListingKind
  category: CategorySlug
  daysAgo: number
  rewardTiyin?: number
}

export const SAMPLE_LISTINGS: SampleListing[] = [
  { id: 's1', kind: 'lost', category: 'phones', daysAgo: 1, rewardTiyin: 30_000_000 },
  { id: 's2', kind: 'found', category: 'wallets', daysAgo: 0 },
  { id: 's3', kind: 'lost', category: 'documents', daysAgo: 3 },
  { id: 's4', kind: 'found', category: 'keys', daysAgo: 2 },
  { id: 's5', kind: 'lost', category: 'electronics', daysAgo: 4, rewardTiyin: 50_000_000 },
  { id: 's6', kind: 'found', category: 'pets', daysAgo: 1 },
]
