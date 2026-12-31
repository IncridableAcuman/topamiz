import { MapPinCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { cn } from '@/lib/utils'

/**
 * The TOPAMIZ mark bobbing inside expanding rings, over an indeterminate bar.
 * Fades in after a short delay so fast loads never flash it.
 */
export function BrandLoader({ label: labelProp, showLabel = false, className }: { label?: string; showLabel?: boolean; className?: string }) {
  const { t } = useTranslation()
  const label = labelProp ?? t('common.loading')
  return (
    <div role="status" aria-label={label} className={cn('flex animate-in flex-col items-center gap-5 fill-mode-both fade-in delay-200 duration-500', className)}>
      <div className="relative grid size-16 place-items-center">
        <span className="absolute inset-0 animate-ring rounded-2xl bg-primary/30" aria-hidden />
        <span className="absolute inset-0 animate-ring rounded-2xl bg-primary/25 [animation-delay:0.9s]" aria-hidden />
        <span className="relative grid size-16 animate-bob place-items-center rounded-2xl bg-primary text-primary-foreground shadow-lg shadow-primary/30">
          <MapPinCheck className="size-8" strokeWidth={2.25} aria-hidden />
        </span>
      </div>
      <div className="h-1 w-32 overflow-hidden rounded-full bg-primary/10" aria-hidden>
        <div className="h-full w-1/3 animate-indeterminate rounded-full bg-primary" />
      </div>
      {showLabel && <p className="text-sm font-medium text-muted-foreground">{label}</p>}
    </div>
  )
}

export function PageLoader({ label }: { label?: string }) {
  return (
    <div className="grid min-h-[55vh] place-items-center">
      <BrandLoader label={label} />
    </div>
  )
}
