import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Label } from '@/components/ui/label'
import { translateMessage } from '@/i18n'
import { cn } from '@/lib/utils'

type FieldProps = {
  id: string
  label: string
  error?: string
  hint?: ReactNode
  action?: ReactNode
  className?: string
  children: ReactNode
}

/** Label + control + hint/error. Pass `aria-describedby={describedBy(id, error)}` to the control. */
export function Field({ id, label, error, hint, action, className, children }: FieldProps) {
  useTranslation() // re-render on language change
  const message = translateMessage(error)
  return (
    <div className={cn('space-y-1.5', className)}>
      <div className="flex items-center justify-between gap-2">
        <Label htmlFor={id}>{label}</Label>
        {action}
      </div>
      {children}
      {message ? (
        <p id={`${id}-error`} className="text-[13px] text-destructive" role="alert">
          {message}
        </p>
      ) : hint ? (
        <p id={`${id}-hint`} className="text-[13px] text-muted-foreground">
          {hint}
        </p>
      ) : null}
    </div>
  )
}
