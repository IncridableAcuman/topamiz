import { AlertTriangle, Gavel, Loader2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { ClaimCard } from '@/components/claims/claim-card'
import { EmptyState } from '@/components/empty-state'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useStaffDisputes } from '@/features/claims/hooks'
import { useLanguage } from '@/i18n'
import { api } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import { useQuery } from '@tanstack/react-query'
import type { ClaimSummary } from '@/features/claims/types'

const TABS = [
  ['active', 'staff.tabActive'],
  ['resolved', 'staff.tabResolved'],
  ['dismissed', 'staff.tabDismissed'],
  ['', 'staff.tabAll'],
] as const

export function DisputesPage() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const [status, setStatus] = useState<string>('active')
  const [page, setPage] = useState(1)
  const q = useStaffDisputes(status, page)
  const flagged = useQuery({ queryKey: ['staff-flagged'], queryFn: () => api.get<{ items: ClaimSummary[] }>('/api/v1/admin/claims/flagged'), select: (d) => d.items })
  const items = q.data?.items ?? []
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <Gavel className="size-7 text-primary" aria-hidden /> {t('staff.disputesTitle')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('staff.disputesLead')}</p>
      <div role="tablist" className="mt-6 inline-flex flex-wrap rounded-lg bg-muted p-1">
        {TABS.map(([v, label]) => (
          <button
            key={v || 'all'}
            role="tab"
            aria-selected={status === v}
            onClick={() => (setStatus(v), setPage(1))}
            className={cn('rounded-md px-4 py-1.5 text-sm font-medium transition-all', status === v ? 'bg-card shadow-xs' : 'text-muted-foreground hover:text-foreground')}
          >
            {t(label)}
          </button>
        ))}
      </div>
      <div className="mt-5 space-y-2">
        {q.isPending ? (
          Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-16 rounded-xl" />)
        ) : items.length === 0 ? (
          <EmptyState icon={Gavel} title={t('staff.empty')} />
        ) : (
          items.map((d) => (
            <Link key={d.id} to={`/admin/disputes/${d.id}`} className="flex flex-wrap items-center gap-3 rounded-xl border bg-card p-4 transition hover:shadow-sm">
              <span className="rounded-full bg-muted px-2.5 py-0.5 text-xs font-semibold">{t(`disputes.status_${d.status}`)}</span>
              <span className="font-medium">{t(`disputes.reason_${d.reason}`)}</span>
              <span className="text-sm text-muted-foreground">{t(`disputes.openedBy_${d.opener_role}`)}</span>
              <span className="ml-auto text-xs text-muted-foreground">{formatDateTime(new Date(d.created_at), language)}</span>
            </Link>
          ))
        )}
        {q.data?.has_more && (
          <Button variant="outline" onClick={() => setPage((p) => p + 1)} disabled={q.isFetching}>
            {q.isFetching && <Loader2 className="animate-spin" aria-hidden />}
            {t('listings.browse.loadMore')}
          </Button>
        )}
      </div>
      <h2 className="mt-10 flex items-center gap-2 text-xl font-bold">
        <AlertTriangle className="size-5 text-lost" aria-hidden /> {t('staff.flagged')}
      </h2>
      <div className="mt-4 space-y-2">
        {(flagged.data ?? []).length === 0 && !flagged.isPending ? (
          <p className="text-sm text-muted-foreground">{t('staff.empty')}</p>
        ) : (
          (flagged.data ?? []).map((c) => <ClaimCard key={c.id} claim={c} />)
        )}
      </div>
    </section>
  )
}
