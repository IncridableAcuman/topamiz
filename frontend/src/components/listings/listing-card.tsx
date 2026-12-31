import { CalendarDays, Gift, MapPin } from 'lucide-react'
import { CATEGORIES } from '@/data/categories'
import type { SampleListing } from '@/data/sample-listings'
import { formatUZS } from '@/lib/format'
import { cn } from '@/lib/utils'
import { KindBadge } from './kind-badge'

function daysAgoLabel(d: number) {
  if (d === 0) return 'Bugun'
  if (d === 1) return 'Kecha'
  return `${d} kun oldin`
}

export function ListingCard({ listing, sample = false }: { listing: SampleListing; sample?: boolean }) {
  const category = CATEGORIES.find((c) => c.slug === listing.category)
  const Icon = category?.icon

  return (
    <article className="group relative flex flex-col overflow-hidden rounded-xl border border-border bg-card shadow-xs transition-shadow hover:shadow-md">
      <div
        className={cn(
          'relative grid aspect-[4/3] place-items-center',
          listing.kind === 'lost' ? 'bg-lost-soft/70' : 'bg-found-soft/70',
        )}
      >
        {Icon && (
          <Icon
            aria-hidden
            strokeWidth={1.5}
            className={cn('size-14 transition-transform group-hover:scale-110', listing.kind === 'lost' ? 'text-lost/70' : 'text-found/70')}
          />
        )}
        <KindBadge kind={listing.kind} className="absolute left-3 top-3 bg-card/90" />
        {sample && (
          <span className="absolute right-3 top-3 rounded-full bg-foreground/80 px-2 py-0.5 text-[11px] font-medium text-background">Namuna</span>
        )}
      </div>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <div>
          <p className="text-xs font-medium text-muted-foreground">{category?.name}</p>
          <h3 className="mt-1 line-clamp-2 font-semibold leading-snug">{listing.title}</h3>
        </div>
        <dl className="mt-auto space-y-1.5 text-sm text-muted-foreground">
          <div className="flex items-center gap-1.5">
            <MapPin className="size-3.5 shrink-0" aria-hidden />
            <dt className="sr-only">Joylashuv</dt>
            <dd className="truncate">
              {listing.district}, {listing.region}
            </dd>
          </div>
          <div className="flex items-center gap-1.5">
            <CalendarDays className="size-3.5 shrink-0" aria-hidden />
            <dt className="sr-only">Sana</dt>
            <dd>{daysAgoLabel(listing.daysAgo)}</dd>
          </div>
        </dl>
        {listing.rewardTiyin ? (
          <p className="flex items-center gap-1.5 rounded-lg bg-accent px-2.5 py-1.5 text-sm font-semibold text-accent-foreground">
            <Gift className="size-4" aria-hidden /> Mukofot: {formatUZS(listing.rewardTiyin)}
          </p>
        ) : null}
      </div>
    </article>
  )
}
