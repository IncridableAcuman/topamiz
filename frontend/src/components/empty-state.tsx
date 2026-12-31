import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

export function EmptyState({ icon: Icon, title, hint, children, className }: { icon: LucideIcon; title: string; hint?: string; children?: ReactNode; className?: string }) {
  return (
    <div className={cn('flex animate-in flex-col items-center rounded-2xl border border-dashed border-border px-6 py-14 text-center fade-in zoom-in-[0.98] duration-500', className)}>
      <span className="grid size-14 animate-pop place-items-center rounded-2xl bg-secondary text-secondary-foreground">
        <Icon className="size-6" aria-hidden />
      </span>
      <p className="mt-5 text-lg font-semibold">{title}</p>
      {hint && <p className="mt-1.5 max-w-md text-sm text-muted-foreground">{hint}</p>}
      {children && <div className="mt-6 flex flex-wrap justify-center gap-3">{children}</div>}
    </div>
  )
}
