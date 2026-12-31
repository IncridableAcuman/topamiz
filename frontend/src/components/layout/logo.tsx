import { MapPinCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { cn } from '@/lib/utils'

export function Logo({ className }: { className?: string }) {
  const { t } = useTranslation()
  return (
    <Link to="/" className={cn('group inline-flex items-center gap-2 rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50', className)} aria-label={t('nav.homeAria')}>
      <span className="grid size-8 place-items-center rounded-lg bg-primary text-primary-foreground shadow-sm transition-transform group-hover:-rotate-6">
        <MapPinCheck className="size-[18px]" strokeWidth={2.25} aria-hidden />
      </span>
      <span className="text-lg font-bold tracking-tight">
        TOPA<span className="text-primary">MIZ</span>
      </span>
    </Link>
  )
}
