import { useTranslation } from 'react-i18next'
import { useMeta } from '@/features/system/use-meta'
import { cn } from '@/lib/utils'

/** Small indicator that proves the frontend ↔ API wiring works. */
export function ApiStatus() {
  const { t } = useTranslation()
  const { data, isPending, isError } = useMeta()
  const state = isPending ? 'pending' : isError ? 'down' : 'up'
  const label = { pending: t('apiStatus.pending'), down: t('apiStatus.down'), up: t('apiStatus.up', { version: data?.version ?? '' }) }[state]

  return (
    <span className="inline-flex items-center gap-2 text-xs text-muted-foreground" role="status" aria-live="polite">
      <span
        aria-hidden
        className={cn('size-2 rounded-full', {
          'animate-pulse bg-muted-foreground/50': state === 'pending',
          'bg-destructive': state === 'down',
          'bg-found': state === 'up',
        })}
      />
      {label}
    </span>
  )
}
