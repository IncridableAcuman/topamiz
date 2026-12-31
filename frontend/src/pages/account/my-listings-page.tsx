import { Loader2, Plus, Inbox } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { KindBadge } from '@/components/listings/kind-badge'
import { ListingOwnerActions } from '@/components/listings/listing-actions'
import { StatusBadge } from '@/components/listings/status-badge'
import { displayStatus, type DisplayStatus } from '@/features/listings/status'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { mediaUrl } from '@/features/listings/api'
import { useMyListings } from '@/features/listings/hooks'
import { useLanguage } from '@/i18n'
import { formatDate } from '@/lib/format'
import { cn } from '@/lib/utils'

type Filter = 'all' | Exclude<DisplayStatus, 'removed'>
const FILTERS = [
  { value: 'all', key: 'listings.mine.filterAll' },
  { value: 'active', key: 'listings.mine.filterActive' },
  { value: 'closed', key: 'listings.mine.filterClosed' },
  { value: 'expired', key: 'listings.mine.filterExpired' },
] as const satisfies readonly { value: Filter; key: string }[]

export function MyListingsPage() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const [filter, setFilter] = useState<Filter>('all')
  const { data, isPending, isError, refetch, hasNextPage, fetchNextPage, isFetchingNextPage } = useMyListings()
  const all = data?.pages.flatMap((p) => p.items) ?? []
  const items = filter === 'all' ? all : all.filter((l) => displayStatus(l) === filter)

  return (
    <div className="animate-in space-y-6 fade-in duration-300">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-lg font-semibold">{t('listings.mine.title')}</h2>
          <p className="text-sm text-muted-foreground">{t('listings.mine.lead')}</p>
        </div>
        <Link to="/post" className={buttonVariants({ size: 'sm' })}>
          <Plus aria-hidden /> {t('nav.post')}
        </Link>
      </div>

      {all.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {FILTERS.map((f) => {
            const count = f.value === 'all' ? all.length : all.filter((l) => displayStatus(l) === f.value).length
            return (
              <button
                key={f.value}
                type="button"
                aria-pressed={filter === f.value}
                onClick={() => setFilter(f.value)}
                className={cn(
                  'rounded-full border px-3 py-1 text-xs font-medium transition',
                  filter === f.value ? 'border-primary bg-primary text-primary-foreground' : 'border-border text-muted-foreground hover:text-foreground',
                )}
              >
                {t(f.key)} <span className="opacity-70">{count}</span>
              </button>
            )
          })}
        </div>
      )}

      {isPending ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }, (_, i) => (
            <Skeleton key={i} className="h-28 rounded-xl" />
          ))}
        </div>
      ) : isError ? (
        <EmptyState icon={Inbox} title={t('listings.browse.loadError')}>
          <Button variant="outline" onClick={() => refetch()}>
            {t('common.retry')}
          </Button>
        </EmptyState>
      ) : items.length === 0 ? (
        <EmptyState icon={Inbox} title={t('listings.mine.empty')} hint={filter === 'all' ? t('listings.mine.emptyHint') : undefined}>
          {filter === 'all' && (
            <Link to="/post" className={buttonVariants({ size: 'lg' })}>
              <Plus aria-hidden /> {t('nav.post')}
            </Link>
          )}
        </EmptyState>
      ) : (
        <ul className="space-y-3">
          {items.map((l, i) => {
            const cover = l.images[0]
            return (
              <li
                key={l.id}
                className="flex animate-in flex-col gap-4 rounded-xl border border-border bg-card p-4 fill-mode-both fade-in slide-in-from-bottom-2 duration-300 sm:flex-row sm:items-center"
                style={{ animationDelay: `${i * 40}ms` }}
              >
                <Link to={`/listings/${l.id}`} className="flex min-w-0 flex-1 items-center gap-4">
                  <span className={cn('grid size-16 shrink-0 place-items-center overflow-hidden rounded-lg', l.kind === 'lost' ? 'bg-lost-soft' : 'bg-found-soft')}>
                    {cover ? (
                      <img src={mediaUrl(cover.thumb_url)} alt="" className="size-full object-cover" />
                    ) : (
                      <CategoryIcon icon={l.category.icon} className={cn('size-7', l.kind === 'lost' ? 'text-lost/70' : 'text-found/70')} aria-hidden />
                    )}
                  </span>
                  <span className="min-w-0">
                    <span className="flex flex-wrap items-center gap-1.5">
                      <KindBadge kind={l.kind} />
                      <StatusBadge listing={l} />
                    </span>
                    <span className="mt-1.5 block truncate font-semibold hover:text-primary">{l.title}</span>
                    <span className="block text-xs text-muted-foreground">{t('listings.mine.created', { date: formatDate(new Date(l.created_at), language) })}</span>
                  </span>
                </Link>
                <ListingOwnerActions listing={l} compact />
              </li>
            )
          })}
        </ul>
      )}
      {hasNextPage && (
        <div className="flex justify-center">
          <Button variant="outline" onClick={() => fetchNextPage()} disabled={isFetchingNextPage}>
            {isFetchingNextPage && <Loader2 className="animate-spin" aria-hidden />}
            {t('listings.browse.loadMore')}
          </Button>
        </div>
      )}
    </div>
  )
}
