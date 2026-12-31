import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { ApiStatus } from './api-status'
import { Logo } from './logo'

const YEAR = new Date().getFullYear()

const COLUMNS = [
  {
    title: 'footer.platform',
    links: [
      { to: '/lost', key: 'footer.lostItems' },
      { to: '/found', key: 'footer.foundItems' },
      { to: '/post', key: 'footer.post' },
    ],
  },
  {
    title: 'footer.help',
    links: [
      { to: '/#how-it-works', key: 'footer.howItWorks' },
      { to: '/safety', key: 'footer.safety' },
      { to: '/contact', key: 'footer.contact' },
    ],
  },
  {
    title: 'footer.legal',
    links: [
      { to: '/terms', key: 'footer.terms' },
      { to: '/privacy', key: 'footer.privacy' },
    ],
  },
] as const

export function SiteFooter() {
  const { t } = useTranslation()
  return (
    <footer className="border-t border-border bg-muted/40">
      <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 sm:px-6 md:grid-cols-[1.4fr_repeat(3,1fr)]">
        <div className="space-y-3">
          <Logo />
          <p className="max-w-xs text-sm text-muted-foreground">{t('footer.about')}</p>
        </div>
        {COLUMNS.map((col) => (
          <div key={col.title}>
            <h2 className="text-sm font-semibold">{t(col.title)}</h2>
            <ul className="mt-3 space-y-2">
              {col.links.map((l) => (
                <li key={l.to}>
                  <Link to={l.to} className="text-sm text-muted-foreground transition-colors hover:text-foreground">
                    {t(l.key)}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
      <div className="border-t border-border">
        <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-2 px-4 py-5 text-xs text-muted-foreground sm:flex-row sm:items-center sm:px-6">
          <span>{t('footer.copyright', { year: YEAR })}</span>
          <ApiStatus />
        </div>
      </div>
    </footer>
  )
}
