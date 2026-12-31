import { useTranslation } from 'react-i18next'
import type { PaymentStatus } from '@/features/rewards/types'
import { cn } from '@/lib/utils'

const TONE: Record<PaymentStatus, string> = {
  pending: 'bg-primary/10 text-primary',
  paid: 'bg-found text-white',
  cancelled: 'bg-muted text-muted-foreground',
  refund_requested: 'bg-lost-soft text-lost',
  refunded: 'bg-muted text-muted-foreground',
}

export function PaymentStatusBadge({ status }: { status: PaymentStatus }) {
  const { t } = useTranslation()
  return <span className={cn('rounded-full px-2.5 py-0.5 text-xs font-semibold', TONE[status])}>{t(`payments.status_${status}`)}</span>
}
