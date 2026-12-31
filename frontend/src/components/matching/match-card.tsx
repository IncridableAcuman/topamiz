import { ArrowRight, Lock } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { KindBadge } from '@/components/listings/kind-badge'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { nameIn } from '@/features/catalog/catalog'
import { mediaUrl } from '@/features/listings/api'
import type { Match } from '@/features/matching/types'
import { useLanguage } from '@/i18n'
import { formatDate, parseDateOnly } from '@/lib/format'
import { cn } from '@/lib/utils'
import { MatchBadge } from './match-badge'
import { ScoreRing } from './score-ring'

/** A suggestion as a card: the other listing, its score and the top reasons. */
export function MatchCard({ match, showMine, className, style }: { match: Match; showMine?: boolean; className?: string; style?: React.CSSProperties }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const o = match.other
  const cover = o.images[0]
  const reasons = match.factors
    .filter((f) => f.verdict === 'match' && f.key !== 'category')
    .sort((a, b) => b.points - a.points)
    .slice(0, 3)
  return (
    <Link
      to={`/matches/${match.id}`}
      style={style}
      className={cn(
        'group flex flex-col gap-4 rounded-xl border bg-card p-4 outline-none transition-all hover:-translate-y-0.5 hover:shadow-md focus-visible:ring-3 focus-visible:ring-ring/50 sm:flex-row sm:items-center',
        match.confirmed ? 'border-found/50' : 'border-dashed border-primary/30',
        className,
      )}
    >
      <span className={cn('relative grid size-20 shrink-0 place-items-center overflow-hidden rounded-lg', o.kind === 'lost' ? 'bg-lost-soft' : 'bg-found-soft')}>
        {cover ? (
          <img src={mediaUrl(cover.thumb_url)} alt="" className="size-full object-cover" />
        ) : o.images_hidden ? (
          <Lock className="size-6 text-muted-foreground" aria-hidden />
        ) : (
          <CategoryIcon icon={o.category.icon} className={cn('size-8', o.kind === 'lost' ? 'text-lost/70' : 'text-found/70')} aria-hidden />
        )}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-1.5">
          <MatchBadge confirmed={match.confirmed} />
          <KindBadge kind={o.kind} />
        </span>
        <span className="mt-1.5 block truncate font-semibold group-hover:text-primary">{o.title}</span>
        <span className="block truncate text-xs text-muted-foreground">
          {nameIn(o.region.names, language)} · {formatDate(parseDateOnly(o.occurred_on), language)}
          {showMine && <> · {t('matching.forListing', { title: match.listing.title })}</>}
        </span>
        {reasons.length > 0 && (
          <span className="mt-2 flex flex-wrap gap-1">
            {reasons.map((f) => (
              <span key={f.key} className="rounded-full bg-found-soft px-2 py-0.5 text-[11px] font-medium text-found">
                ✓ {t(`matching.f.${f.key}`)}
              </span>
            ))}
          </span>
        )}
      </span>
      <span className="flex items-center gap-3 self-end sm:self-center">
        <ScoreRing score={match.score} />
        <span className="hidden items-center gap-1 text-sm font-medium text-primary sm:inline-flex">
          {t('matching.viewDetails')} <ArrowRight className="size-4 transition-transform group-hover:translate-x-0.5" aria-hidden />
        </span>
      </span>
    </Link>
  )
}
