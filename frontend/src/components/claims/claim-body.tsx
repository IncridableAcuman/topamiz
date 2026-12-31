import { AlertTriangle, BadgeCheck, EyeOff, Link2, MessageSquareText, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { KindBadge } from '@/components/listings/kind-badge'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { avatarSrc, initials } from '@/features/auth/avatar'
import { CategoryIcon } from '@/features/catalog/category-icon'
import type { Claim, ClaimEvent, Dispute } from '@/features/claims/types'
import type { Listing } from '@/features/listings/types'
import { mediaUrl } from '@/features/listings/api'
import { useLanguage } from '@/i18n'
import { formatDate, formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

function MiniListing({ label, listing: l }: { label: string; listing: Listing }) {
  const cover = l.images[0]
  return (
    <Link to={`/listings/${l.id}`} className="group flex items-center gap-3 rounded-xl border bg-card p-3 transition hover:shadow-sm">
      <span className={cn('grid size-14 shrink-0 place-items-center overflow-hidden rounded-lg', l.kind === 'lost' ? 'bg-lost-soft' : 'bg-found-soft')}>
        {cover ? <img src={mediaUrl(cover.thumb_url)} alt="" className="size-full object-cover" /> : <CategoryIcon icon={l.category.icon} className="size-6 opacity-60" aria-hidden />}
      </span>
      <span className="min-w-0">
        <span className="block text-xs text-muted-foreground">{label}</span>
        <span className="block truncate font-semibold group-hover:text-primary">{l.title}</span>
        <KindBadge kind={l.kind} className="mt-1" />
      </span>
    </Link>
  )
}

/** The evidence of a claim: listings, claimant, warnings, answers, proof. */
export function ClaimBody({ claim: c }: { claim: Claim }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const reviewer = c.role === 'finder' || c.role === 'staff'
  const secret = c.listing?.private_details
  return (
    <div className="space-y-6">
      <div className="grid gap-3 sm:grid-cols-2">
        {c.listing && <MiniListing label={t('listing.found')} listing={c.listing} />}
        {c.lost_listing ? (
          <MiniListing label={t('claims.linkedLost')} listing={c.lost_listing} />
        ) : (
          <div className="flex items-center gap-2 rounded-xl border border-dashed p-3 text-sm text-muted-foreground">
            <Link2 className="size-4" aria-hidden /> {t('claims.noLinkedLost')}
          </div>
        )}
      </div>

      {c.match_score != null && (
        <p className="flex flex-wrap items-center gap-2 rounded-xl border border-dashed border-primary/40 bg-primary/[0.03] px-4 py-3 text-sm">
          <Sparkles className="size-4 text-primary" aria-hidden />
          <span className="font-medium">{t('claims.matchScore', { score: c.match_score })}</span>
          <span className="text-muted-foreground">— {t('claims.matchScoreHint')}</span>
          {c.match_id && c.role !== 'staff' && (
            <Link to={`/matches/${c.match_id}`} className="font-medium text-primary hover:underline">
              {t('matching.viewDetails')}
            </Link>
          )}
        </p>
      )}

      {reviewer && c.claimant && (
        <div className="flex items-center gap-3 rounded-xl border bg-card p-4">
          <Avatar className="size-11">
            {c.claimant.avatar_url && <AvatarImage src={avatarSrc(c.claimant.avatar_url)} alt="" />}
            <AvatarFallback className="bg-secondary font-semibold">{initials(c.claimant.display_name)}</AvatarFallback>
          </Avatar>
          <div className="min-w-0 flex-1">
            <p className="text-xs text-muted-foreground">{t('claims.claimant')}</p>
            <p className="truncate font-semibold">{c.claimant.display_name}</p>
            <p className="text-xs text-muted-foreground">{t('claims.memberSince', { date: formatDate(new Date(c.claimant.member_since), language) })}</p>
          </div>
          {c.claimant.email_verified && (
            <span className="inline-flex items-center gap-1 text-xs font-medium text-found">
              <BadgeCheck className="size-4" aria-hidden /> {t('claims.emailVerified')}
            </span>
          )}
        </div>
      )}

      {reviewer && c.flags.length > 0 && (
        <div role="note" className="rounded-xl border border-lost/40 bg-lost-soft/50 p-4">
          <p className="flex items-center gap-2 text-sm font-semibold text-lost">
            <AlertTriangle className="size-4" aria-hidden /> {t('claims.flagsTitle')}
          </p>
          <ul className="mt-2 list-inside list-disc space-y-0.5 text-sm">
            {c.flags.map((f) => (
              <li key={f}>{t(`claims.flag_${f}`)}</li>
            ))}
          </ul>
          <p className="mt-2 text-xs text-muted-foreground">{t('claims.flagsHint')}</p>
        </div>
      )}

      <div className={cn('grid gap-4', reviewer && 'lg:grid-cols-[1fr_280px]')}>
        <section aria-labelledby="qa-title" className="space-y-4 rounded-2xl border bg-card p-5">
          <h2 id="qa-title" className="flex items-center gap-2 font-semibold">
            <MessageSquareText className="size-4 text-primary" aria-hidden /> {t('claims.qaTitle')}
          </h2>
          {c.questions.length > 0 && (
            <ol className="space-y-3">
              {c.questions.map((q) => (
                <li key={q.position} className="rounded-lg bg-muted/40 p-3">
                  {q.round > 0 && <span className="mb-1 inline-block rounded bg-lost-soft px-1.5 text-[11px] font-semibold text-lost">{t('claims.followUp', { n: q.round })}</span>}
                  <p className="text-sm font-medium">{q.question}</p>
                  <p className={cn('mt-1 whitespace-pre-line text-sm [overflow-wrap:anywhere]', !q.answer && 'italic text-muted-foreground')}>{q.answer ?? t('claims.noAnswer')}</p>
                </li>
              ))}
            </ol>
          )}
          <div>
            <p className="text-sm font-medium">{t('claims.proofTitle')}</p>
            <p className="mt-1 whitespace-pre-line text-sm leading-relaxed text-foreground/90 [overflow-wrap:anywhere]">{c.proof}</p>
          </div>
        </section>
        {reviewer && (
          <aside className="h-fit rounded-2xl border border-primary/30 bg-primary/5 p-4 lg:sticky lg:top-24">
            <p className="flex items-center gap-2 text-sm font-semibold">
              <EyeOff className="size-4 text-primary" aria-hidden /> {c.role === 'staff' ? t('staff.finderSecret') : t('claims.yourSecret')}
            </p>
            {c.role === 'finder' && <p className="mt-1 text-xs text-muted-foreground">{t('claims.yourSecretHint')}</p>}
            <p className={cn('mt-3 whitespace-pre-line text-sm [overflow-wrap:anywhere]', !secret && 'italic text-muted-foreground')}>{secret || t('claims.yourSecretEmpty')}</p>
          </aside>
        )}
      </div>
    </div>
  )
}

export function ClaimTimeline({ events }: { events: ClaimEvent[] }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  return (
    <section aria-labelledby="history-title" className="rounded-2xl border bg-card p-5">
      <h2 id="history-title" className="font-semibold">
        {t('claims.history')}
      </h2>
      <ol className="mt-4 space-y-0">
        {events.map((e, i) => (
          <li key={i} className="relative flex gap-3 pb-4 last:pb-0">
            {i < events.length - 1 && <span className="absolute left-[5px] top-3 h-full w-px bg-border" aria-hidden />}
            <span className={cn('relative mt-1.5 size-[11px] shrink-0 rounded-full border-2 border-card', i === events.length - 1 ? 'bg-primary' : 'bg-muted-foreground/40')} />
            <div className="min-w-0">
              <p className="text-sm font-medium">{t(`claims.ev_${e.kind}` as never)}</p>
              <p className="text-xs text-muted-foreground">
                {t(`claims.actor_${e.actor_role}`)} · {formatDateTime(new Date(e.created_at), language)}
              </p>
            </div>
          </li>
        ))}
      </ol>
    </section>
  )
}

const DSTATUS: Record<Dispute['status'], string> = {
  open: 'bg-lost-soft text-lost',
  investigating: 'bg-primary/10 text-primary',
  resolved: 'bg-found-soft text-found',
  dismissed: 'bg-muted text-muted-foreground',
}

export function DisputeCard({ dispute: d }: { dispute: Dispute }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  return (
    <div className="rounded-xl border bg-card p-4">
      <div className="flex flex-wrap items-center gap-2">
        <span className={cn('rounded-full px-2.5 py-0.5 text-xs font-semibold', DSTATUS[d.status])}>{t(`disputes.status_${d.status}`)}</span>
        <span className="text-sm font-medium">{t(`disputes.reason_${d.reason}`)}</span>
        <span className="text-xs text-muted-foreground">
          {t(`disputes.openedBy_${d.opener_role}`)} · {formatDateTime(new Date(d.created_at), language)}
        </span>
      </div>
      {d.description && <p className="mt-2 whitespace-pre-line text-sm text-muted-foreground [overflow-wrap:anywhere]">{d.description}</p>}
      {d.outcome && <p className="mt-3 text-sm font-semibold">{t(`disputes.outcome_${d.outcome}`)}</p>}
      {d.resolution && (
        <div className="mt-2 rounded-lg bg-muted/50 p-3">
          <p className="text-xs font-medium text-muted-foreground">{t('disputes.resolution')}</p>
          <p className="mt-1 whitespace-pre-line text-sm [overflow-wrap:anywhere]">{d.resolution}</p>
        </div>
      )}
    </div>
  )
}
