import { ScrollText } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { useAuditLogs } from '@/features/admin/hooks'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'

const PREFIXES = ['', 'auth.', 'admin.', 'listing.', 'claim.', 'dispute.', 'reward.', 'payment.', 'message.', 'conversation.', 'handover.'] as const

export function AdminAuditPage() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const isAdmin = useAuthStore((s) => s.user?.role === 'admin')
  const [params, setParams] = useSearchParams()
  const f = {
    action: params.get('action') ?? '',
    target_type: params.get('target_type') ?? '',
    target_id: params.get('target_id') ?? '',
    actor_id: params.get('actor_id') ?? '',
  }
  const [target, setTarget] = useState(f.target_id)
  const q = useAuditLogs(f)
  const set = (k: keyof typeof f, v: string) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }
  if (!isAdmin) {
    return (
      <section className="mx-auto max-w-xl px-4 py-20 text-center sm:px-6">
        <p className="text-lg font-semibold">{t('admin.adminOnly')}</p>
      </section>
    )
  }
  const items = q.data?.pages.flatMap((p) => p.items) ?? []
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <ScrollText className="size-7 text-primary" aria-hidden /> {t('admin.auditTitle')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('admin.auditLead')}</p>
      <div className="mt-6 flex flex-wrap gap-2">
        <select
          aria-label={t('admin.auditAction')}
          className="h-9 rounded-lg border border-input bg-card px-2.5 text-sm"
          value={f.action}
          onChange={(e) => set('action', e.target.value)}
        >
          {PREFIXES.map((p) => <option key={p || 'all'} value={p}>{p ? p.slice(0, -1) : t('admin.auditAll')}</option>)}
        </select>
        <form
          className="flex min-w-56 flex-1 gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            set('target_id', target.trim())
          }}
        >
          <Input value={target} onChange={(e) => setTarget(e.target.value)} placeholder={t('admin.auditTarget')} aria-label={t('admin.auditTarget')} />
          <Button type="submit" variant="outline">{t('admin.search')}</Button>
        </form>
        {(f.actor_id || f.target_type || f.target_id || f.action) && (
          <Button variant="ghost" onClick={() => (setTarget(''), setParams({}, { replace: true }))}>
            {t('admin.clearFilters')}
          </Button>
        )}
      </div>
      {f.actor_id && <p className="mt-2 text-xs text-muted-foreground">{t('admin.auditActor', { id: f.actor_id })}</p>}

      <div className="mt-5 overflow-x-auto rounded-xl border bg-card">
        {q.isPending ? (
          <Skeleton className="h-64" />
        ) : items.length === 0 ? (
          <EmptyState icon={ScrollText} title={t('admin.auditEmpty')} />
        ) : (
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-left text-xs text-muted-foreground">
              <tr>
                <th className="px-3 py-2 font-medium">{t('admin.auditWhen')}</th>
                <th className="px-3 py-2 font-medium">{t('admin.auditAction')}</th>
                <th className="px-3 py-2 font-medium">{t('admin.auditTargetCol')}</th>
                <th className="px-3 py-2 font-medium">{t('admin.auditActorCol')}</th>
                <th className="px-3 py-2 font-medium">{t('admin.auditDetails')}</th>
              </tr>
            </thead>
            <tbody className="divide-y align-top">
              {items.map((l) => (
                <tr key={l.id}>
                  <td className="px-3 py-2 whitespace-nowrap text-xs text-muted-foreground">{formatDateTime(new Date(l.created_at), language)}</td>
                  <td className="px-3 py-2 font-mono text-xs">{l.action}</td>
                  <td className="px-3 py-2 text-xs">
                    {l.target_type && (
                      <button type="button" className="text-left hover:underline" onClick={() => (setTarget(l.target_id), set('target_id', l.target_id))}>
                        {l.target_type}:{l.target_id.slice(0, 8)}
                      </button>
                    )}
                  </td>
                  <td className="px-3 py-2 text-xs">
                    {l.actor_id ? (
                      <button type="button" className="font-mono hover:underline" onClick={() => set('actor_id', l.actor_id!)}>
                        {l.actor_id.slice(0, 8)}
                      </button>
                    ) : (
                      <span className="text-muted-foreground">{t('admin.system')}</span>
                    )}
                    {l.ip && <span className="block text-muted-foreground">{l.ip}</span>}
                  </td>
                  <td className="max-w-xs px-3 py-2 font-mono text-[11px] break-all text-muted-foreground">
                    {Object.keys(l.metadata ?? {}).length > 0 ? JSON.stringify(l.metadata) : ''}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
      {q.hasNextPage && (
        <Button className="mt-4" variant="outline" onClick={() => void q.fetchNextPage()} disabled={q.isFetchingNextPage}>
          {t('listings.browse.loadMore')}
        </Button>
      )}
    </section>
  )
}
