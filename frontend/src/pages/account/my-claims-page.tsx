import { AlertCircle, Inbox, Send } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { ClaimCard } from '@/components/claims/claim-card'
import { EmptyState } from '@/components/empty-state'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useMyClaims } from '@/features/claims/hooks'
import { isOpen } from '@/features/claims/types'
import { cn } from '@/lib/utils'

export function MyClaimsPage() {
  const { t } = useTranslation()
  const [tab, setTab] = useState<'received' | 'sent'>('received')
  const received = useMyClaims('received')
  const sent = useMyClaims('sent')
  const q = tab === 'received' ? received : sent
  const data = q.data ?? []
  const openCount = (received.data ?? []).filter((c) => isOpen(c.status)).length
  return (
    <div>
      <p className="text-sm text-muted-foreground">{t('claims.pageLead')}</p>
      <div role="tablist" className="mt-4 inline-flex rounded-lg bg-muted p-1">
        {(['received', 'sent'] as const).map((v) => (
          <button
            key={v}
            role="tab"
            aria-selected={tab === v}
            onClick={() => setTab(v)}
            className={cn('inline-flex items-center gap-1.5 rounded-md px-4 py-1.5 text-sm font-medium transition-all', tab === v ? 'bg-card shadow-xs' : 'text-muted-foreground hover:text-foreground')}
          >
            {t(v === 'received' ? 'claims.tabReceived' : 'claims.tabSent')}
            {v === 'received' && openCount > 0 && <span className="grid size-5 place-items-center rounded-full bg-primary text-[11px] text-primary-foreground">{openCount}</span>}
          </button>
        ))}
      </div>
      <div className="mt-5 space-y-3">
        {q.isPending ? (
          Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-24 rounded-xl" />)
        ) : q.isError ? (
          <EmptyState icon={AlertCircle} title={t('listings.browse.loadError')}>
            <Button variant="outline" onClick={() => q.refetch()}>
              {t('common.retry')}
            </Button>
          </EmptyState>
        ) : data.length === 0 ? (
          tab === 'received' ? (
            <EmptyState icon={Inbox} title={t('claims.emptyReceived')} hint={t('claims.emptyReceivedHint')}>
              <Link to="/post?kind=found" className={buttonVariants({ size: 'lg' })}>
                {t('nav.post')}
              </Link>
            </EmptyState>
          ) : (
            <EmptyState icon={Send} title={t('claims.emptySent')} hint={t('claims.emptySentHint')}>
              <Link to="/found" className={buttonVariants({ size: 'lg' })}>
                {t('nav.found')}
              </Link>
            </EmptyState>
          )
        ) : (
          data.map((c, i) => <ClaimCard key={c.id} claim={c} className="animate-in fill-mode-both fade-in slide-in-from-bottom-2 duration-300" style={{ animationDelay: `${i * 40}ms` }} />)
        )}
      </div>
    </div>
  )
}
