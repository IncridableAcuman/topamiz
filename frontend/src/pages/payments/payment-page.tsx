import { CheckCircle2, Clock, FileQuestion, Loader2, Undo2, XCircle } from 'lucide-react'
import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { PaymentCard } from '@/components/rewards/payment-card'
import { buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { rewardKeys, usePayment } from '@/features/rewards/hooks'
import { formatUZS } from '@/lib/format'
import { cn } from '@/lib/utils'

/** Payme sends the payer back here. The status comes only from the API,
 * which learns it from Payme's callback — never from this page. */
export function PaymentPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const { data: p, isPending, isError } = usePayment(id)
  // Polling stops after 60 answers (≈3 min); then ask the payer to come back later.
  const polls = useQueryClient().getQueryState(rewardKeys.payment(id ?? ''))?.dataUpdateCount ?? 0
  if (isPending) return <Skeleton className="mx-auto mt-12 h-64 max-w-xl rounded-2xl" />
  if (isError || !p) {
    return (
      <section className="mx-auto max-w-xl px-4 py-16">
        <EmptyState icon={FileQuestion} title={t('payments.notFound')}>
          <Link to="/account/payments" className={buttonVariants({ size: 'lg' })}>
            {t('payments.pageTitle')}
          </Link>
        </EmptyState>
      </section>
    )
  }
  const stillWaiting = p.status === 'pending' && polls < 60
  const state = {
    pending: { Icon: stillWaiting ? Loader2 : Clock, tone: 'text-primary', text: stillWaiting ? t('payments.returnPending') : t('payments.returnPendingLong') },
    paid: { Icon: CheckCircle2, tone: 'text-found', text: t('payments.returnPaid', { amount: formatUZS(p.amount) }) },
    cancelled: { Icon: XCircle, tone: 'text-destructive', text: t('payments.returnCancelled') },
    refund_requested: { Icon: Undo2, tone: 'text-lost', text: t('payments.returnRefundRequested') },
    refunded: { Icon: Undo2, tone: 'text-muted-foreground', text: t('payments.returnRefunded') },
  }[p.status]
  return (
    <section className="mx-auto max-w-xl animate-in px-4 py-12 fade-in slide-in-from-bottom-2 duration-500">
      <div className="text-center">
        <state.Icon className={cn('mx-auto size-14', state.tone, state.Icon === Loader2 && 'animate-spin')} aria-hidden />
        <h1 className="mt-4 text-2xl font-bold">{t('payments.returnTitle')}</h1>
        <p role="status" aria-live="polite" className="mt-2 text-muted-foreground">
          {state.text}
        </p>
      </div>
      <PaymentCard payment={p} className="mt-8" />
    </section>
  )
}
