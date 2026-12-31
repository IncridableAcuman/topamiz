import { useTranslation } from 'react-i18next'
import { displayStatus, type DisplayStatus } from '@/features/listings/status'
import type { Listing } from '@/features/listings/types'
import { cn } from '@/lib/utils'


const TONE: Record<DisplayStatus, string> = {
  active: 'bg-found-soft text-found',
  closed: 'bg-muted text-muted-foreground',
  expired: 'bg-accent text-accent-foreground',
  removed: 'bg-destructive/10 text-destructive',
}

export function StatusBadge({ listing, className }: { listing: Pick<Listing, 'status' | 'expired'>; className?: string }) {
  const { t } = useTranslation()
  const s = displayStatus(listing)
  return <span className={cn('inline-flex rounded-full px-2.5 py-0.5 text-xs font-semibold', TONE[s], className)}>{t(`listings.status.${s}`)}</span>
}
