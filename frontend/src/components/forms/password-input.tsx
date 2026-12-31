import { Eye, EyeOff } from 'lucide-react'
import { type ComponentProps, useState } from 'react'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

export function PasswordInput({ className, ...props }: ComponentProps<'input'>) {
  const [visible, setVisible] = useState(false)
  return (
    <div className="relative">
      <Input type={visible ? 'text' : 'password'} className={cn('pr-10', className)} {...props} />
      <button
        type="button"
        onClick={() => setVisible((v) => !v)}
        className="absolute inset-y-0 right-0 grid w-10 place-items-center rounded-r-lg text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
        aria-label={visible ? 'Parolni yashirish' : "Parolni ko'rsatish"}
        aria-pressed={visible}
      >
        {visible ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
      </button>
    </div>
  )
}

/** Live checklist matching the backend password policy. */
export function PasswordRules({ value }: { value: string }) {
  const rules = [
    { ok: value.length >= 8, label: 'Kamida 8 ta belgi' },
    { ok: /\p{L}/u.test(value), label: 'Kamida bitta harf' },
    { ok: /\p{N}/u.test(value), label: 'Kamida bitta raqam' },
  ]
  return (
    <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-[13px]" aria-label="Parol talablari">
      {rules.map((r) => (
        <li key={r.label} className={cn('flex items-center gap-1.5', r.ok ? 'text-found' : 'text-muted-foreground')}>
          <span aria-hidden className={cn('size-1.5 rounded-full', r.ok ? 'bg-found' : 'bg-muted-foreground/40')} />
          {r.label}
          <span className="sr-only">{r.ok ? ' — bajarildi' : ' — bajarilmagan'}</span>
        </li>
      ))}
    </ul>
  )
}
