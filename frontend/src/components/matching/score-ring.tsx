import { useTranslation } from 'react-i18next'
import { strength } from '@/features/matching/explain'
import { cn } from '@/lib/utils'

const TONE = { strong: 'text-found', medium: 'text-primary', weak: 'text-lost' } as const

/** Circular score gauge; the arc animates in on mount. */
export function ScoreRing({ score, size = 56, className }: { score: number; size?: number; className?: string }) {
  const { t } = useTranslation()
  const r = 42
  const c = 2 * Math.PI * r
  const s = strength(score)
  return (
    <div
      className={cn('relative grid shrink-0 place-items-center', TONE[s], className)}
      style={{ width: size, height: size }}
      role="img"
      aria-label={`${t('matching.scoreLabel')}: ${t('matching.score', { score })}`}
    >
      <svg viewBox="0 0 100 100" className="absolute inset-0 -rotate-90">
        <circle cx="50" cy="50" r={r} fill="none" stroke="currentColor" strokeWidth="9" className="opacity-15" />
        <circle
          cx="50"
          cy="50"
          r={r}
          fill="none"
          stroke="currentColor"
          strokeWidth="9"
          strokeLinecap="round"
          strokeDasharray={c}
          strokeDashoffset={c * (1 - score / 100)}
          className="animate-[ring-fill_900ms_cubic-bezier(.2,.8,.2,1)_both]"
          style={{ ['--ring-from' as string]: c } as React.CSSProperties}
        />
      </svg>
      <span className="font-bold tabular-nums" style={{ fontSize: size * 0.3 }}>
        {score}
        <span className="text-[0.55em] opacity-70">%</span>
      </span>
    </div>
  )
}
