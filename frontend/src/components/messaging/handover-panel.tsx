import { CheckCircle2, Handshake, Info, KeyRound, Loader2, Lock, PackageCheck, RefreshCw, ShieldAlert } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Shell } from '@/components/claims/claim-dialogs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmHandover, useHandover, useIssueCode, useVerifyCode } from '@/features/messaging/hooks'
import { type Handover, normalizeCode, spacedCode } from '@/features/messaging/types'
import { useLanguage } from '@/i18n'
import { ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

const TONE: Record<Handover['status'], string> = {
  none: 'bg-muted text-muted-foreground',
  pending: 'bg-primary/10 text-primary',
  handed_over: 'bg-lost-soft text-lost',
  completed: 'bg-found text-white',
  cancelled: 'bg-muted text-muted-foreground',
}

const fail = (e: Error) => toast.error(e.message)

/** Handing the item over with the owner's one-time code (business rule 10). */
export function HandoverPanel({ claimId }: { claimId: string }) {
  const { t } = useTranslation()
  const { data: h, isPending, isError } = useHandover(claimId)
  if (isPending) return <Skeleton className="h-40 rounded-2xl" />
  if (isError || !h) return null
  return (
    <section aria-labelledby="handover-title" className="rounded-2xl border bg-card p-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="handover-title" className="flex items-center gap-2 font-semibold">
          <Handshake className="size-5 text-primary" aria-hidden /> {t('handover.title')}
        </h2>
        <span className={cn('rounded-full px-2.5 py-0.5 text-xs font-semibold', TONE[h.status])}>{t(`handover.status_${h.status}`)}</span>
      </div>
      <p className="mt-1 text-sm text-muted-foreground">{t('handover.lead')}</p>
      <div className="mt-4 space-y-4">{h.role === 'owner' ? <OwnerBody h={h} /> : <FinderBody h={h} />}</div>
      {h.status !== 'completed' && h.status !== 'cancelled' && (
        <p className="mt-4 flex items-start gap-2 rounded-lg bg-muted/60 px-3 py-2 text-xs text-muted-foreground">
          <ShieldAlert className="mt-0.5 size-3.5 shrink-0" aria-hidden /> {t('handover.safety')}
        </p>
      )}
    </section>
  )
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

function OwnerBody({ h }: { h: Handover }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const issue = useIssueCode(h.claim_id)
  const issueButton = (label: string, variant: 'default' | 'outline' = 'default') => (
    <Button variant={variant} disabled={issue.isPending} onClick={() => issue.mutate(undefined, { onSuccess: () => toast.success(t('handover.issued')), onError: fail })}>
      {issue.isPending ? <Loader2 className="animate-spin" aria-hidden /> : variant === 'default' ? <KeyRound aria-hidden /> : <RefreshCw aria-hidden />}
      {label}
    </Button>
  )
  switch (h.status) {
    case 'handed_over':
      return (
        <>
          <Notice tone="lost" Icon={PackageCheck} text={t('handover.handedOverOwner')} />
          {h.can.confirm && <ConfirmButton claimId={h.claim_id} />}
        </>
      )
    case 'completed':
      return <Notice tone="found" Icon={CheckCircle2} text={t('handover.completed')} />
    case 'cancelled':
      if (!h.can.issue_code) return <Notice tone="muted" Icon={Info} text={t('handover.cancelledText')} />
  }
  if (h.code) {
    return (
      <>
        <div className="rounded-xl border border-primary/30 bg-primary/5 p-4 text-center">
          <p className="text-xs font-medium text-muted-foreground">{t('handover.yourCode')}</p>
          <p className="mt-1 font-mono text-4xl font-bold tracking-[0.2em] tabular-nums" aria-label={h.code.split('').join(' ')} data-testid="handover-code">
            {spacedCode(h.code)}
          </p>
          {h.code_expires_at && <p className="mt-1 text-xs text-muted-foreground">{t('handover.expires', { date: formatDateTime(new Date(h.code_expires_at), language) })}</p>}
        </div>
        <p className="text-sm text-muted-foreground">{t('handover.codeHint')}</p>
        {h.can.issue_code && issueButton(t('handover.reissue'), 'outline')}
      </>
    )
  }
  return (
    <>
      {h.locked ? <Notice tone="lost" Icon={Lock} text={t('handover.locked')} /> : <p className="text-sm">{t('handover.ownerStart')}</p>}
      {h.can.issue_code && issueButton(h.locked ? t('handover.reissue') : t('handover.issue'))}
    </>
  )
}

function FinderBody({ h }: { h: Handover }) {
  const { t } = useTranslation()
  switch (h.status) {
    case 'handed_over':
      return <Notice tone="primary" Icon={Info} text={t('handover.handedOverFinder')} />
    case 'completed':
      return <Notice tone="found" Icon={CheckCircle2} text={t('handover.completed')} />
    case 'cancelled':
      return <Notice tone="muted" Icon={Info} text={t('handover.cancelledText')} />
  }
  if (h.blocked) return <Notice tone="lost" Icon={ShieldAlert} text={t('handover.blocked')} />
  if (h.locked) return <Notice tone="lost" Icon={Lock} text={t('handover.finderLocked')} />
  if (!h.code_issued) return <p className="text-sm text-muted-foreground">{t('handover.finderWaitCode')}</p>
  return <VerifyForm h={h} />
}

function VerifyForm({ h }: { h: Handover }) {
  const { t } = useTranslation()
  const verify = useVerifyCode(h.claim_id)
  const [code, setCode] = useState('')
  const [error, setError] = useState<string | null>(null)
  const id = `handover-code-${h.claim_id}`
  return (
    <form
      className="space-y-3 rounded-xl border border-dashed p-4"
      noValidate
      onSubmit={(e) => {
        e.preventDefault()
        if (code.length !== 6) return
        setError(null)
        verify.mutate(
          { code },
          {
            onSuccess: () => toast.success(t('handover.verified')),
            onError: (err) => {
              setCode('')
              setError(err instanceof ApiError && err.fields ? Object.values(err.fields)[0] : err.message)
            },
          },
        )
      }}
    >
      <p className="text-sm">{t('handover.finderEnter')}</p>
      <div className="space-y-1.5">
        <Label htmlFor={id}>{t('handover.code')}</Label>
        <Input
          id={id}
          inputMode="numeric"
          autoComplete="one-time-code"
          placeholder="••• •••"
          value={code}
          aria-invalid={!!error}
          aria-describedby={`${id}-hint`}
          onChange={(e) => setCode(normalizeCode(e.target.value))}
          className="max-w-48 bg-card text-center font-mono text-2xl tracking-[0.3em] tabular-nums"
        />
        <p id={`${id}-hint`} className="text-xs text-muted-foreground">
          {t('handover.attempts', { count: h.attempts_left })}
        </p>
      </div>
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      <Button type="submit" disabled={code.length !== 6 || verify.isPending || !h.can.verify} className="bg-found text-white hover:bg-found/90">
        {verify.isPending ? <Loader2 className="animate-spin" aria-hidden /> : <Handshake aria-hidden />}
        {t('handover.verify')}
      </Button>
    </form>
  )
}

function ConfirmButton({ claimId }: { claimId: string }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const m = useConfirmHandover(claimId)
  return (
    <>
      <Button size="lg" className="h-11 bg-found text-white hover:bg-found/90" onClick={() => setOpen(true)}>
        <PackageCheck aria-hidden /> {t('handover.confirm')}
      </Button>
      <Shell
        open={open}
        onOpenChange={setOpen}
        title={t('handover.confirmTitle')}
        lead={t('handover.confirmLead')}
        action={t('handover.confirm')}
        cancel={t('handover.keep')}
        busy={m.isPending}
        onConfirm={() => m.mutate(undefined, { onSuccess: () => (setOpen(false), toast.success(t('handover.confirmed'))), onError: fail })}
      />
    </>
  )
}
