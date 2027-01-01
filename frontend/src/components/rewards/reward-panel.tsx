import { CheckCircle2, CreditCard, Gift, HandCoins, Info, Loader2, ShieldAlert, Undo2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { useAcceptReward, useCancelReward, useProposeReward, useReward, useStartPayment, useWaiveReward } from '@/features/rewards/hooks'
import { type Reward, bpsToPercent, groupSom, somToTiyin } from '@/features/rewards/types'
import { useLanguage } from '@/i18n'
import { ReceiptLink } from './receipt-link'
import { ApiError } from '@/lib/api'
import { formatDateTime, formatUZS } from '@/lib/format'
import { cn } from '@/lib/utils'

const STATUS_TONE: Record<Reward['status'], string> = {
  none: 'bg-muted text-muted-foreground',
  negotiating: 'bg-primary/10 text-primary',
  agreed: 'bg-lost-soft text-lost',
  paid: 'bg-found text-white',
  free: 'bg-found-soft text-found',
  cancelled: 'bg-muted text-muted-foreground',
  refunded: 'bg-muted text-muted-foreground',
}

const fail = (e: Error) => toast.error(e.message)

/** The optional reward of an approved claim (D2–D7). */
export function RewardPanel({ claimId }: { claimId: string }) {
  const { t } = useTranslation()
  const { data: r, isPending, isError } = useReward(claimId)
  if (isPending) return <Skeleton className="h-48 rounded-2xl" />
  if (isError || !r) return null
  const active = r.status !== 'none' || r.can.offer || r.can.waive
  if (!active) return null
  return (
    <section aria-labelledby="reward-title" className="rounded-2xl border bg-card p-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="reward-title" className="flex items-center gap-2 font-semibold">
          <HandCoins className="size-5 text-primary" aria-hidden /> {t('rewards.title')}
        </h2>
        <span className={cn('rounded-full px-2.5 py-0.5 text-xs font-semibold', STATUS_TONE[r.status])}>{t(`rewards.status_${r.status}`)}</span>
      </div>
      <p className="mt-1 text-sm text-muted-foreground">{t('rewards.lead')}</p>
      <div className="mt-4 space-y-4">
        <Body r={r} />
      </div>
      <p className="mt-4 flex items-start gap-2 rounded-lg bg-muted/60 px-3 py-2 text-xs text-muted-foreground">
        <ShieldAlert className="mt-0.5 size-3.5 shrink-0" aria-hidden /> {t('rewards.noCard')}
      </p>
      {r.events.length > 0 && <History r={r} />}
    </section>
  )
}

function Body({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const owner = r.role === 'owner'
  switch (r.status) {
    case 'none':
      return (
        <>
          <p className="text-sm">{owner ? t('rewards.ownerEmpty') : t('rewards.waitingOwner')}</p>
          {r.can.offer && <OfferForm r={r} label={t('rewards.offer')} />}
          {r.can.waive && <WaiveButton r={r} />}
        </>
      )
    case 'negotiating':
      return <Negotiating r={r} />
    case 'agreed':
      return (
        <>
          <Breakdown r={r} />
          {owner ? <PayBox r={r} /> : <p className="text-sm text-muted-foreground">{t('rewards.waitingPayment')}</p>}
          <div className="flex flex-wrap gap-2">
            {r.can.waive && <WaiveButton r={r} />}
            {r.can.cancel && <CancelButton r={r} />}
          </div>
        </>
      )
    case 'paid':
      return <Paid r={r} />
    case 'free':
      return <Notice tone="found" Icon={Gift} text={t('rewards.freeText')} />
    case 'cancelled':
      return (
        <>
          <Notice tone="muted" Icon={Info} text={t('rewards.cancelledText')} />
          {r.can.offer && <OfferForm r={r} label={t('rewards.newOffer')} />}
          {r.can.waive && <WaiveButton r={r} />}
        </>
      )
    case 'refunded':
      return <Notice tone="muted" Icon={Undo2} text={t('rewards.refundedText')} />
  }
}

function Notice({ tone, Icon, text }: { tone: 'found' | 'muted' | 'lost' | 'primary'; Icon: typeof Info; text: string }) {
  return (
    <p
      role="status"
      className={cn(
        'flex items-start gap-2 rounded-xl px-4 py-3 text-sm',
        tone === 'found' && 'bg-found-soft text-found',
        tone === 'muted' && 'bg-muted text-muted-foreground',
        tone === 'lost' && 'bg-lost-soft text-lost',
        tone === 'primary' && 'bg-primary/10 text-primary',
      )}
    >
      <Icon className="mt-0.5 size-4 shrink-0" aria-hidden /> {text}
    </p>
  )
}

function Negotiating({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const accept = useAcceptReward(r.claim_id)
  const mine = r.proposed_by === r.role
  const amount = formatUZS(r.amount ?? 0)
  return (
    <>
      <div className="rounded-xl border border-primary/30 bg-primary/5 p-4">
        <p className="text-xs font-medium text-muted-foreground">{mine ? t('rewards.proposedByMe') : t(`rewards.proposedBy_${r.proposed_by ?? 'owner'}`)}</p>
        <p className="mt-1 text-2xl font-bold tabular-nums">{amount}</p>
        <p className="mt-1 text-xs text-muted-foreground">{t('rewards.rounds', { n: r.rounds, max: r.max_rounds })}</p>
      </div>
      <Breakdown r={r} preview />
      {mine && <p className="text-sm text-muted-foreground">{t('rewards.waitingOther')}</p>}
      {r.can.accept && (
        <Button
          className="w-full bg-found text-white hover:bg-found/90 sm:w-auto"
          disabled={accept.isPending}
          onClick={() => accept.mutate({ amount: r.amount ?? 0 }, { onSuccess: () => toast.success(t('rewards.accepted')), onError: fail })}
        >
          {accept.isPending ? <Loader2 className="animate-spin" aria-hidden /> : <CheckCircle2 aria-hidden />}
          {t('rewards.accept', { amount })}
        </Button>
      )}
      {r.can.offer && <OfferForm r={r} label={r.role === 'finder' ? t('rewards.counter') : t('rewards.newOffer')} />}
      <div className="flex flex-wrap gap-2">
        {r.can.waive && <WaiveButton r={r} />}
        {r.can.cancel && <CancelButton r={r} />}
      </div>
    </>
  )
}

function Breakdown({ r, preview }: { r: Reward; preview?: boolean }) {
  const { t } = useTranslation()
  if (r.amount == null) return null
  return (
    <div className="rounded-xl border p-4">
      <p className="text-sm font-semibold">{t('rewards.breakdownTitle')}</p>
      <dl className="mt-2 space-y-1 text-sm">
        <Row label={t('rewards.breakdownAmount')} value={formatUZS(r.amount)} />
        <Row label={t('rewards.breakdownCommission', { percent: bpsToPercent(r.commission_bps) })} value={`− ${formatUZS(r.commission ?? 0)}`} muted />
        <div className="my-1 border-t" />
        <Row label={t('rewards.breakdownFinder')} value={formatUZS(r.finder_amount ?? 0)} strong />
      </dl>
      {preview && <p className="mt-2 text-xs text-muted-foreground">{t('rewards.breakdownPreview')}</p>}
    </div>
  )
}

function Row({ label, value, muted, strong }: { label: string; value: string; muted?: boolean; strong?: boolean }) {
  return (
    <div className={cn('flex justify-between gap-3', muted && 'text-muted-foreground', strong && 'font-semibold')}>
      <dt>{label}</dt>
      <dd className="tabular-nums">{value}</dd>
    </div>
  )
}

function OfferForm({ r, label }: { r: Reward; label: string }) {
  const { t } = useTranslation()
  const propose = useProposeReward(r.claim_id)
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [error, setError] = useState<string | null>(null)
  const range = { min: formatUZS(r.min_amount), max: formatUZS(r.max_amount) }
  return (
    <form
      className="space-y-3 rounded-xl border border-dashed p-4"
      noValidate
      onSubmit={(e) => {
        e.preventDefault()
        const tiyin = somToTiyin(amount)
        if (tiyin == null || tiyin < r.min_amount || tiyin > r.max_amount) {
          setError(t('rewards.amountInvalid', range))
          return
        }
        setError(null)
        propose.mutate(
          { amount: tiyin, ...(note.trim() ? { note: note.trim() } : {}) },
          {
            onSuccess: () => {
              setAmount('')
              setNote('')
              toast.success(t('rewards.offered'))
            },
            onError: (err) => setError(err instanceof ApiError && err.fields ? Object.values(err.fields)[0] : err.message),
          },
        )
      }}
    >
      <div className="space-y-1.5">
        <Label htmlFor={`reward-amount-${r.claim_id}`}>{t('rewards.amount')}</Label>
        <Input
          id={`reward-amount-${r.claim_id}`}
          inputMode="numeric"
          autoComplete="off"
          placeholder="100 000"
          value={amount}
          aria-invalid={!!error}
          aria-describedby={`reward-hint-${r.claim_id}`}
          onChange={(e) => setAmount(groupSom(e.target.value))}
          className="bg-card text-lg tabular-nums"
        />
        <p id={`reward-hint-${r.claim_id}`} className="text-xs text-muted-foreground">
          {t('rewards.amountHint', range)}
        </p>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor={`reward-note-${r.claim_id}`}>{t('rewards.note')}</Label>
        <Input id={`reward-note-${r.claim_id}`} maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} className="bg-card" />
      </div>
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      <Button type="submit" disabled={propose.isPending}>
        {propose.isPending && <Loader2 className="animate-spin" aria-hidden />}
        {label}
      </Button>
    </form>
  )
}

function Confirm({
  trigger,
  title,
  lead,
  action,
  busy,
  onConfirm,
  destructive,
}: {
  trigger: string
  title: string
  lead: string
  action: string
  busy: boolean
  onConfirm: () => void
  destructive?: boolean
}) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button variant="outline" onClick={() => setOpen(true)} className={cn(destructive && 'text-destructive hover:bg-destructive/10 hover:text-destructive')}>
        {trigger}
      </Button>
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{title}</AlertDialogTitle>
            <AlertDialogDescription>{lead}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('rewards.keep')}</AlertDialogCancel>
            <AlertDialogAction variant={destructive ? 'destructive' : 'default'} disabled={busy} onClick={() => (onConfirm(), setOpen(false))}>
              {busy && <Loader2 className="animate-spin" aria-hidden />}
              {action}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

function WaiveButton({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const m = useWaiveReward(r.claim_id)
  return (
    <Confirm
      trigger={t('rewards.waive')}
      title={t('rewards.waiveTitle')}
      lead={t('rewards.waiveLead')}
      action={t('rewards.waive')}
      busy={m.isPending}
      onConfirm={() => m.mutate({}, { onSuccess: () => toast.success(t('rewards.waived')), onError: fail })}
    />
  )
}

function CancelButton({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const m = useCancelReward(r.claim_id)
  return (
    <Confirm
      trigger={t('rewards.cancel')}
      title={t('rewards.cancelTitle')}
      lead={t('rewards.cancelLead')}
      action={t('rewards.cancel')}
      destructive
      busy={m.isPending}
      onConfirm={() => m.mutate(undefined, { onSuccess: () => toast.success(t('rewards.cancelled')), onError: fail })}
    />
  )
}

/** Sends the owner to Payme; success is recorded only from Payme's callback. */
function PayBox({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const start = useStartPayment(r.claim_id)
  if (!r.payments_enabled) return <Notice tone="muted" Icon={Info} text={t('rewards.payDisabled')} />
  const resuming = r.payment?.status === 'pending'
  return (
    <div className="space-y-2">
      <Button
        size="lg"
        className="h-11 w-full sm:w-auto"
        disabled={start.isPending || !r.can.pay}
        onClick={() =>
          start.mutate(undefined, {
            onSuccess: (s) => {
              toast.info(t('rewards.payRedirect'))
              window.location.assign(s.checkout_url)
            },
            onError: fail,
          })
        }
      >
        {start.isPending ? <Loader2 className="animate-spin" aria-hidden /> : <CreditCard aria-hidden />}
        {resuming ? t('rewards.resume') : t('rewards.pay', { amount: formatUZS(r.amount ?? 0) })}
      </Button>
      {r.payments_sandbox && <p className="text-xs text-muted-foreground">{t('rewards.paySandbox')}</p>}
    </div>
  )
}

function Paid({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const p = r.payment
  if (p?.status === 'refund_requested') return <Notice tone="lost" Icon={Undo2} text={t('rewards.refundRequested')} />
  return (
    <>
      <Notice
        tone="found"
        Icon={CheckCircle2}
        text={r.role === 'owner' ? t('rewards.paidOwner') : t('rewards.paidFinder', { amount: formatUZS(r.finder_amount ?? 0) })}
      />
      <Breakdown r={r} />
      {r.role === 'finder' && p && (
        <Notice tone="primary" Icon={Info} text={p.payout_status === 'on_hold' ? t('rewards.payoutHold') : t('rewards.payoutPending')} />
      )}
      {p && (
        <div className="flex flex-wrap gap-x-4 gap-y-1">
          <Link to={`/payments/${p.id}`} className="text-sm font-medium text-primary hover:underline">
            {t('payments.returnTitle')}
          </Link>
          {p.receipt_url && <ReceiptLink url={p.receipt_url} />}
        </div>
      )}
    </>
  )
}

function History({ r }: { r: Reward }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  return (
    <details className="group mt-4">
      <summary className="cursor-pointer text-sm font-medium text-muted-foreground hover:text-foreground">{t('rewards.history')}</summary>
      <ol className="mt-3 space-y-2">
        {r.events.map((e, i) => (
          <li key={i} className="flex flex-wrap items-baseline justify-between gap-x-3 text-sm">
            <span>
              <span className="font-medium">{t(`rewards.ev_${e.kind}` as never)}</span>
              {e.amount != null && <span className="tabular-nums"> · {formatUZS(e.amount)}</span>}
              {e.note && <span className="text-muted-foreground"> — {e.note}</span>}
            </span>
            <span className="text-xs text-muted-foreground">
              {t(`rewards.actor_${e.actor_role}`)} · {formatDateTime(new Date(e.created_at), language)}
            </span>
          </li>
        ))}
      </ol>
    </details>
  )
}
