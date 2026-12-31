import { Flag, MessageSquareWarning } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { Tabs } from '@/components/admin/admin-layout'
import { EmptyState } from '@/components/empty-state'
import { KindBadge } from '@/components/listings/kind-badge'
import { StatusBadge } from '@/components/listings/status-badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useMessageReports, useReportedListings } from '@/features/admin/hooks'
import type { ReportStatus } from '@/features/admin/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'

export function AdminReportsPage() {
  const { t } = useTranslation()
  const [params, setParams] = useSearchParams()
  const tab = params.get('tab') === 'messages' ? 'messages' : 'listings'
  const [status, setStatus] = useState<ReportStatus>('open')
  const statusTabs = [
    ['open', t('admin.reportOpen')],
    ['actioned', t('admin.reportActioned')],
    ['dismissed', t('admin.reportDismissed')],
  ] as const
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <Flag className="size-7 text-primary" aria-hidden /> {t('admin.reportsTitle')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('admin.reportsLead')}</p>
      <div className="mt-6 flex flex-wrap items-center gap-3">
        <Tabs
          value={tab}
          options={[
            ['listings', t('admin.tabListings')],
            ['messages', t('admin.tabMessages')],
          ]}
          onChange={(v) => setParams(v === 'messages' ? { tab: v } : {}, { replace: true })}
        />
        <Tabs value={status} options={statusTabs} onChange={setStatus} />
      </div>
      {tab === 'listings' ? <ListingQueue key={status} status={status} /> : <MessageQueue key={status} status={status} />}
    </section>
  )
}

function ListingQueue({ status }: { status: ReportStatus }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const [page, setPage] = useState(1)
  const q = useReportedListings(status, page)
  const items = q.data?.items ?? []
  return (
    <div className="mt-5 space-y-2">
      {q.isPending ? (
        Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-20 rounded-xl" />)
      ) : items.length === 0 ? (
        <EmptyState icon={Flag} title={t('admin.reportsEmpty')} />
      ) : (
        items.map((r) => (
          <Link key={r.listing.id} to={`/admin/listings/${r.listing.id}`} className="flex flex-wrap items-center gap-3 rounded-xl border bg-card p-4 transition hover:shadow-sm">
            <span className="rounded-full bg-destructive px-2.5 py-0.5 text-sm font-bold text-white tabular-nums" title={t('admin.reportsCount', { count: r.reports })}>
              {r.reports}
            </span>
            <PriorityBadge priority={r.priority} />
            <KindBadge kind={r.listing.kind} />
            <span className="min-w-0 flex-1 truncate font-medium">{r.listing.title}</span>
            <StatusBadge listing={r.listing} />
            {r.auto_flagged && <span className="rounded-full bg-amber-500/15 px-2 py-0.5 text-xs font-medium text-amber-700 dark:text-amber-300">{t('admin.autoFlag')}</span>}
            <span className="w-full text-xs text-muted-foreground sm:w-auto">
              {r.reasons.map((x) => t(`admin.reason_${x}`)).join(', ')} · {formatDateTime(new Date(r.last_at), language)}
            </span>
          </Link>
        ))
      )}
      {q.data?.has_more && (
        <Button variant="outline" onClick={() => setPage((n) => n + 1)} disabled={q.isFetching}>
          {t('listings.browse.loadMore')}
        </Button>
      )}
    </div>
  )
}

function MessageQueue({ status }: { status: ReportStatus }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const [page, setPage] = useState(1)
  const q = useMessageReports(status, page)
  const items = q.data?.items ?? []
  return (
    <div className="mt-5 space-y-2">
      {q.isPending ? (
        Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-20 rounded-xl" />)
      ) : items.length === 0 ? (
        <EmptyState icon={MessageSquareWarning} title={t('admin.reportsEmpty')} />
      ) : (
        items.map((r) => (
          <Link key={r.id} to={`/admin/message-reports/${r.id}`} className="block rounded-xl border bg-card p-4 transition hover:shadow-sm">
            <div className="flex flex-wrap items-center gap-2 text-xs">
              <span className="rounded-full bg-muted px-2.5 py-0.5 font-semibold">{t(`chat.reason_${r.reason}`)}</span>
              {r.reporter_id === null && <span className="rounded-full bg-amber-500/15 px-2 py-0.5 font-medium text-amber-700 dark:text-amber-300">{t('admin.autoFlag')}</span>}
              <span className="text-muted-foreground">{formatDateTime(new Date(r.created_at), language)}</span>
            </div>
            <p className="mt-2 line-clamp-2 text-sm">«{r.message.body}»</p>
          </Link>
        ))
      )}
      {q.data?.has_more && (
        <Button variant="outline" onClick={() => setPage((n) => n + 1)} disabled={q.isFetching}>
          {t('listings.browse.loadMore')}
        </Button>
      )}
    </div>
  )
}

/** Queue order only: what the reports allege, weighted. Never hides a listing by itself. */
function PriorityBadge({ priority }: { priority: number }) {
  const { t } = useTranslation()
  const level = priority >= 6 ? 'high' : priority >= 3 ? 'medium' : 'low'
  return (
    <span
      className={
        level === 'high'
          ? 'rounded-full bg-destructive/15 px-2 py-0.5 text-xs font-semibold text-destructive'
          : level === 'medium'
            ? 'rounded-full bg-amber-500/15 px-2 py-0.5 text-xs font-semibold text-amber-700 dark:text-amber-300'
            : 'rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground'
      }
    >
      {t(`admin.priority_${level}`)}
    </span>
  )
}
