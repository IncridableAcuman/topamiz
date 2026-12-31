import { ShieldCheck, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { cn } from '@/lib/utils'

/**
 * Algorithmic suggestions and verified matches must never look alike:
 * suggestions are dashed and muted; confirmed matches are solid green.
 */
export function MatchBadge({ confirmed, className }: { confirmed: boolean; className?: string }) {
  const { t } = useTranslation()
  return confirmed ? (
    <span title={t('matching.confirmedHint')} className={cn('inline-flex items-center gap-1 rounded-full bg-found px-2.5 py-0.5 text-xs font-semibold text-white', className)}>
      <ShieldCheck className="size-3.5" aria-hidden /> {t('matching.confirmed')}
    </span>
  ) : (
    <span
      title={t('matching.suggestionHint')}
      className={cn('inline-flex items-center gap-1 rounded-full border border-dashed border-primary/50 bg-primary/5 px-2.5 py-0.5 text-xs font-medium text-primary', className)}
    >
      <Sparkles className="size-3.5" aria-hidden /> {t('matching.suggestion')}
    </span>
  )
}
