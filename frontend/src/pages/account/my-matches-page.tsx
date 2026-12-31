import { AlertCircle, EyeOff, Sparkles } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { MatchCard } from '@/components/matching/match-card'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { type MatchView, useMyMatches } from '@/features/matching/hooks'
import { cn } from '@/lib/utils'

export function MyMatchesPage() {
  const { t } = useTranslation()
  const [view, setView] = useState<MatchView>('active')
  const { data = [], isPending, isError, refetch } = useMyMatches(view)
  return (
    <div>
      <p className="text-sm text-muted-foreground">{t('matching.pageLead')}</p>
      <div role="tablist" className="mt-4 inline-flex rounded-lg bg-muted p-1">
        {(['active', 'hidden'] as const).map((v) => (
          <button
            key={v}
            role="tab"
            aria-selected={view === v}
            onClick={() => setView(v)}
            className={cn('rounded-md px-4 py-1.5 text-sm font-medium transition-all', view === v ? 'bg-card shadow-xs' : 'text-muted-foreground hover:text-foreground')}
          >
            {t(v === 'active' ? 'matching.tabActive' : 'matching.tabHidden')}
          </button>
        ))}
      </div>
      <div className="mt-5 space-y-3">
        {isPending ? (
          Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-28 rounded-xl" />)
        ) : isError ? (
          <EmptyState icon={AlertCircle} title={t('listings.browse.loadError')}>
            <Button variant="outline" onClick={() => refetch()}>
              {t('common.retry')}
            </Button>
          </EmptyState>
        ) : data.length === 0 ? (
          view === 'active' ? (
            <EmptyState icon={Sparkles} title={t('matching.emptyActive')} hint={t('matching.emptyActiveHint')}>
              <Link to="/post" className={buttonVariants({ size: 'lg' })}>
                {t('nav.post')}
              </Link>
            </EmptyState>
          ) : (
            <EmptyState icon={EyeOff} title={t('matching.emptyHidden')} />
          )
        ) : (
          data.map((m, i) => (
            <MatchCard key={m.id} match={m} showMine className="animate-in fill-mode-both fade-in slide-in-from-bottom-2 duration-300" style={{ animationDelay: `${i * 50}ms` }} />
          ))
        )}
      </div>
    </div>
  )
}
