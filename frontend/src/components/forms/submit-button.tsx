import { Loader2 } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

export function SubmitButton({ pending, pendingText, children, className }: { pending: boolean; pendingText?: string; children: ReactNode; className?: string }) {
  return (
    <Button
      type="submit"
      size="lg"
      disabled={pending}
      aria-busy={pending}
      className={cn('relative h-11 w-full overflow-hidden text-[15px] transition-all active:scale-[0.98] disabled:opacity-90', className)}
    >
      {pending && <span className="absolute inset-x-0 bottom-0 h-0.5 animate-indeterminate bg-primary-foreground/60" aria-hidden />}
      {pending && <Loader2 className="animate-spin" aria-hidden />}
      <span key={pending ? 'p' : 'i'} className="animate-in fade-in-0 duration-200">
        {pending && pendingText ? pendingText : children}
      </span>
    </Button>
  )
}
