import { BadgeCheck, EyeOff, FileSearch, Handshake, HeartHandshake, Lock, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'

const STEPS = [
  { icon: FileSearch, n: 1 },
  { icon: Sparkles, n: 2 },
  { icon: BadgeCheck, n: 3 },
  { icon: Handshake, n: 4 },
] as const

const TRUST = [
  { icon: EyeOff, n: 1 },
  { icon: Lock, n: 2 },
  { icon: HeartHandshake, n: 3 },
] as const

export function HowItWorksSection() {
  const { t } = useTranslation()
  return (
    <section id="how-it-works" className="scroll-mt-20 border-y border-border bg-muted/40">
      <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6 md:py-20">
        <div className="max-w-2xl">
          <p className="text-sm font-semibold text-primary">{t('home.how.eyebrow')}</p>
          <h2 className="mt-2 text-3xl font-bold sm:text-4xl">{t('home.how.title')}</h2>
        </div>
        <ol className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {STEPS.map(({ icon: Icon, n }) => (
            <li key={n} className="relative rounded-2xl border border-border bg-card p-6 shadow-xs">
              <span className="absolute right-5 top-5 text-4xl font-black text-muted-foreground/15" aria-hidden>
                {n}
              </span>
              <span className="grid size-11 place-items-center rounded-xl bg-primary/10 text-primary">
                <Icon className="size-5" aria-hidden />
              </span>
              <h3 className="mt-5 font-semibold">
                <span className="sr-only">{t('home.how.step', { n })}</span>
                {t(`home.how.s${n}Title`)}
              </h3>
              <p className="mt-2 text-sm text-muted-foreground">{t(`home.how.s${n}Text`)}</p>
            </li>
          ))}
        </ol>
        <div className="mt-10 grid gap-6 rounded-2xl bg-primary p-6 text-primary-foreground sm:grid-cols-3 sm:p-8">
          {TRUST.map(({ icon: Icon, n }) => (
            <div key={n} className="flex gap-3">
              <Icon className="mt-0.5 size-5 shrink-0 opacity-90" aria-hidden />
              <div>
                <p className="font-semibold">{t(`home.how.t${n}Title`)}</p>
                <p className="mt-1 text-sm opacity-80">{t(`home.how.t${n}Text`)}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
