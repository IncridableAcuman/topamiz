import { LogOut, Menu, Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, NavLink } from 'react-router'
import { buttonVariants } from '@/components/ui/button'
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { useLogout } from '@/features/auth/hooks'
import { useAuthStore } from '@/features/auth/store'
import { UserAvatar } from '@/features/auth/user-avatar'
import { cn } from '@/lib/utils'
import { Logo } from './logo'
import { NAV_ITEMS } from './nav-items'
import { LanguageSegmented, LanguageSwitcher } from '@/features/language/language-switcher'
import { ThemeSegmented, ThemeToggle } from '@/features/theme/theme-toggle'
import { ChatButton } from './chat-button'
import { NotificationBell } from './notification-bell'
import { UserMenu } from './user-menu'

const navLinkClass = ({ isActive }: { isActive: boolean }) =>
  cn(
    'rounded-md px-3 py-2 text-sm font-medium transition-colors hover:text-foreground',
    isActive ? 'text-foreground' : 'text-muted-foreground',
  )

export function SiteHeader() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const { status, user } = useAuthStore()
  const logout = useLogout()

  return (
    <header className="sticky top-0 z-40 border-b border-border/70 bg-background/85 backdrop-blur supports-backdrop-filter:bg-background/70">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-3 focus:rounded-md focus:bg-primary focus:px-3 focus:py-2 focus:text-primary-foreground">
        {t('nav.skipToContent')}
      </a>
      <div className="mx-auto flex h-16 max-w-6xl items-center gap-4 px-4 sm:px-6">
        <Logo />

        <nav aria-label={t('nav.mainMenu')} className="ml-6 hidden items-center gap-1 md:flex">
          {NAV_ITEMS.map((item) => (
            <NavLink key={item.to} to={item.to} className={(s) => navLinkClass({ isActive: s.isActive && !item.to.includes('#') })} end>
              {t(item.key)}
            </NavLink>
          ))}
        </nav>

        <div className="ml-auto hidden items-center gap-2 md:flex">
          <LanguageSwitcher />
          <ThemeToggle />
          <Link to="/post" className={cn(buttonVariants({ size: 'lg' }), 'px-3.5')}>
            <Plus aria-hidden /> {t('nav.post')}
          </Link>
          {status === 'loading' ? (
            <Skeleton className="size-9 rounded-full" />
          ) : user ? (
            <>
              <ChatButton />
              <NotificationBell />
              <UserMenu user={user} />
            </>
          ) : (
            <Link to="/login" className={buttonVariants({ variant: 'outline', size: 'lg' })}>
              {t('common.login')}
            </Link>
          )}
        </div>

        {user && (
          <div className="ml-auto flex items-center gap-1 md:hidden">
            <ChatButton />
            <NotificationBell />
          </div>
        )}
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger className={cn(buttonVariants({ variant: 'ghost', size: 'icon-lg' }), !user && 'ml-auto', 'md:hidden')} aria-label={t('nav.openMenu')}>
            <Menu aria-hidden />
          </SheetTrigger>
          <SheetContent side="right" className="w-72">
            <SheetHeader>
              <SheetTitle className="sr-only">{t('nav.menu')}</SheetTitle>
              <Logo />
            </SheetHeader>
            <nav aria-label={t('nav.mobileMenu')} className="flex flex-col gap-1 px-4">
              {NAV_ITEMS.map((item) => (
                <NavLink key={item.to} to={item.to} className={(s) => navLinkClass({ isActive: s.isActive && !item.to.includes('#') })} onClick={() => setOpen(false)} end>
                  {t(item.key)}
                </NavLink>
              ))}
            </nav>
            <div className="mt-auto flex flex-col gap-2 p-4">
              <LanguageSegmented />
              <ThemeSegmented />
              {user && (
                <Link to="/account" onClick={() => setOpen(false)} className="mb-2 flex items-center gap-3 rounded-xl border border-border p-3">
                  <UserAvatar user={user} className="size-10" />
                  <span className="min-w-0">
                    <span className="block truncate text-sm font-semibold">{user.full_name}</span>
                    <span className="block truncate text-xs text-muted-foreground">{t('nav.profileAndSettings')}</span>
                  </span>
                </Link>
              )}
              <Link to="/post" onClick={() => setOpen(false)} className={buttonVariants({ size: 'lg' })}>
                <Plus aria-hidden /> {t('nav.post')}
              </Link>
              {user ? (
                <button
                  type="button"
                  onClick={() => {
                    setOpen(false)
                    logout.mutate()
                  }}
                  className={buttonVariants({ variant: 'outline', size: 'lg', className: 'text-destructive' })}
                >
                  <LogOut aria-hidden /> {t('common.logout')}
                </button>
              ) : (
                <Link to="/login" onClick={() => setOpen(false)} className={buttonVariants({ variant: 'outline', size: 'lg' })}>
                  {t('common.login')}
                </Link>
              )}
            </div>
          </SheetContent>
        </Sheet>
      </div>
    </header>
  )
}
