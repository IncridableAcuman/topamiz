import { BadgeCheck, EyeOff, ShieldCheck } from 'lucide-react'
import type { ReactNode } from 'react'

const POINTS = [
  { icon: EyeOff, text: 'Telefon raqamingiz hech kimga ko‘rsatilmaydi' },
  { icon: BadgeCheck, text: 'Buyum faqat haqiqiy egasiga qaytariladi' },
  { icon: ShieldCheck, text: 'Barcha muloqot platformaning yopiq chatida' },
]

export function AuthLayout({ title, subtitle, children, footer }: { title: string; subtitle?: ReactNode; children: ReactNode; footer?: ReactNode }) {
  return (
    <section className="mx-auto grid max-w-5xl gap-8 px-4 py-10 sm:px-6 md:py-16 lg:grid-cols-[1fr_1.05fr] lg:items-center">
      <aside className="hidden rounded-3xl bg-primary p-10 text-primary-foreground lg:block">
        <p className="text-sm font-semibold opacity-80">TOPAMIZ</p>
        <p className="mt-3 text-3xl font-bold leading-tight">Yo‘qolgan narsa — egasiga, topgan insonga — rahmat.</p>
        <ul className="mt-10 space-y-5">
          {POINTS.map(({ icon: Icon, text }) => (
            <li key={text} className="flex items-start gap-3">
              <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-primary-foreground/15">
                <Icon className="size-4" aria-hidden />
              </span>
              <span className="pt-1.5 text-sm opacity-90">{text}</span>
            </li>
          ))}
        </ul>
      </aside>
      <div className="mx-auto w-full max-w-md">
        <div className="rounded-2xl border border-border bg-card p-6 shadow-sm sm:p-8">
          <h1 className="text-2xl font-bold">{title}</h1>
          {subtitle && <p className="mt-2 text-sm text-muted-foreground">{subtitle}</p>}
          <div className="mt-6">{children}</div>
        </div>
        {footer && <div className="mt-5 text-center text-sm text-muted-foreground">{footer}</div>}
      </div>
    </section>
  )
}

/** Centered status card for success / error / pending states. */
export function StatusCard({ icon, tone = 'primary', title, children }: { icon: ReactNode; tone?: 'primary' | 'success' | 'error'; title: string; children?: ReactNode }) {
  const toneCls = { primary: 'bg-primary/10 text-primary', success: 'bg-found-soft text-found', error: 'bg-destructive/10 text-destructive' }[tone]
  return (
    <section className="mx-auto flex max-w-md flex-col items-center px-4 py-20 text-center">
      <span className={`grid size-14 place-items-center rounded-2xl ${toneCls}`}>{icon}</span>
      <h1 className="mt-6 text-2xl font-bold">{title}</h1>
      <div className="mt-3 w-full text-muted-foreground">{children}</div>
    </section>
  )
}
