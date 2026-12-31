import { MailWarning } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { NavLink, Outlet, useLocation } from 'react-router'
import { useAuthStore } from '@/features/auth/store'
import { UserAvatar } from '@/features/auth/user-avatar'
import { cn } from '@/lib/utils'
import { ResendButton } from '@/pages/auth/verify-email-page'

const TABS = [
  { to: '/account', label: 'account.tabProfile', end: true },
  { to: '/account/listings', label: 'listings.mine.tab', end: false },
  { to: '/account/matches', label: 'matching.pageTitle', end: false },
  { to: '/account/claims', label: 'claims.pageTitle', end: false },
  { to: '/account/payments', label: 'payments.pageTitle', end: false },
  { to: '/account/security', label: 'account.tabSecurity', end: false },
] as const

export function AccountLayout() {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)!
  const { pathname } = useLocation()
  return (
    <section className="mx-auto max-w-3xl px-4 py-8 sm:px-6 md:py-12">
      <header className="flex items-center gap-4">
        <UserAvatar user={user} className="size-14 text-lg" />
        <div className="min-w-0">
          <h1 className="truncate text-2xl font-bold">{user.full_name}</h1>
          <p className="truncate text-sm text-muted-foreground">{user.email}</p>
        </div>
      </header>

      {!user.email_verified && (
        <div className="mt-6 flex flex-col gap-3 rounded-xl border border-lost/30 bg-lost-soft/60 p-4 sm:flex-row sm:items-center">
          <MailWarning className="size-5 shrink-0 text-lost" aria-hidden />
          <p className="flex-1 text-sm">
            <span className="font-semibold">{t('account.unverifiedTitle')}</span>
            {t('account.unverifiedText')}
          </p>
          <ResendButton className="h-9 bg-card" />
        </div>
      )}

      <nav aria-label={t('account.sectionsLabel')} className="mt-8 flex gap-1 border-b border-border">
        {TABS.map((tab) => (
          <NavLink
            key={tab.to}
            to={tab.to}
            end={tab.end}
            className={({ isActive }) =>
              cn(
                '-mb-px border-b-2 px-4 py-2.5 text-sm font-medium transition-colors',
                isActive ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground',
              )
            }
          >
            {t(tab.label)}
          </NavLink>
        ))}
      </nav>
      <div className="pt-8">
        <div key={pathname} className="animate-in fade-in-0 slide-in-from-bottom-1 duration-300 ease-out">
          <Outlet />
        </div>
      </div>
    </section>
  )
}

export function SectionCard({ title, description, children }: { title: string; description?: string; children: React.ReactNode }) {
  return (
    <section className="rounded-2xl border border-border bg-card p-5 shadow-xs sm:p-6">
      <h2 className="text-lg font-semibold">{title}</h2>
      {description && <p className="mt-1 text-sm text-muted-foreground">{description}</p>}
      <div className="mt-5">{children}</div>
    </section>
  )
}
