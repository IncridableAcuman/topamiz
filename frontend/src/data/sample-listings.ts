/**
 * Illustrative listings for the landing page until the listings API
 * exists (Phase 2). Rendered with a visible "Namuna" badge so nobody
 * mistakes them for real posts.
 */
export type ListingKind = 'lost' | 'found'

export type SampleListing = {
  id: string
  kind: ListingKind
  title: string
  category: string
  region: string
  district: string
  daysAgo: number
  rewardTiyin?: number
}

export const SAMPLE_LISTINGS: SampleListing[] = [
  { id: 's1', kind: 'lost', title: 'Qora iPhone 15, shaffof g‘ilofda', category: 'phones', region: 'Xorazm', district: 'Urganch', daysAgo: 1, rewardTiyin: 30_000_000 },
  { id: 's2', kind: 'found', title: 'Jigarrang charm hamyon', category: 'wallets', region: 'Toshkent shahri', district: 'Chilonzor', daysAgo: 0 },
  { id: 's3', kind: 'lost', title: 'Talaba guvohnomasi va ID karta', category: 'documents', region: 'Samarqand', district: 'Samarqand sh.', daysAgo: 3 },
  { id: 's4', kind: 'found', title: 'Mashina kaliti, ko‘k brelok bilan', category: 'keys', region: 'Xorazm', district: 'Xiva', daysAgo: 2 },
  { id: 's5', kind: 'lost', title: 'Kulrang MacBook Air ryukzakda', category: 'electronics', region: 'Toshkent shahri', district: 'Yunusobod', daysAgo: 4, rewardTiyin: 50_000_000 },
  { id: 's6', kind: 'found', title: 'Oq mushuk, qizil bo‘yinbog‘li', category: 'pets', region: 'Buxoro', district: 'Buxoro sh.', daysAgo: 1 },
]
