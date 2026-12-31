import { Loader2 } from 'lucide-react'
import { type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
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
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { useApproveClaim, useAskClaim, useCancelClaim, useOpenDispute, useRejectClaim } from '@/features/claims/hooks'
import type { ClaimRole, DisputeReason, RejectReason } from '@/features/claims/types'
import { cn } from '@/lib/utils'
import { QuestionsEditor } from './questions-editor'
import { cleanQuestions } from '@/features/claims/types'

type Props = { claimId: string; open: boolean; onOpenChange: (o: boolean) => void }

export function Shell({
  open,
  onOpenChange,
  title,
  lead,
  children,
  action,
  busy,
  disabled,
  destructive,
  onConfirm,
  cancel,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  title: string
  lead: string
  children?: ReactNode
  action: string
  busy: boolean
  disabled?: boolean
  destructive?: boolean
  onConfirm: () => void
  cancel?: string
}) {
  const { t } = useTranslation()
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{lead}</AlertDialogDescription>
        </AlertDialogHeader>
        {children}
        <AlertDialogFooter>
          <AlertDialogCancel>{cancel ?? t('listings.cancel')}</AlertDialogCancel>
          <AlertDialogAction variant={destructive ? 'destructive' : 'default'} disabled={busy || disabled} onClick={onConfirm}>
            {busy && <Loader2 className="animate-spin" aria-hidden />}
            {action}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

export function Choice<T extends string>({ name, label, value, options, onChange }: { name: string; label: string; value: T; options: [T, string][]; onChange: (v: T) => void }) {
  return (
    <div role="radiogroup" aria-label={label} className="grid gap-2">
      {options.map(([v, text]) => (
        <label
          key={v}
          className={cn(
            'flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 text-sm transition',
            value === v ? 'border-primary bg-primary/5 font-medium' : 'border-border hover:border-primary/40',
          )}
        >
          <input type="radio" name={name} checked={value === v} onChange={() => onChange(v)} className="accent-primary" />
          {text}
        </label>
      ))}
    </div>
  )
}

export function Note({ id, label, value, onChange, rows = 3, max = 500, hint }: { id: string; label: string; value: string; onChange: (v: string) => void; rows?: number; max?: number; hint?: string }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Textarea id={id} rows={rows} maxLength={max} value={value} onChange={(e) => onChange(e.target.value)} />
      {hint && <p className="text-xs text-muted-foreground">{hint}</p>}
    </div>
  )
}

const fail = (e: Error) => toast.error(e.message)

export function ApproveDialog({ claimId, open, onOpenChange }: Props) {
  const { t } = useTranslation()
  const m = useApproveClaim(claimId)
  const [note, setNote] = useState('')
  return (
    <Shell
      open={open}
      onOpenChange={onOpenChange}
      title={t('claims.approveTitle')}
      lead={t('claims.approveLead')}
      action={t('claims.approve')}
      busy={m.isPending}
      onConfirm={() => m.mutate({ note: note.trim() }, { onSuccess: () => (onOpenChange(false), toast.success(t('claims.approved'))), onError: fail })}
    >
      <Note id="approve-note" label={t('claims.approveNote')} value={note} onChange={setNote} rows={2} />
    </Shell>
  )
}

const REJECT: RejectReason[] = ['wrong_answers', 'insufficient_proof', 'suspicious', 'other']

export function RejectDialog({ claimId, open, onOpenChange }: Props) {
  const { t } = useTranslation()
  const m = useRejectClaim(claimId)
  const [reason, setReason] = useState<RejectReason>('wrong_answers')
  const [note, setNote] = useState('')
  return (
    <Shell
      open={open}
      onOpenChange={onOpenChange}
      title={t('claims.rejectTitle')}
      lead={t('claims.rejectLead')}
      action={t('claims.reject')}
      destructive
      busy={m.isPending}
      onConfirm={() => m.mutate({ reason, note: note.trim() }, { onSuccess: () => (onOpenChange(false), toast.success(t('claims.rejected'))), onError: fail })}
    >
      <Choice name="reject-reason" label={t('claims.decisionReason')} value={reason} onChange={setReason} options={REJECT.map((r) => [r, t(`claims.reject_${r}`)])} />
      <Note id="reject-note" label={t('claims.approveNote')} value={note} onChange={setNote} rows={2} />
    </Shell>
  )
}

export function AskDialog({ claimId, open, onOpenChange, days }: Props & { days: number }) {
  const { t } = useTranslation()
  const m = useAskClaim(claimId)
  const [qs, setQs] = useState<string[]>([''])
  const clean = cleanQuestions(qs)
  return (
    <Shell
      open={open}
      onOpenChange={onOpenChange}
      title={t('claims.askTitle')}
      lead={t('claims.askLead', { days })}
      action={t('claims.askSend')}
      busy={m.isPending}
      disabled={clean.length === 0 || clean.some((q) => q.length < 5)}
      onConfirm={() =>
        m.mutate(
          { questions: clean },
          {
            onSuccess: () => {
              onOpenChange(false)
              setQs([''])
              toast.success(t('claims.asked'))
            },
            onError: fail,
          },
        )
      }
    >
      <QuestionsEditor value={qs} onChange={setQs} max={3} placeholder={t('claims.askPlaceholder')} idPrefix="ask" />
    </Shell>
  )
}

export function CancelDialog({ claimId, open, onOpenChange }: Props) {
  const { t } = useTranslation()
  const m = useCancelClaim(claimId)
  return (
    <Shell
      open={open}
      onOpenChange={onOpenChange}
      title={t('claims.cancelTitle')}
      lead={t('claims.cancelLead')}
      action={t('claims.cancel')}
      cancel={t('claims.keep')}
      destructive
      busy={m.isPending}
      onConfirm={() => m.mutate(undefined, { onSuccess: () => (onOpenChange(false), toast.success(t('claims.cancelled'))), onError: fail })}
    />
  )
}

const DISPUTE: Record<'claimant' | 'finder', DisputeReason[]> = {
  claimant: ['wrongly_rejected', 'fraud', 'other'],
  finder: ['false_claim', 'fraud', 'other'],
}

export function DisputeDialog({ claimId, role, open, onOpenChange }: Props & { role: ClaimRole }) {
  const { t } = useTranslation()
  const m = useOpenDispute(claimId)
  const reasons = DISPUTE[role === 'finder' ? 'finder' : 'claimant']
  const [reason, setReason] = useState<DisputeReason>(reasons[0])
  const [text, setText] = useState('')
  return (
    <Shell
      open={open}
      onOpenChange={onOpenChange}
      title={t('disputes.openTitle')}
      lead={t('disputes.openLead')}
      action={t('disputes.send')}
      busy={m.isPending}
      disabled={text.trim().length < 20}
      onConfirm={() =>
        m.mutate({ reason, description: text.trim() }, { onSuccess: () => (onOpenChange(false), toast.success(t('disputes.sent'))), onError: fail })
      }
    >
      <Choice name="dispute-reason" label={t('disputes.reason')} value={reason} onChange={setReason} options={reasons.map((r) => [r, t(`disputes.reason_${r}`)])} />
      <Note id="dispute-text" label={t('disputes.description')} value={text} onChange={setText} rows={4} max={2000} hint={t('disputes.descriptionHint')} />
    </Shell>
  )
}
