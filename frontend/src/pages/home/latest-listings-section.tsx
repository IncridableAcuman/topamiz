import { ArrowRight, Inbox, Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { ListingCard, ListingCardSkeleton } from '@/components/listings/listing-card'
import { buttonVariants } from '@/components/ui/button'
import { useListingSearch } from '@/features/listings/hooks'
import type { ListingKind } from '@/features/listings/types'
import { cn } from '@/lib/utils'

type Filter = 'all' | ListingKind
const FILTERS = [
  { value: 'all', key: 'home.latest.all' },
  { value: 'lost', key: 'listing.lost' },
  { value: 'found', key: 'listing.found' },
] as const satisfies readonly { value: Filter; key: string }[]

export function LatestListingsSection() {
  const { t } = useTranslation()
  const [filter, setFilter] = useState<Filter>('all')
  const { data, isPending, isError } = useListingSearch(filter === 'all' ? {} : { kind: filter }, 6)
  const items = data?.pages[0]?.items ?? []

  return (
    <section className="mx-auto max-w-6xl px-4 pb-16 sm:px-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-semibold text-primary">{t('home.latest.eyebrow')}</p>
          <h2 className="mt-2 text-3xl font-bold">{t('home.latest.title')}</h2>
          <p className="mt-2 text-sm text-muted-foreground">{t('listings.home.note')}</p>
        </div>
        <div role="tablist" aria-label={t('home.latest.filterLabel')} className="inline-flex self-start rounded-lg bg-muted p-1 sm:self-auto">
          {FILTERS.map((f) => (
            <button
              key={f.value}
              role="tab"
              aria-selected={filter === f.value}
              onClick={() => setFilter(f.value)}
              className={cn(
                'rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
                filter === f.value ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground',
              )}
            >
              {t(f.key)}
            </button>
          ))}
        </div>
      </div>
      <div className="mt-8">
        {isPending ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {Array.from({ length: 3 }, (_, i) => (
              <ListingCardSkeleton key={i} />
            ))}
          </div>
        ) : items.length === 0 || isError ? (
          <EmptyState icon={Inbox} title={t('listings.home.emptyTitle')} hint={t('listings.home.emptyHint')}>
            <Link to="/post" className={buttonVariants({ size: 'lg' })}>
              <Plus aria-hidden /> {t('nav.post')}
            </Link>
          </EmptyState>
        ) : (
          <div key={filter} className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((l, i) => (
              <ListingCard key={l.id} listing={l} className="animate-in fill-mode-both fade-in slide-in-from-bottom-3 duration-500" style={{ animationDelay: `${i * 60}ms` }} />
            ))}
          </div>
        )}
      </div>
      <div className="mt-8 flex justify-center gap-6 text-sm font-medium">
        <Link to="/lost" className="inline-flex items-center gap-1 text-lost hover:underline">
          {t('home.latest.allLost')} <ArrowRight className="size-4" aria-hidden />
        </Link>
        <Link to="/found" className="inline-flex items-center gap-1 text-found hover:underline">
          {t('home.latest.allFound')} <ArrowRight className="size-4" aria-hidden />
        </Link>
      </div>
    </section>
  )
}
