import type { TFunction } from 'i18next'
import { type Category, type Region, nameIn } from '@/features/catalog/catalog'
import type { Language } from '@/i18n'
import type { Factor } from './types'

type Lookups = { categories: Category[]; regions: Region[]; language: Language }

/** One human sentence for a factor, in the UI language. */
export function explain(f: Factor, t: TFunction, { categories, regions, language }: Lookups): string {
  const cat = (slug?: string) => {
    const c = categories.find((x) => x.slug === slug)
    return c ? nameIn(c.names, language) : (slug ?? '')
  }
  const reg = (slug?: string) => {
    const r = regions.find((x) => x.slug === slug)
    return r ? nameIn(r.names, language) : (slug ?? '')
  }
  const shared = (f.shared ?? []).join(', ')
  const days = Math.abs(f.days ?? 0)
  const v = { lost: f.lost ?? '', found: f.found ?? '', shared, km: f.km ?? 0, days }
  switch (f.key) {
    case 'category':
      return t(`matching.x.category_${f.verdict === 'unknown' ? 'mismatch' : f.verdict}`, { lost: cat(f.lost), found: cat(f.found) })
    case 'location':
      if (f.verdict === 'match') return t(shared ? 'matching.x.location_matchPlace' : 'matching.x.location_match', { lost: reg(f.lost), shared })
      return t(f.verdict === 'partial' ? 'matching.x.location_partial' : 'matching.x.location_mismatch', { lost: reg(f.lost), found: reg(f.found), km: f.km ?? 0 })
    case 'date':
      if ((f.days ?? 0) < -1) return t('matching.x.date_before')
      return t(`matching.x.date_${f.verdict === 'unknown' ? 'mismatch' : f.verdict}`, { days })
    case 'title':
      return t(`matching.x.title_${f.verdict === 'unknown' ? 'mismatch' : f.verdict}`, v)
    default:
      return t(`matching.x.${f.key}_${f.verdict}` as never, v)
  }
}

export type Strength = 'strong' | 'medium' | 'weak'
export const strength = (score: number): Strength => (score >= 75 ? 'strong' : score >= 60 ? 'medium' : 'weak')
