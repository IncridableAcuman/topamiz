import { ArrowRight, Camera, ClipboardList, Gift, KeyRound, MapPin, MessageSquareLock } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { cn } from '@/lib/utils'

const PANELS = [
  { kind: 'lost' as const, icons: [ClipboardList, KeyRound, Gift], cta: '/post?kind=lost', browse: '/lost' },
  { kind: 'found' as const, icons: [Camera, MapPin, MessageSquareLock], cta: '/post?kind=found', browse: '/found' },
]

export function LostFoundSection() {
  const { t } = useTranslation()
  return (
    <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <div className="grid gap-6 md:grid-cols-2">
        {PANELS.map((p) => {
          const k = `home.panels.${p.kind}` as const
          const points = [t(`${k}.p1`), t(`${k}.p2`), t(`${k}.p3`)]
          return (
            <div
              key={p.kind}
              id={p.kind}
              className={cn('flex flex-col rounded-2xl border p-6 sm:p-8', p.kind === 'lost' ? 'border-lost/20 bg-lost-soft/50' : 'border-found/20 bg-found-soft/50')}
            >
              <p className={cn('text-sm font-semibold', p.kind === 'lost' ? 'text-lost' : 'text-found')}>{t(`${k}.eyebrow`)}</p>
              <h2 className="mt-2 text-2xl font-bold sm:text-3xl">{t(`${k}.title`)}</h2>
              <p className="mt-3 text-muted-foreground">{t(`${k}.text`)}</p>
              <ul className="mt-6 space-y-3">
                {points.map((text, i) => {
                  const Icon = p.icons[i]
                  return (
                    <li key={i} className="flex items-center gap-3 text-sm">
                      <span className={cn('grid size-8 shrink-0 place-items-center rounded-lg bg-card shadow-xs', p.kind === 'lost' ? 'text-lost' : 'text-found')}>
                        <Icon className="size-4" aria-hidden />
                      </span>
                      {text}
                    </li>
                  )
                })}
              </ul>
              <div className="mt-8 flex flex-wrap items-center gap-4">
                <Link
                  to={p.cta}
                  className={cn(
                    'inline-flex h-11 items-center gap-2 rounded-lg px-5 text-sm font-semibold transition-colors focus-visible:ring-3 focus-visible:ring-ring/50 outline-none',
                    p.kind === 'lost' ? 'bg-lost text-lost-foreground hover:bg-lost/90' : 'bg-found text-found-foreground hover:bg-found/90',
                  )}
                >
                  {t(`${k}.cta`)} <ArrowRight className="size-4" aria-hidden />
                </Link>
                <Link to={p.browse} className="text-sm font-medium underline-offset-4 hover:underline">
                  {t(`${k}.browse`)}
                </Link>
              </div>
            </div>
          )
        })}
      </div>
    </section>
  )
}
