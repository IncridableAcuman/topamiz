import { ArrowRight, Camera, ClipboardList, Gift, KeyRound, MapPin, MessageSquareLock } from 'lucide-react'
import { Link } from 'react-router'
import { cn } from '@/lib/utils'

const PANELS = [
  {
    kind: 'lost' as const,
    id: 'lost',
    eyebrow: "Yo'qolgan buyumlar",
    title: 'Buyumingizni yo‘qotdingizmi?',
    text: "E'lon bering — tizim topilgan buyumlar orasidan mosini o'zi qidiradi va topilishi bilan sizga xabar beradi.",
    points: [
      { icon: ClipboardList, text: 'Buyum, joy va sanani kiriting' },
      { icon: KeyRound, text: 'Faqat siz biladigan maxfiy belgilarni yozing' },
      { icon: Gift, text: "Xohlasangiz, topgan insonga mukofot taklif qiling" },
    ],
    cta: { to: '/post?kind=lost', label: "Yo'qolgan buyum e'loni" },
    browse: { to: '/lost', label: "Yo'qolganlarni ko'rish" },
  },
  {
    kind: 'found' as const,
    id: 'found',
    eyebrow: 'Topilgan buyumlar',
    title: 'Biror narsa topib oldingizmi?',
    text: "Rasm va topilgan joyni joylang. Egasi o'zini tasdiqlamaguncha buyum hech kimga berilmaydi — siz ham himoyadasiz.",
    points: [
      { icon: Camera, text: 'Rasm yuklang, nozik joylarini yashiring' },
      { icon: MapPin, text: 'Topilgan hudud va vaqtni belgilang' },
      { icon: MessageSquareLock, text: "Egasi bilan faqat yopiq chat orqali gaplashing" },
    ],
    cta: { to: '/post?kind=found', label: "Topilgan buyum e'loni" },
    browse: { to: '/found', label: "Topilganlarni ko'rish" },
  },
]

export function LostFoundSection() {
  return (
    <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <div className="grid gap-6 md:grid-cols-2">
        {PANELS.map((p) => (
          <div
            key={p.kind}
            id={p.id}
            className={cn('flex flex-col rounded-2xl border p-6 sm:p-8', p.kind === 'lost' ? 'border-lost/20 bg-lost-soft/50' : 'border-found/20 bg-found-soft/50')}
          >
            <p className={cn('text-sm font-semibold', p.kind === 'lost' ? 'text-lost' : 'text-found')}>{p.eyebrow}</p>
            <h2 className="mt-2 text-2xl font-bold sm:text-3xl">{p.title}</h2>
            <p className="mt-3 text-muted-foreground">{p.text}</p>
            <ul className="mt-6 space-y-3">
              {p.points.map(({ icon: Icon, text }) => (
                <li key={text} className="flex items-center gap-3 text-sm">
                  <span className={cn('grid size-8 shrink-0 place-items-center rounded-lg bg-card shadow-xs', p.kind === 'lost' ? 'text-lost' : 'text-found')}>
                    <Icon className="size-4" aria-hidden />
                  </span>
                  {text}
                </li>
              ))}
            </ul>
            <div className="mt-8 flex flex-wrap items-center gap-4">
              <Link
                to={p.cta.to}
                className={cn(
                  'inline-flex h-11 items-center gap-2 rounded-lg px-5 text-sm font-semibold transition-colors focus-visible:ring-3 focus-visible:ring-ring/50 outline-none',
                  p.kind === 'lost' ? 'bg-lost text-lost-foreground hover:bg-lost/90' : 'bg-found text-found-foreground hover:bg-found/90',
                )}
              >
                {p.cta.label} <ArrowRight className="size-4" aria-hidden />
              </Link>
              <Link to={p.browse.to} className="text-sm font-medium underline-offset-4 hover:underline">
                {p.browse.label}
              </Link>
            </div>
          </div>
        ))}
      </div>
    </section>
  )
}
