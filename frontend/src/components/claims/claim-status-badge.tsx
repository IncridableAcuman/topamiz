import { CheckCircle2, CircleDashed, Clock, HelpCircle, Hourglass, XCircle } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { ClaimStatus } from '@/features/claims/types'
import { cn } from '@/lib/utils'

const STYLE: Record<ClaimStatus, { cls: string; Icon: typeof Clock }> = {
  pending: { cls: 'bg-primary/10 text-primary', Icon: Clock },
  info_requested: { cls: 'bg-lost-soft text-lost', Icon: HelpCircle },
  approved: { cls: 'bg-found text-white', Icon: CheckCircle2 },
  rejected: { cls: 'bg-destructive/10 text-destructive', Icon: XCircle },
  cancelled: { cls: 'bg-muted text-muted-foreground', Icon: CircleDashed },
  expired: { cls: 'bg-muted text-muted-foreground', Icon: Hourglass },
}

export function ClaimStatusBadge({ status, className }: { status: ClaimStatus; className?: string }) {
  const { t } = useTranslation()
  const { cls, Icon } = STYLE[status]
  return (
    <span className={cn('inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-semibold', cls, className)}>
      <Icon className="size-3.5" aria-hidden /> {t(`claims.status_${status}`)}
    </span>
  )
}
