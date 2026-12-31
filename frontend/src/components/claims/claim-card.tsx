import { AlertTriangle, ArrowRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { mediaUrl } from '@/features/listings/api'
import type { ClaimSummary } from '@/features/claims/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import { ClaimStatusBadge } from './claim-status-badge'

export function ClaimCard({ claim, className, style }: { claim: ClaimSummary; className?: string; style?: React.CSSProperties }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const l = claim.listing
  const cover = l?.images[0]
  return (
    <Link
      to={`/claims/${claim.id}`}
      style={style}
      className={cn('group flex items-center gap-4 rounded-xl border bg-card p-4 transition-all hover:-translate-y-0.5 hover:shadow-md', className)}
    >
      <span className="grid size-14 shrink-0 place-items-center overflow-hidden rounded-lg bg-found-soft">
        {cover ? <img src={mediaUrl(cover.thumb_url)} alt="" className="size-full object-cover" /> : l && <CategoryIcon icon={l.category.icon} className="size-6 text-found/70" aria-hidden />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-1.5">
          <ClaimStatusBadge status={claim.status} />
          {claim.flags.length > 0 && (
            <span className="inline-flex items-center gap-1 rounded-full bg-lost-soft px-2 py-0.5 text-[11px] font-semibold text-lost">
              <AlertTriangle className="size-3" aria-hidden /> {claim.flags.length}
            </span>
          )}
        </span>
        <span className="mt-1 block truncate font-semibold group-hover:text-primary">{l?.title ?? '—'}</span>
        <span className="block truncate text-xs text-muted-foreground">
          {claim.role === 'finder' && claim.claimant && <>{t('claims.fromWho', { name: claim.claimant.display_name })} · </>}
          {formatDateTime(new Date(claim.created_at), language)}
        </span>
      </span>
      <ArrowRight className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5" aria-hidden />
    </Link>
  )
}
