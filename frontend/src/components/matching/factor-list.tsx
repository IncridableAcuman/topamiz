import { CalendarDays, FileText, LayoutGrid, MapPin, Palette, Smartphone, Tag, Type } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useCategories, useRegions } from '@/features/catalog/catalog'
import { explain } from '@/features/matching/explain'
import type { Factor, FactorKey, Verdict } from '@/features/matching/types'
import { useLanguage } from '@/i18n'
import { cn } from '@/lib/utils'

const ICONS: Record<FactorKey, typeof Tag> = {
  category: LayoutGrid,
  title: Type,
  description: FileText,
  color: Palette,
  brand: Tag,
  model: Smartphone,
  location: MapPin,
  date: CalendarDays,
}

const BAR: Record<Verdict, string> = { match: 'bg-found', partial: 'bg-primary', mismatch: 'bg-destructive', unknown: 'bg-muted-foreground/40' }
const CHIP: Record<Verdict, string> = {
  match: 'bg-found-soft text-found',
  partial: 'bg-primary/10 text-primary',
  mismatch: 'bg-destructive/10 text-destructive',
  unknown: 'bg-muted text-muted-foreground',
}

const fmt = (n: number) => (Number.isInteger(n) ? String(n) : n.toFixed(1))

/** Explains a score factor by factor: what was compared and what it earned. */
export function FactorList({ factors, compact }: { factors: Factor[]; compact?: boolean }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const { data: categories = [] } = useCategories()
  const { data: regions = [] } = useRegions()
  return (
    <ul className={cn('divide-y divide-border', compact && 'text-sm')}>
      {factors.map((f, i) => {
        const Icon = ICONS[f.key]
        const share = f.weight > 0 ? Math.max(0, f.points) / f.weight : 0
        return (
          <li key={f.key} className="flex animate-in items-start gap-3 py-3 fill-mode-both fade-in slide-in-from-left-2 duration-300" style={{ animationDelay: `${i * 50}ms` }}>
            <span className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-lg bg-secondary text-secondary-foreground">
              <Icon className="size-4" aria-hidden />
            </span>
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <span className="font-medium">{t(`matching.f.${f.key}`)}</span>
                <span className={cn('rounded-full px-2 py-px text-[11px] font-semibold', CHIP[f.verdict])}>{t(`matching.verdict_${f.verdict}`)}</span>
              </div>
              <p className="mt-0.5 text-sm text-muted-foreground [overflow-wrap:anywhere]">{explain(f, t, { categories, regions, language })}</p>
              <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden>
                <div className={cn('h-full rounded-full transition-all duration-700', BAR[f.verdict])} style={{ width: `${share * 100}%` }} />
              </div>
            </div>
            <span className={cn('shrink-0 pt-0.5 text-sm font-semibold tabular-nums', f.points < 0 ? 'text-destructive' : 'text-foreground')}>
              {f.points > 0 ? '+' : f.points < 0 ? '−' : ''}
              {fmt(Math.abs(f.points))}
              <span className="font-normal text-muted-foreground"> / {fmt(f.weight)}</span>
            </span>
          </li>
        )
      })}
    </ul>
  )
}
