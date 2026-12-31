import { AlertCircle, Receipt } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { EmptyState } from '@/components/empty-state'
import { PaymentCard } from '@/components/rewards/payment-card'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { usePaymentHistory } from '@/features/rewards/hooks'

export function PaymentsPage() {
  const { t } = useTranslation()
  const q = usePaymentHistory()
  return (
    <div>
      <p className="text-sm text-muted-foreground">{t('payments.pageLead')}</p>
      <div className="mt-5 space-y-3">
        {q.isPending ? (
          Array.from({ length: 2 }, (_, i) => <Skeleton key={i} className="h-32 rounded-xl" />)
        ) : q.isError ? (
          <EmptyState icon={AlertCircle} title={t('listings.browse.loadError')}>
            <Button variant="outline" onClick={() => q.refetch()}>
              {t('common.retry')}
            </Button>
          </EmptyState>
        ) : q.data.length === 0 ? (
          <EmptyState icon={Receipt} title={t('payments.empty')} hint={t('payments.emptyHint')} />
        ) : (
          q.data.map((p) => <PaymentCard key={p.id} payment={p} className="animate-in fill-mode-both fade-in slide-in-from-bottom-2 duration-300" />)
        )}
      </div>
    </div>
  )
}
