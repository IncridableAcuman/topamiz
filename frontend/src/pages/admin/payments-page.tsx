import { Landmark, Loader2, Percent } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { EmptyState } from '@/components/empty-state'
import { PaymentCard } from '@/components/rewards/payment-card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { useCommission, useRequestRefund, useSetCommission, useStaffPayments } from '@/features/rewards/hooks'
import type { Payment } from '@/features/rewards/types'
import { cn } from '@/lib/utils'

const TABS = [
  ['', 'staffPay.tabAll'],
  ['paid', 'payments.status_paid'],
  ['pending', 'payments.status_pending'],
  ['refund_requested', 'payments.status_refund_requested'],
  ['refunded', 'payments.status_refunded'],
  ['cancelled', 'payments.status_cancelled'],
] as const

export function AdminPaymentsPage() {
  const { t } = useTranslation()
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const q = useStaffPayments(status, page)
  const items = q.data?.items ?? []
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <Landmark className="size-7 text-primary" aria-hidden /> {t('staffPay.title')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('staffPay.lead')}</p>
      <CommissionCard />
      <div role="tablist" className="mt-8 inline-flex flex-wrap rounded-lg bg-muted p-1">
        {TABS.map(([v, label]) => (
          <button
            key={v || 'all'}
            role="tab"
            aria-selected={status === v}
            onClick={() => (setStatus(v), setPage(1))}
            className={cn('rounded-md px-3 py-1.5 text-sm font-medium transition-all', status === v ? 'bg-card shadow-xs' : 'text-muted-foreground hover:text-foreground')}
          >
            {t(label)}
          </button>
        ))}
      </div>
      <div className="mt-5 space-y-3">
        {q.isPending ? (
          <Skeleton className="h-32 rounded-xl" />
        ) : items.length === 0 ? (
          <EmptyState icon={Landmark} title={t('staffPay.empty')} />
        ) : (
          items.map((p) => (
            <PaymentCard key={p.id} payment={p}>
              {p.status === 'paid' && <RefundForm payment={p} />}
            </PaymentCard>
          ))
        )}
        {q.data?.has_more && (
          <Button variant="outline" onClick={() => setPage((n) => n + 1)} disabled={q.isFetching}>
            {t('listings.browse.loadMore')}
          </Button>
        )}
      </div>
    </section>
  )
}

function CommissionCard() {
  const { t } = useTranslation()
  const isAdmin = useAuthStore((s) => s.user?.role === 'admin')
  const q = useCommission()
  const save = useSetCommission()
  const [value, setValue] = useState<string | null>(null)
  const current = q.data != null ? String(q.data / 100) : ''
  const shown = value ?? current
  const pct = Number(shown)
  const valid = shown !== '' && Number.isFinite(pct) && pct >= 0 && pct <= 30 && Number.isInteger(pct * 100)
  return (
    <div className="mt-6 rounded-2xl border border-primary/30 bg-primary/5 p-5">
      <h2 className="flex items-center gap-2 font-semibold">
        <Percent className="size-4 text-primary" aria-hidden /> {t('staffPay.commissionTitle')}
      </h2>
      <p className="mt-1 text-sm text-muted-foreground">{t('staffPay.commissionLead')}</p>
      <form
        className="mt-4 flex flex-wrap items-end gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          if (!valid) return
          save.mutate(Math.round(pct * 100), { onSuccess: () => (setValue(null), toast.success(t('staffPay.commissionSaved'))), onError: (err) => toast.error(err.message) })
        }}
      >
        <div className="space-y-1.5">
          <Label htmlFor="commission">{t('staffPay.commissionPercent')}</Label>
          <Input id="commission" inputMode="decimal" className="w-32 bg-card" value={shown} disabled={!isAdmin} onChange={(e) => setValue(e.target.value)} aria-invalid={!valid} />
        </div>
        {isAdmin ? (
          <Button type="submit" disabled={!valid || value == null || save.isPending}>
            {save.isPending && <Loader2 className="animate-spin" aria-hidden />}
            {t('staffPay.commissionSave')}
          </Button>
        ) : (
          <p className="pb-2 text-xs text-muted-foreground">{t('staffPay.commissionAdminOnly')}</p>
        )}
      </form>
    </div>
  )
}

function RefundForm({ payment }: { payment: Payment }) {
  const { t } = useTranslation()
  const m = useRequestRefund()
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState('')
  if (!open) {
    return (
      <Button size="sm" variant="outline" onClick={() => setOpen(true)}>
        {t('staffPay.refund')}
      </Button>
    )
  }
  return (
    <form
      className="w-full space-y-2 rounded-lg bg-muted/50 p-3"
      onSubmit={(e) => {
        e.preventDefault()
        m.mutate(
          { id: payment.id, reason: reason.trim() },
          { onSuccess: () => (setOpen(false), toast.success(t('staffPay.refundSent'))), onError: (err) => toast.error(err.message) },
        )
      }}
    >
      <Label htmlFor={`refund-${payment.id}`}>{t('staffPay.refundReason')}</Label>
      <Input id={`refund-${payment.id}`} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} className="bg-card" />
      <p className="text-xs text-muted-foreground">{t('staffPay.refundHint')}</p>
      <Button type="submit" size="sm" disabled={reason.trim().length < 10 || m.isPending}>
        {m.isPending && <Loader2 className="animate-spin" aria-hidden />}
        {t('staffPay.refund')}
      </Button>
    </form>
  )
}
