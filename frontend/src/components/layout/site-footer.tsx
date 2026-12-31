import { Link } from 'react-router'
import { ApiStatus } from './api-status'
import { Logo } from './logo'

const YEAR = new Date().getFullYear()

const COLUMNS = [
  {
    title: 'Platforma',
    links: [
      { to: '/lost', label: "Yo'qolgan buyumlar" },
      { to: '/found', label: 'Topilgan buyumlar' },
      { to: '/post', label: "E'lon berish" },
    ],
  },
  {
    title: 'Yordam',
    links: [
      { to: '/#how-it-works', label: 'Qanday ishlaydi' },
      { to: '/safety', label: 'Xavfsizlik qoidalari' },
      { to: '/contact', label: "Bog'lanish" },
    ],
  },
  {
    title: 'Huquqiy',
    links: [
      { to: '/terms', label: 'Foydalanish shartlari' },
      { to: '/privacy', label: 'Maxfiylik siyosati' },
    ],
  },
]

export function SiteFooter() {
  return (
    <footer className="border-t border-border bg-muted/40">
      <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 sm:px-6 md:grid-cols-[1.4fr_repeat(3,1fr)]">
        <div className="space-y-3">
          <Logo />
          <p className="max-w-xs text-sm text-muted-foreground">
            Yo'qolgan buyumlarni egasiga xavfsiz qaytarish platformasi. Telefon raqamingiz hech qachon ommaga ko'rsatilmaydi.
          </p>
        </div>
        {COLUMNS.map((col) => (
          <div key={col.title}>
            <h2 className="text-sm font-semibold">{col.title}</h2>
            <ul className="mt-3 space-y-2">
              {col.links.map((l) => (
                <li key={l.to}>
                  <Link to={l.to} className="text-sm text-muted-foreground transition-colors hover:text-foreground">
                    {l.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
      <div className="border-t border-border">
        <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-2 px-4 py-5 text-xs text-muted-foreground sm:flex-row sm:items-center sm:px-6">
          <span>© {YEAR} TOPAMIZ. O'zbekiston.</span>
          <ApiStatus />
        </div>
      </div>
    </footer>
  )
}
