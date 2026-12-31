import { Hammer } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { buttonVariants } from '@/components/ui/button'

/** Placeholder for routes whose module ships in a later phase. */
export function ComingSoonPage({ titleKey, phase }: { titleKey: 'comingSoon.lostTitle' | 'comingSoon.foundTitle' | 'comingSoon.postTitle'; phase: string }) {
  const { t } = useTranslation()
  return (
    <section className="mx-auto flex max-w-xl flex-col items-center px-4 py-24 text-center">
      <span className="grid size-14 place-items-center rounded-2xl bg-secondary text-secondary-foreground">
        <Hammer className="size-6" aria-hidden />
      </span>
      <h1 className="mt-6 text-3xl font-bold">{t(titleKey)}</h1>
      <p className="mt-3 text-muted-foreground">{t('comingSoon.text', { phase })}</p>
      <Link to="/" className={buttonVariants({ variant: 'outline', size: 'lg', className: 'mt-8' })}>
        {t('common.backHome')}
      </Link>
    </section>
  )
}
