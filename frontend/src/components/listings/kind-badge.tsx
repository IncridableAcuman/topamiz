import type { ListingKind } from '@/data/sample-listings'
import { cn } from '@/lib/utils'

const KIND_LABEL: Record<ListingKind, string> = { lost: "Yo'qolgan", found: 'Topilgan' }

export function KindBadge({ kind, className }: { kind: ListingKind; className?: string }) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold',
        kind === 'lost' ? 'bg-lost-soft text-lost' : 'bg-found-soft text-found',
        className,
      )}
    >
      <span aria-hidden className={cn('size-1.5 rounded-full', kind === 'lost' ? 'bg-lost' : 'bg-found')} />
      {KIND_LABEL[kind]}
    </span>
  )
}
