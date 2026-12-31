import { ArrowLeft, Check, CheckCircle2, Clock, FileQuestion, Flag, HelpCircle, Loader2, MessageCircleQuestion, MessagesSquare, X } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'
import { ClaimBody, ClaimTimeline, DisputeCard } from '@/components/claims/claim-body'
import { ApproveDialog, AskDialog, CancelDialog, DisputeDialog, RejectDialog } from '@/components/claims/claim-dialogs'
import { ClaimStatusBadge } from '@/components/claims/claim-status-badge'
import { HandoverPanel } from '@/components/messaging/handover-panel'
import { RewardPanel } from '@/components/rewards/reward-panel'
import { useClaimConversation } from '@/features/messaging/hooks'
import { EmptyState } from '@/components/empty-state'
import { Button, buttonVariants } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useAnswerClaim, useClaim } from '@/features/claims/hooks'
import { type Claim, isOpen } from '@/features/claims/types'
import { useLanguage } from '@/i18n'
import { ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

const ANSWER_DAYS = 7

export function ClaimDetailPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const { data, isPending, error, refetch } = useClaim(id)
  if (isPending) {
    return (
      <section className="mx-auto max-w-5xl space-y-4 px-4 py-10 sm:px-6">
        <Skeleton className="h-8 w-56" />
        <Skeleton className="h-24 rounded-2xl" />
        <Skeleton className="h-72 rounded-2xl" />
      </section>
    )
  }
  if (error || !data) {
    const missing = error instanceof ApiError && (error.status === 404 || error.status === 400)
    return (
      <section className="mx-auto max-w-3xl px-4 py-16 sm:px-6">
        <EmptyState icon={FileQuestion} title={missing ? t('claims.notFound') : t('listings.browse.loadError')} hint={missing ? t('claims.notFoundHint') : undefined}>
          {missing ? (
            <Link to="/account/claims" className={buttonVariants({ size: 'lg' })}>
              {t('claims.pageTitle')}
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
  return <ClaimView claim={data} />
}

function Stepper({ claim: c }: { claim: Claim }) {
  const { t } = useTranslation()
  const decided = !isOpen(c.status)
  const steps = [
    { label: t('claims.stepSubmitted'), done: true },
    { label: t('claims.stepReview'), done: decided, current: !decided },
    { label: decided ? t(`claims.status_${c.status}`) : t('claims.stepDecision'), done: decided, bad: decided && c.status !== 'approved' },
  ]
  return (
    <ol className="flex items-center gap-2" aria-label={t('claims.history')}>
      {steps.map((s, i) => (
        <li key={i} className="flex flex-1 items-center gap-2">
          <span
            className={cn(
              'grid size-7 shrink-0 place-items-center rounded-full text-xs font-bold transition-colors',
              s.bad ? 'bg-muted text-muted-foreground' : s.done ? 'bg-found text-white' : s.current ? 'bg-primary text-primary-foreground motion-safe:animate-pulse' : 'bg-muted text-muted-foreground',
            )}
          >
            {s.bad ? <X className="size-3.5" aria-hidden /> : s.done ? <Check className="size-3.5" aria-hidden /> : i + 1}
          </span>
          <span className={cn('truncate text-xs font-medium sm:text-sm', !s.done && !s.current && 'text-muted-foreground')}>{s.label}</span>
          {i < steps.length - 1 && <span className={cn('h-px flex-1', s.done ? 'bg-found' : 'bg-border')} aria-hidden />}
        </li>
      ))}
    </ol>
  )
}

function ClaimView({ claim: c }: { claim: Claim }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const navigate = useNavigate()
  const [dialog, setDialog] = useState<null | 'approve' | 'reject' | 'ask' | 'cancel' | 'dispute'>(null)
  const close = (o: boolean) => !o && setDialog(null)

  let banner: { tone: string; Icon: typeof Clock; text: string } | null = null
  if (c.status === 'pending') banner = c.role === 'finder' ? { tone: 'primary', Icon: HelpCircle, text: t('claims.yourTurnReview') } : { tone: 'muted', Icon: Clock, text: t('claims.waitingFinder') }
  if (c.status === 'info_requested')
    banner = c.role === 'claimant' ? { tone: 'lost', Icon: MessageCircleQuestion, text: t('claims.yourTurnAnswer') } : { tone: 'muted', Icon: Clock, text: t('claims.waitingClaimant') }
  if (c.status === 'approved') banner = { tone: 'found', Icon: CheckCircle2, text: t(c.role === 'claimant' ? 'claims.approvedClaimant' : 'claims.approvedFinder') }

  return (
    <section className="mx-auto max-w-5xl animate-in px-4 py-8 fade-in slide-in-from-bottom-2 duration-500 sm:px-6 md:py-12">
      <button type="button" onClick={() => navigate(-1)} className="mb-6 inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {t('listings.detail.back')}
      </button>

      <header className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div className="min-w-0">
          <p className="text-sm font-medium text-muted-foreground">{t(c.role === 'finder' ? 'claims.roleFinder' : 'claims.roleClaimant')}</p>
          <h1 className="mt-1 truncate text-2xl font-bold tracking-tight md:text-3xl">{c.listing?.title}</h1>
          <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <ClaimStatusBadge status={c.status} />
            {c.expires_at && <span>{t('claims.expiresIn', { date: formatDateTime(new Date(c.expires_at), language) })}</span>}
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          {c.can.approve && (
            <Button onClick={() => setDialog('approve')} className="bg-found text-white hover:bg-found/90">
              <Check aria-hidden /> {t('claims.approve')}
            </Button>
          )}
          {c.can.ask && (
            <Button variant="outline" onClick={() => setDialog('ask')}>
              <MessageCircleQuestion aria-hidden /> {t('claims.ask')}
            </Button>
          )}
          {c.can.reject && (
            <Button variant="outline" className="text-destructive hover:bg-destructive/10 hover:text-destructive" onClick={() => setDialog('reject')}>
              <X aria-hidden /> {t('claims.reject')}
            </Button>
          )}
          {c.can.cancel && (
            <Button variant="ghost" onClick={() => setDialog('cancel')}>
              {t('claims.cancel')}
            </Button>
          )}
          {c.can.dispute && (
            <Button variant="outline" onClick={() => setDialog('dispute')}>
              <Flag aria-hidden /> {t('disputes.open')}
            </Button>
          )}
        </div>
      </header>

      <div className="mt-6 rounded-2xl border bg-card p-4">
        <Stepper claim={c} />
      </div>

      {banner && (
        <p
          role="status"
          className={cn(
            'mt-4 flex items-start gap-2 rounded-xl px-4 py-3 text-sm',
            banner.tone === 'found' && 'bg-found-soft text-found',
            banner.tone === 'lost' && 'bg-lost-soft text-lost',
            banner.tone === 'primary' && 'bg-primary/10 text-primary',
            banner.tone === 'muted' && 'bg-muted text-muted-foreground',
          )}
        >
          <banner.Icon className="mt-0.5 size-4 shrink-0" aria-hidden /> {banner.text}
        </p>
      )}
      {c.decision_reason && (
        <div className="mt-4 rounded-xl border bg-card p-4 text-sm">
          <span className="font-medium">{t('claims.decisionReason')}: </span>
          {t(`claims.reject_${c.decision_reason}`)}
          {c.decision_note && <p className="mt-1 text-muted-foreground">{c.decision_note}</p>}
        </div>
      )}
      {!c.decision_reason && c.decision_note && <p className="mt-4 rounded-xl border bg-card p-4 text-sm text-muted-foreground">{c.decision_note}</p>}

      {c.can.answer && <AnswerForm claim={c} />}

      {c.status === 'approved' && <ChatLink claimId={c.id} />}

      {c.status === 'approved' && (
        <div className="mt-6">
          <HandoverPanel claimId={c.id} />
        </div>
      )}

      {(c.status === 'approved' || c.status === 'rejected') && (
        <div className="mt-6">
          <RewardPanel claimId={c.id} />
        </div>
      )}

      <div className="mt-6">
        <ClaimBody claim={c} />
      </div>

      {c.disputes.length > 0 && (
        <section aria-labelledby="disputes-title" className="mt-6 space-y-3">
          <h2 id="disputes-title" className="font-semibold">
            {t('disputes.tracking')}
          </h2>
          {c.disputes.map((d) => (
            <DisputeCard key={d.id} dispute={d} />
          ))}
        </section>
      )}

      <div className="mt-6">
        <ClaimTimeline events={c.events} />
      </div>

      <ApproveDialog claimId={c.id} open={dialog === 'approve'} onOpenChange={close} />
      <RejectDialog claimId={c.id} open={dialog === 'reject'} onOpenChange={close} />
      <AskDialog claimId={c.id} open={dialog === 'ask'} onOpenChange={close} days={ANSWER_DAYS} />
      <CancelDialog claimId={c.id} open={dialog === 'cancel'} onOpenChange={close} />
      <DisputeDialog claimId={c.id} role={c.role} open={dialog === 'dispute'} onOpenChange={close} />
    </section>
  )
}

function AnswerForm({ claim: c }: { claim: Claim }) {
  const { t } = useTranslation()
  const m = useAnswerClaim(c.id)
  const open = c.questions.filter((q) => q.answer == null)
  const [answers, setAnswers] = useState<Record<number, string>>({})
  const ready = open.every((q) => (answers[q.position] ?? '').trim())
  return (
    <form
      className="mt-4 space-y-4 rounded-2xl border border-lost/40 bg-lost-soft/30 p-5"
      onSubmit={(e) => {
        e.preventDefault()
        if (!ready) return
        m.mutate(
          { answers: open.map((q) => ({ position: q.position, answer: answers[q.position].trim() })) },
          { onSuccess: () => toast.success(t('claims.answered')), onError: (err) => toast.error(err.message) },
        )
      }}
    >
      <h2 className="font-semibold">{t('claims.answerTitle')}</h2>
      {open.map((q) => (
        <div key={q.position} className="space-y-1.5">
          <Label htmlFor={`follow-${q.position}`}>{q.question}</Label>
          <Textarea
            id={`follow-${q.position}`}
            rows={2}
            maxLength={500}
            className="bg-card"
            value={answers[q.position] ?? ''}
            onChange={(e) => setAnswers((a) => ({ ...a, [q.position]: e.target.value }))}
          />
        </div>
      ))}
      <Button type="submit" disabled={!ready || m.isPending}>
        {m.isPending && <Loader2 className="animate-spin" aria-hidden />}
        {t('claims.answerSend')}
      </Button>
    </form>
  )
}

/** The private chat of an approved claim. */
function ChatLink({ claimId }: { claimId: string }) {
  const { t } = useTranslation()
  const { data: conv } = useClaimConversation(claimId)
  if (!conv) return null
  return (
    <div className="mt-6 flex flex-col gap-3 rounded-2xl border border-primary/30 bg-primary/5 p-4 sm:flex-row sm:items-center">
      <MessagesSquare className="size-6 shrink-0 text-primary" aria-hidden />
      <div className="min-w-0 flex-1">
        <p className="font-semibold">{t('chat.chatTitle')}</p>
        <p className="text-sm text-muted-foreground">{t('chat.chatLead')}</p>
      </div>
      <Link to={`/messages/${conv.id}`} className={cn(buttonVariants(), 'relative shrink-0')}>
        {t('chat.openChat')}
        {conv.unread > 0 && (
          <span className="grid h-5 min-w-5 place-items-center rounded-full bg-primary-foreground px-1 text-xs font-bold text-primary">{conv.unread}</span>
        )}
      </Link>
    </div>
  )
}
