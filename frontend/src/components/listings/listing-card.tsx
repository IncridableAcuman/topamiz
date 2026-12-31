import { CalendarDays, Images, Lock, MapPin } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { Skeleton } from '@/components/ui/skeleton'
import { nameIn } from '@/features/catalog/catalog'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { mediaUrl } from '@/features/listings/api'
import type { Listing } from '@/features/listings/types'
import { useLanguage } from '@/i18n'
import { formatDate, parseDateOnly } from '@/lib/format'
import { cn } from '@/lib/utils'
import { KindBadge } from './kind-badge'
import { displayStatus } from '@/features/listings/status'
import { StatusBadge } from './status-badge'

export function ListingCard({ listing, className, style }: { listing: Listing; className?: string; style?: React.CSSProperties }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const cover = listing.images[0]
  const status = displayStatus(listing)

  return (
    <Link
      to={`/listings/${listing.id}`}
      style={style}
      className={cn(
        'group relative flex flex-col overflow-hidden rounded-xl border border-border bg-card shadow-xs outline-none transition-all duration-300 hover:-translate-y-0.5 hover:shadow-lg hover:shadow-primary/5 focus-visible:ring-3 focus-visible:ring-ring/50',
        className,
      )}
    >
      <div className={cn('relative grid aspect-[4/3] place-items-center overflow-hidden', listing.kind === 'lost' ? 'bg-lost-soft/70' : 'bg-found-soft/70')}>
        {cover ? (
          <img
            src={mediaUrl(cover.thumb_url)}
            alt=""
            loading="lazy"
            decoding="async"
            className="size-full object-cover transition-transform duration-500 group-hover:scale-105"
          />
        ) : listing.images_hidden ? (
          <span className="flex flex-col items-center gap-2 text-xs font-medium text-muted-foreground">
            <Lock className="size-8" strokeWidth={1.5} aria-hidden /> {t('listings.card.photosHidden')}
          </span>
        ) : (
          <CategoryIcon
            icon={listing.category.icon}
            aria-hidden
            strokeWidth={1.5}
            className={cn('size-14 transition-transform duration-500 group-hover:scale-110 group-hover:-rotate-6', listing.kind === 'lost' ? 'text-lost/70' : 'text-found/70')}
          />
        )}
        <KindBadge kind={listing.kind} className="absolute left-3 top-3 bg-card/90 backdrop-blur" />
        {status !== 'active' && <StatusBadge listing={listing} className="absolute right-3 top-3" />}
        {listing.images.length > 1 && (
          <span className="absolute bottom-2.5 right-2.5 inline-flex items-center gap-1 rounded-full bg-foreground/70 px-2 py-0.5 text-[11px] font-medium text-background">
            <Images className="size-3" aria-hidden /> {listing.images.length}
          </span>
        )}
      </div>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <div>
          <p className="text-xs font-medium text-muted-foreground">{nameIn(listing.category.names, language)}</p>
          <h3 className="mt-1 line-clamp-2 font-semibold leading-snug transition-colors group-hover:text-primary">{listing.title}</h3>
        </div>
        <dl className="mt-auto space-y-1.5 text-sm text-muted-foreground">
          <div className="flex items-center gap-1.5">
            <MapPin className="size-3.5 shrink-0" aria-hidden />
            <dt className="sr-only">{t('listing.location')}</dt>
            <dd className="truncate">{[listing.place, nameIn(listing.region.names, language)].filter(Boolean).join(', ')}</dd>
          </div>
          <div className="flex items-center gap-1.5">
            <CalendarDays className="size-3.5 shrink-0" aria-hidden />
            <dt className="sr-only">{t('listing.date')}</dt>
            <dd>{formatDate(parseDateOnly(listing.occurred_on), language)}</dd>
          </div>
        </dl>
      </div>
    </Link>
  )
}

export function ListingCardSkeleton() {
  return (
    <div className="overflow-hidden rounded-xl border border-border bg-card">
      <Skeleton className="aspect-[4/3] rounded-none" />
      <div className="space-y-3 p-4">
        <Skeleton className="h-3 w-1/3" />
        <Skeleton className="h-4 w-4/5" />
        <Skeleton className="h-3 w-2/3" />
        <Skeleton className="h-3 w-1/2" />
      </div>
    </div>
  )
}
