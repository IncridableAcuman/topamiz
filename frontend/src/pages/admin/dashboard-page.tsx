import { AlertTriangle, Clock, Flag, Gauge, Gavel, MessageSquareWarning, Scale } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { StatTile } from '@/components/admin/admin-layout'
import { Skeleton } from '@/components/ui/skeleton'
import { useDashboard, useMatchQuality, useStalledHandovers } from '@/features/admin/hooks'
import { precision } from '@/features/admin/types'
import { useLanguage } from '@/i18n'
import { formatDateTime, formatUZS } from '@/lib/format'

export function AdminDashboardPage() {
  const { t } = useTranslation()
  const q = useDashboard()
  const d = q.data
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <Gauge className="size-7 text-primary" aria-hidden /> {t('admin.dashboardTitle')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('admin.dashboardLead')}</p>

      {!d ? (
        <div className="mt-8 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: 8 }, (_, i) => <Skeleton key={i} className="h-24 rounded-xl" />)}
        </div>
      ) : (
        <>
          <h2 className="mt-8 text-sm font-semibold tracking-wide text-muted-foreground uppercase">{t('admin.queueTitle')}</h2>
          <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <QueueLink to="/admin/reports" icon={<Flag className="size-4" aria-hidden />} label={t('admin.queueListings')} count={d.listings.reported} />
            <QueueLink to="/admin/reports?tab=messages" icon={<MessageSquareWarning className="size-4" aria-hidden />} label={t('admin.queueMessages')} count={d.messaging.open_reports} />
            <QueueLink to="/admin/appeals" icon={<Scale className="size-4" aria-hidden />} label={t('appeal.queueTitle')} count={d.listings.open_appeals} />
            <QueueLink to="/admin/disputes" icon={<Gavel className="size-4" aria-hidden />} label={t('admin.queueDisputes')} count={d.claims.open_disputes} />
            <QueueLink to="/admin/disputes" icon={<AlertTriangle className="size-4" aria-hidden />} label={t('admin.queueFlagged')} count={d.claims.flagged} />
          </div>

          <h2 className="mt-8 text-sm font-semibold tracking-wide text-muted-foreground uppercase">{t('admin.activityTitle')}</h2>
          <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <StatTile label={t('admin.activeLost')} value={d.listings.active_lost} tone="lost" />
            <StatTile label={t('admin.activeFound')} value={d.listings.active_found} tone="found" />
            <StatTile label={t('admin.returned')} value={d.listings.returned} hint={t('admin.handoversCompleted', { count: d.messaging.handovers_completed })} />
            <StatTile label={t('admin.newListings')} value={d.listings.new_7d} hint={t('admin.removed', { count: d.listings.removed })} />
            <StatTile label={t('admin.users')} value={d.users.total} hint={t('admin.newUsers', { count: d.users.new_7d })} />
            <StatTile label={t('admin.restricted')} value={d.users.suspended + d.users.blocked} hint={t('admin.restrictedHint', { suspended: d.users.suspended, blocked: d.users.blocked })} />
            <StatTile label={t('admin.openClaims')} value={d.claims.open_claims} hint={t('admin.approvedClaims', { count: d.claims.approved })} />
            <StatTile label={t('admin.messages7d')} value={d.messaging.messages_7d} hint={t('admin.conversations', { count: d.messaging.conversations })} />
          </div>

          <h2 className="mt-8 text-sm font-semibold tracking-wide text-muted-foreground uppercase">{t('admin.moneyTitle')}</h2>
          <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <StatTile label={t('admin.paid')} value={formatUZS(d.payments.paid_amount)} hint={t('admin.paidCount', { count: d.payments.paid })} />
            <StatTile label={t('admin.commission')} value={formatUZS(d.payments.commission)} />
            <StatTile label={t('admin.pendingPayout')} value={formatUZS(d.payments.pending_payout)} />
            <StatTile label={t('admin.refundRequested')} value={d.payments.refund_requested} tone={d.payments.refund_requested > 0 ? 'warn' : undefined} />
          </div>
        </>
      )}

      <StalledHandovers />
      <MatchingQuality />
    </section>
  )
}

function QueueLink({ to, icon, label, count }: { to: string; icon: ReactNode; label: string; count: number }) {
  return (
    <Link to={to} className="group flex items-center justify-between gap-3 rounded-xl border bg-card p-4 transition hover:border-primary/40 hover:shadow-sm">
      <span className="flex items-center gap-2 text-sm font-medium">
        <span className="grid size-8 place-items-center rounded-full bg-primary/10 text-primary">{icon}</span>
        {label}
      </span>
      <span className={count > 0 ? 'rounded-full bg-destructive px-2.5 py-0.5 text-sm font-bold text-white tabular-nums' : 'text-sm text-muted-foreground tabular-nums'}>{count}</span>
    </Link>
  )
}

function StalledHandovers() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const q = useStalledHandovers()
  if (!q.data?.length) return null
  return (
    <div className="mt-10">
      <h2 className="flex items-center gap-2 text-lg font-semibold">
        <Clock className="size-5 text-lost" aria-hidden /> {t('admin.stalledTitle')}
      </h2>
      <p className="mt-1 text-sm text-muted-foreground">{t('admin.stalledLead')}</p>
      <ul className="mt-3 divide-y rounded-xl border bg-card">
        {q.data.map((h) => (
          <li key={h.claim_id} className="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-sm">
            <span className="font-mono text-xs">{h.claim_id.slice(0, 8)}</span>
            <span className="text-muted-foreground">
              {t('admin.handedOverAt', { when: h.handed_over_at ? formatDateTime(new Date(h.handed_over_at), language) : '—' })}
              {h.reminded_at && <> · {t('admin.reminded')}</>}
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
}

function MatchingQuality() {
  const { t } = useTranslation()
  const q = useMatchQuality()
  const m = q.data
  if (!m) return null
  return (
    <div className="mt-10">
      <h2 className="text-lg font-semibold">{t('admin.qualityTitle')}</h2>
      <p className="mt-1 text-sm text-muted-foreground">{t('admin.qualityLead', { min: m.min_score, email: m.email_score })}</p>
      {m.buckets.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">{t('admin.qualityEmpty')}</p>
      ) : (
        <div className="mt-3 overflow-x-auto rounded-xl border bg-card">
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-left text-xs text-muted-foreground">
              <tr>
                <th className="px-4 py-2 font-medium">{t('admin.qualityBand')}</th>
                <th className="px-4 py-2 text-right font-medium">{t('admin.qualitySuggested')}</th>
                <th className="px-4 py-2 text-right font-medium">{t('admin.qualityConfirmed')}</th>
                <th className="px-4 py-2 text-right font-medium">{t('admin.qualityReported')}</th>
                <th className="px-4 py-2 text-right font-medium">{t('admin.qualityPrecision')}</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {m.buckets.map((b) => {
                const p = precision(b)
                return (
                  <tr key={b.from}>
                    <td className="px-4 py-2 tabular-nums">
                      {b.from}–{b.from + 9}
                    </td>
                    <td className="px-4 py-2 text-right tabular-nums">{b.suggestions}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{b.confirmed}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{b.reported}</td>
                    <td className="px-4 py-2 text-right font-medium tabular-nums">{p == null ? '—' : `${p}%`}</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      {m.reasons.length > 0 && (
        <ul className="mt-3 flex flex-wrap gap-2 text-xs">
          {m.reasons.map((r) => (
            <li key={r.reason} className="rounded-full bg-muted px-3 py-1">
              {t(`matching.reason_${r.reason}`, { defaultValue: r.reason })}: {r.reports} · ⌀ {r.avg_score}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
