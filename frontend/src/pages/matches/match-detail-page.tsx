import { ArrowLeft, CalendarDays, EyeOff, FileQuestion, Flag, Info, Lock, MapPin, RotateCcw, ShieldQuestion } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'
import { EmptyState } from '@/components/empty-state'
import { KindBadge } from '@/components/listings/kind-badge'
import { StatusBadge } from '@/components/listings/status-badge'
import { FactorList } from '@/components/matching/factor-list'
import { MatchBadge } from '@/components/matching/match-badge'
import { ReportDialog } from '@/components/matching/report-dialog'
import { ScoreRing } from '@/components/matching/score-ring'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { nameIn } from '@/features/catalog/catalog'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { mediaUrl } from '@/features/listings/api'
import type { Listing } from '@/features/listings/types'
import { strength } from '@/features/matching/explain'
import { useDismissMatch, useMatch, useRestoreMatch } from '@/features/matching/hooks'
import type { Match } from '@/features/matching/types'
import { useLanguage } from '@/i18n'
import { ApiError } from '@/lib/api'
import { formatDate, parseDateOnly } from '@/lib/format'
import { cn } from '@/lib/utils'

export function MatchDetailPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const { data, isPending, error, refetch } = useMatch(id)
  if (isPending) {
    return (
      <section className="mx-auto max-w-5xl space-y-4 px-4 py-10 sm:px-6">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-40 rounded-2xl" />
        <Skeleton className="h-80 rounded-2xl" />
      </section>
    )
  }
  if (error || !data) {
    const missing = error instanceof ApiError && (error.status === 404 || error.status === 400)
    return (
      <section className="mx-auto max-w-3xl px-4 py-16 sm:px-6">
        <EmptyState icon={FileQuestion} title={missing ? t('matching.notFound') : t('listings.browse.loadError')} hint={missing ? t('matching.notFoundHint') : undefined}>
          {missing ? (
            <Link to="/account/matches" className={buttonVariants({ size: 'lg' })}>
              {t('matching.seeAll')}
            </Link>
          ) : (
            <Button size="lg" variant="outline" onClick={() => refetch()}>
              {t('common.retry')}
            </Button>
          )}
        </EmptyState>
      </section>
    )
  }
  return <MatchView match={data} />
}

