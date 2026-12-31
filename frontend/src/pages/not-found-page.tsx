import { SearchX } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { buttonVariants } from '@/components/ui/button'

export function NotFoundPage() {
  const { t } = useTranslation()
  return (
    <section className="mx-auto flex max-w-xl flex-col items-center px-4 py-24 text-center">
      <span className="grid size-14 place-items-center rounded-2xl bg-lost-soft text-lost">
        <SearchX className="size-6" aria-hidden />
      </span>
      <p className="mt-6 text-sm font-semibold text-muted-foreground">404</p>
      <h1 className="mt-1 text-3xl font-bold">{t('notFound.title')}</h1>
      <p className="mt-3 text-muted-foreground">{t('notFound.text')}</p>
      <Link to="/" className={buttonVariants({ size: 'lg', className: 'mt-8' })}>
        {t('common.homePage')}
      </Link>
    </section>
  )
}
