import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Payment } from '@/features/rewards/types'
import { useLanguage } from '@/i18n'
import { formatDateTime, formatUZS } from '@/lib/format'
import { cn } from '@/lib/utils'
import { PaymentStatusBadge } from './payment-status-badge'
import { ReceiptLink } from './receipt-link'

export function PaymentCard({ payment: p, className, children }: { payment: Payment; className?: string; children?: React.ReactNode }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  return (
    <article className={cn('rounded-xl border bg-card p-4', className)}>
      <div className="flex flex-wrap items-center gap-2">
        <PaymentStatusBadge status={p.status} />
        <span className="text-xs font-medium text-muted-foreground">{t(`payments.role_${p.role}`)}</span>
        <span className="ml-auto text-xs text-muted-foreground">{formatDateTime(new Date(p.paid_at ?? p.created_at), language)}</span>
      </div>
      <p className="mt-2 truncate font-semibold">{p.listing_title}</p>
      <dl className="mt-2 grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:grid-cols-4">
        <Cell label={t('payments.amount')} value={formatUZS(p.amount)} strong />
        <Cell label={t('payments.commission')} value={formatUZS(p.commission)} />
        <Cell label={t('payments.finderAmount')} value={formatUZS(p.finder_amount)} />
        <Cell label={t('payments.payout')} value={t(`payments.payout_${p.payout_status}`)} />
      </dl>
      <div className="mt-3 flex flex-wrap items-center gap-3">
        {p.role !== 'staff' && (
          <Link to={`/claims/${p.claim_id}`} className="text-sm font-medium text-primary hover:underline">
            {t('payments.viewClaim')}
          </Link>
        )}
        {p.receipt_url && <ReceiptLink url={p.receipt_url} />}
        {children}
      </div>
    </article>
  )
}

function Cell({ label, value, strong }: { label: string; value: string; strong?: boolean }) {
  return (
    <div>
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className={cn('tabular-nums', strong && 'font-semibold')}>{value}</dd>
    </div>
  )
}