function MatchView({ match: m }: { match: Match }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const dismiss = useDismissMatch(m.id)
  const restore = useRestoreMatch(m.id)
  const [reporting, setReporting] = useState(false)
  const otherLive = m.other.status === 'active' && !m.other.expired
  const notice = m.feedback === 'reported' ? t('matching.feedbackReported') : m.feedback === 'dismissed' ? t('matching.feedbackDismissed') : m.outdated ? t('matching.outdated') : !otherLive ? t('matching.otherInactive') : null

  return (
    <section className="mx-auto max-w-5xl animate-in px-4 py-8 fade-in slide-in-from-bottom-2 duration-500 sm:px-6 md:py-12">
      <button type="button" onClick={() => navigate(-1)} className="mb-6 inline-flex items-center gap-1.5 text-sm text-muted-foreground transition hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {t('listings.detail.back')}
      </button>

      <header
        className={cn(
          'flex flex-col gap-5 rounded-2xl border p-5 sm:flex-row sm:items-center sm:p-6',
          m.confirmed ? 'border-found/50 bg-found-soft/40' : 'border-dashed border-primary/40 bg-primary/[0.03]',
        )}
      >
        <ScoreRing score={m.score} size={88} />
        <div className="min-w-0 flex-1">
          <MatchBadge confirmed={m.confirmed} />
          <h1 className="mt-2 text-2xl font-bold tracking-tight">{t(`matching.${strength(m.score)}`)}</h1>
          <p className="mt-1 flex items-start gap-1.5 text-sm text-muted-foreground">
            <Info className="mt-0.5 size-4 shrink-0" aria-hidden />
            {m.confirmed ? t('matching.confirmedHint') : t('matching.suggestionHint')}
          </p>
        </div>
        <div className="flex flex-wrap gap-2 sm:flex-col">
          {m.feedback ? (
            m.feedback === 'dismissed' && (
              <Button
                variant="outline"
                disabled={restore.isPending}
                onClick={() => restore.mutate(undefined, { onSuccess: () => toast.success(t('matching.restored')), onError: (e) => toast.error(e.message) })}
              >
                <RotateCcw aria-hidden /> {t('matching.restore')}
              </Button>
            )
          ) : (
            <>
              <Button
                variant="outline"
                disabled={dismiss.isPending}
                onClick={() => dismiss.mutate(undefined, { onSuccess: () => toast.success(t('matching.dismissed')), onError: (e) => toast.error(e.message) })}
              >
                <EyeOff aria-hidden /> {t('matching.dismiss')}
              </Button>
              <Button variant="ghost" className="text-destructive hover:bg-destructive/10 hover:text-destructive" onClick={() => setReporting(true)}>
                <Flag aria-hidden /> {t('matching.report')}
              </Button>
            </>
          )}
        </div>
      </header>

      {notice && (
        <p role="status" className="mt-4 rounded-xl border bg-muted/50 px-4 py-3 text-sm text-muted-foreground">
          {notice}
        </p>
      )}

      <div className="mt-6 grid gap-4 md:grid-cols-2">
        <Side label={t('matching.yourListing')} listing={m.listing} />
        <Side label={t('matching.otherListing')} listing={m.other} />
      </div>

      <div className="mt-6 grid gap-6 lg:grid-cols-[1fr_300px]">
        <section aria-labelledby="why-title" className="rounded-2xl border bg-card p-5 sm:p-6">
          <h2 id="why-title" className="text-lg font-semibold">
            {t('matching.why')}
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">{t('matching.whyLead')}</p>
          <div className="mt-3">
            <FactorList factors={m.factors} />
          </div>
          <p className="mt-3 flex justify-between border-t pt-3 text-sm font-semibold">
            <span>{t('matching.scoreLabel')}</span>
            <span className="tabular-nums">{m.score} / 100</span>
          </p>
        </section>
        <aside className="h-fit rounded-2xl border border-dashed bg-muted/30 p-5">
          <ShieldQuestion className="size-6 text-primary" aria-hidden />
          {m.side === 'lost' ? (
            m.confirmed ? (
              <p className="mt-3 text-sm text-found">{t('matching.confirmedHint')}</p>
            ) : (
              <>
                <Link
                  to={`/listings/${m.other.id}/claim?lost=${m.listing.id}`}
                  className={cn(buttonVariants(), 'mt-3 w-full', (!otherLive || m.feedback) && 'pointer-events-none opacity-50')}
                  aria-disabled={!otherLive || !!m.feedback}
                >
                  {t('claims.claimFromMatch')}
                </Link>
                <p className="mt-3 text-sm text-muted-foreground">{t('claims.ctaHint')}</p>
              </>
            )
          ) : (
            <p className="mt-3 text-sm text-muted-foreground">{t('claims.claimFromMatchFound')}</p>
          )}
        </aside>
      </div>
      <ReportDialog matchId={m.id} open={reporting} onOpenChange={setReporting} />
    </section>
  )
}

function Side({ label, listing: l }: { label: string; listing: Listing }) {
  const { language } = useLanguage()
  const cover = l.images[0]
  return (
    <Link to={`/listings/${l.id}`} className="group overflow-hidden rounded-2xl border bg-card transition hover:shadow-md">
      <div className={cn('relative grid aspect-[16/9] place-items-center', l.kind === 'lost' ? 'bg-lost-soft/70' : 'bg-found-soft/70')}>
        {cover ? (
          <img src={mediaUrl(cover.url)} alt="" className="size-full object-cover" />
        ) : l.images_hidden ? (
          <Lock className="size-8 text-muted-foreground" aria-hidden />
        ) : (
          <CategoryIcon icon={l.category.icon} className={cn('size-12', l.kind === 'lost' ? 'text-lost/60' : 'text-found/60')} aria-hidden />
        )}
        <span className="absolute left-3 top-3 rounded-full bg-background/90 px-2.5 py-0.5 text-xs font-semibold backdrop-blur">{label}</span>
      </div>
      <div className="p-4">
        <div className="flex flex-wrap gap-1.5">
          <KindBadge kind={l.kind} />
          <StatusBadge listing={l} />
        </div>
        <h3 className="mt-2 font-semibold group-hover:text-primary [overflow-wrap:anywhere]">{l.title}</h3>
        <dl className="mt-2 space-y-1 text-sm text-muted-foreground">
          <div className="flex items-center gap-1.5">
            <CategoryIcon icon={l.category.icon} className="size-4" aria-hidden />
            <dd>{nameIn(l.category.names, language)}</dd>
          </div>
          <div className="flex items-center gap-1.5">
            <MapPin className="size-4" aria-hidden />
            <dd className="truncate">
              {nameIn(l.region.names, language)}
              {l.place && `, ${l.place}`}
            </dd>
          </div>
          <div className="flex items-center gap-1.5">
            <CalendarDays className="size-4" aria-hidden />
            <dd>{formatDate(parseDateOnly(l.occurred_on), language)}</dd>
          </div>
        </dl>
      </div>
    </Link>
  )
}
