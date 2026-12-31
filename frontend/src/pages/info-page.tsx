import { FileText, LifeBuoy, Lock, ShieldCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'

type Page = 'terms' | 'privacy' | 'safety' | 'contact'
type Section = { readonly title: string; readonly items: readonly string[] }

const ICONS = { terms: FileText, privacy: Lock, safety: ShieldCheck, contact: LifeBuoy } as const

/** Prohibited listing categories (backend listings.Prohibited). */
const PROHIBITED = ['weapons', 'drugs', 'sale', 'stolen', 'personal_data', 'adult', 'hate', 'counterfeit'] as const

/** Footer pages: rules, privacy, safe handover and how to reach the team. */
export function InfoPage({ page }: { page: Page }) {
  const { t } = useTranslation()
  const Icon = ICONS[page]
  const sections = t(`info.${page}.sections`, { returnObjects: true }) as unknown as readonly Section[]
  return (
    <article className="mx-auto max-w-3xl px-4 py-10 sm:px-6 md:py-14">
      <h1 className="flex items-center gap-3 text-3xl font-bold tracking-tight">
        <Icon className="size-8 text-primary" aria-hidden /> {t(`info.${page}.title`)}
      </h1>
      <p className="mt-3 text-muted-foreground">{t(`info.${page}.lead`)}</p>
      {(page === 'terms' || page === 'privacy') && (
        <p role="note" className="mt-4 rounded-lg border border-amber-500/30 bg-amber-500/10 px-4 py-3 text-sm text-amber-900 dark:text-amber-100">
          {t('info.draft')}
        </p>
      )}
      {Array.isArray(sections) &&
        sections.map((s) => (
          <section key={s.title} className="mt-8">
            <h2 className="text-xl font-semibold">{s.title}</h2>
            <ul className="mt-3 list-disc space-y-2 pl-5 text-[15px] leading-relaxed">
              {s.items.map((x: string) => (
                <li key={x}>{x}</li>
              ))}
            </ul>
          </section>
        ))}
      {page === 'terms' && (
        <section className="mt-8" aria-labelledby="prohibited">
          <h2 id="prohibited" className="text-xl font-semibold">
            {t('info.prohibitedTitle')}
          </h2>
          <p className="mt-2 text-sm text-muted-foreground">{t('info.prohibitedLead')}</p>
          <dl className="mt-4 grid gap-3 sm:grid-cols-2">
            {PROHIBITED.map((code) => (
              <div key={code} className="rounded-xl border bg-card p-4">
                <dt className="font-medium">{t(`info.prohibited.${code}.title`)}</dt>
                <dd className="mt-1 text-sm text-muted-foreground">{t(`info.prohibited.${code}.text`)}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
    </article>
  )
}
