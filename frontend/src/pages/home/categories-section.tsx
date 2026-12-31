import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { CATEGORIES } from '@/data/categories'

export function CategoriesSection() {
  const { t } = useTranslation()
  return (
    <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <div className="flex items-end justify-between gap-4">
        <div>
          <p className="text-sm font-semibold text-primary">{t('home.categories.eyebrow')}</p>
          <h2 className="mt-2 text-3xl font-bold">{t('home.categories.title')}</h2>
        </div>
      </div>
      <ul className="mt-8 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
        {CATEGORIES.map(({ slug, icon: Icon }) => (
          <li key={slug}>
            <Link
              to={`/lost?category=${slug}`}
              className="group flex items-center gap-3 rounded-xl border border-border bg-card p-4 outline-none transition hover:border-primary/40 hover:shadow-sm focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-secondary text-secondary-foreground transition-colors group-hover:bg-primary group-hover:text-primary-foreground">
                <Icon className="size-5" aria-hidden />
              </span>
              <span className="text-sm font-medium">{t(`categories.${slug}`)}</span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
