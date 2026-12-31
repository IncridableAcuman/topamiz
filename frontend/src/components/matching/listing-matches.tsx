import { ArrowRight, Radar, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { ListingCard, ListingCardSkeleton } from '@/components/listings/listing-card'
import { Skeleton } from '@/components/ui/skeleton'
import { useListingMatches, useSimilar } from '@/features/matching/hooks'
import type { Listing } from '@/features/listings/types'
import { MatchCard } from './match-card'

/** Owner-only: algorithmic suggestions of the other kind for this listing. */
export function ListingMatches({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const active = listing.status === 'active' && !listing.expired
  const { data = [], isPending } = useListingMatches(listing.id, true)
  return (
    <section aria-labelledby="matches-title" className="mt-12">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 id="matches-title" className="flex items-center gap-2 text-xl font-bold tracking-tight">
            <Sparkles className="size-5 text-primary" aria-hidden /> {t('matching.sectionTitle')}
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">{t(listing.kind === 'lost' ? 'matching.sectionLeadLost' : 'matching.sectionLeadFound')}</p>
        </div>
        <Link to="/account/matches" className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline">
          {t('matching.seeAll')} <ArrowRight className="size-4" aria-hidden />
        </Link>
      </div>
      <div className="mt-4 space-y-3">
        {isPending ? (
          <Skeleton className="h-28 rounded-xl" />
        ) : data.length === 0 ? (
          <div className="flex items-center gap-3 rounded-xl border border-dashed p-5 text-sm text-muted-foreground">
            <Radar className="size-5 shrink-0 text-primary motion-safe:animate-pulse" aria-hidden />
            {active ? t('matching.sectionEmpty') : t('matching.sectionInactive')}
          </div>
        ) : (
          data.map((m, i) => (
            <MatchCard key={m.id} match={m} className="animate-in fill-mode-both fade-in slide-in-from-bottom-2 duration-300" style={{ animationDelay: `${i * 60}ms` }} />
          ))
        )}
      </div>
    </section>
  )
}

/** Public: listings of the same kind that look alike. Hidden when none. */
export function SimilarListings({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const { data = [], isPending } = useSimilar(listing.id)
  if (!isPending && data.length === 0) return null
  return (
    <section aria-labelledby="similar-title" className="mt-12">
      <h2 id="similar-title" className="text-xl font-bold tracking-tight">
        {t('matching.similarTitle')}
      </h2>
      <div className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {isPending
          ? Array.from({ length: 3 }, (_, i) => <ListingCardSkeleton key={i} />)
          : data.map((s, i) => (
              <ListingCard key={s.listing.id} listing={s.listing} className="animate-in fill-mode-both fade-in duration-300" style={{ animationDelay: `${i * 50}ms` }} />
            ))}
      </div>
    </section>
  )
}
