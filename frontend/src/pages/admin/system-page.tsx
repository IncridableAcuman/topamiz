import { Activity, CreditCard, Database, RefreshCw, Server, Workflow } from 'lucide-react'
import type { TFunction } from 'i18next'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { StatTile } from '@/components/admin/admin-layout'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { useSystemStatus } from '@/features/admin/hooks'
import type { SystemStatus } from '@/features/admin/types'

/** Thresholds match docs/operations/MONITORING.md. */
const WARN = { pingMs: 50, backlog: 100, oldestSec: 300, heapMiB: 300 }

function duration(sec: number, t: TFunction): string {
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (d > 0) return t('system.dh', { d, h })
  if (h > 0) return t('system.hm', { h, m })
  return t('system.m', { m: Math.max(m, 0) })
}

/** Admin-only view of this API instance: the first place to look when an alert fires. */
export function AdminSystemPage() {
  const { t } = useTranslation()
  const isAdmin = useAuthStore((s) => s.user?.role === 'admin')
  const q = useSystemStatus(isAdmin)
  if (!isAdmin) {
    return (
      <section className="mx-auto max-w-xl px-4 py-20 text-center sm:px-6">
        <p className="text-lg font-semibold">{t('admin.adminOnly')}</p>
      </section>
    )
  }
  const s = q.data
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
            <Server className="size-7 text-primary" aria-hidden /> {t('system.title')}
          </h1>
          <p className="mt-2 text-muted-foreground">{t('system.lead')}</p>
        </div>
        <Button variant="outline" size="sm" onClick={() => q.refetch()} disabled={q.isFetching}>
          <RefreshCw className={q.isFetching ? 'animate-spin' : undefined} aria-hidden /> {t('system.refresh')}
        </Button>
      </div>

      {q.isError ? (
        <p role="alert" className="mt-8 rounded-xl border border-destructive/40 bg-destructive/5 p-4 text-sm text-destructive">{t('system.error')}</p>
      ) : !s ? (
        <div className="mt-8 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: 8 }, (_, i) => <Skeleton key={i} className="h-24 rounded-xl" />)}
        </div>
      ) : (
        <Status s={s} />
      )}
    </section>
  )
}

function Status({ s }: { s: SystemStatus }) {
  const { t } = useTranslation()
  const backlog = s.matching.pending + s.matching.retrying
  const mode = s.payments.mode
  return (
    <>
      <Group icon={<Activity className="size-4" aria-hidden />} title={t('system.instance')}>
        <StatTile label={t('system.version')} value={s.version} />
        <StatTile label={t('system.uptime')} value={duration(s.uptime_seconds, t)} />
        <StatTile label={t('system.heap')} value={`${s.heap_mib.toFixed(0)} MiB`} hint={t('system.sys', { mib: s.sys_mib.toFixed(0) })} tone={s.heap_mib > WARN.heapMiB ? 'warn' : undefined} />
        <StatTile label={t('system.goroutines')} value={s.goroutines} hint={t('system.gc', { count: s.gc_cycles })} />
      </Group>

      <Group icon={<Database className="size-4" aria-hidden />} title={t('system.database')}>
        <StatTile label={t('system.ping')} value={`${s.db.ping_ms.toFixed(1)} ms`} tone={s.db.ping_ms > WARN.pingMs ? 'warn' : undefined} />
        <StatTile label={t('system.conns')} value={`${s.db.acquired_conns} / ${s.db.max_conns}`} hint={t('system.connsHint', { total: s.db.total_conns, idle: s.db.idle_conns })}
          tone={s.db.acquired_conns >= s.db.max_conns ? 'warn' : undefined} />
        <StatTile label={t('system.waits')} value={s.db.wait_count} hint={t('system.waitsHint', { ms: s.db.wait_ms_total.toFixed(0) })} />
      </Group>

      <Group icon={<Workflow className="size-4" aria-hidden />} title={t('system.matching')}>
        <StatTile label={t('system.backlog')} value={backlog} hint={t('system.retrying', { count: s.matching.retrying })} tone={backlog > WARN.backlog ? 'warn' : undefined} />
        <StatTile label={t('system.oldest')} value={duration(s.matching.oldest_seconds, t)} tone={s.matching.oldest_seconds > WARN.oldestSec ? 'warn' : undefined} />
      </Group>

      <Group icon={<CreditCard className="size-4" aria-hidden />} title={t('system.payments')}>
        <StatTile label={t('system.payMode')} value={t(`system.mode_${mode}`)} tone={mode === 'live' ? 'found' : undefined} />
        {mode !== 'disabled' && (
          <>
            <StatTile label={t('system.fiscal')} value={s.payments.fiscal_receipt ? t('system.on') : t('system.off')} tone={mode === 'live' && !s.payments.fiscal_receipt ? 'warn' : undefined} />
            <StatTile label={t('system.allowlist')} value={s.payments.ip_allowlist ? t('system.on') : t('system.off')} tone={!s.payments.ip_allowlist ? 'warn' : undefined} />
          </>
        )}
      </Group>
    </>
  )
}

function Group({ icon, title, children }: { icon: ReactNode; title: string; children: ReactNode }) {
  return (
    <>
      <h2 className="mt-8 flex items-center gap-2 text-sm font-semibold tracking-wide text-muted-foreground uppercase">
        {icon} {title}
      </h2>
      <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">{children}</div>
    </>
  )
}
