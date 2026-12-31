import { Suspense, useEffect } from 'react'
import { Outlet, useLocation } from 'react-router'
import { AuthTransitionOverlay } from '@/components/auth/auth-transition'
import { PageLoader } from '@/components/brand-loader'
import { useLocaleSync } from '@/features/language/use-locale-sync'
import { useRealtime } from '@/features/realtime/use-realtime'
import { SiteFooter } from './site-footer'
import { SiteHeader } from './site-header'

function ScrollManager() {
  const { pathname, hash } = useLocation()
  useEffect(() => {
    if (hash) {
      document.getElementById(hash.slice(1))?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    } else {
      window.scrollTo(0, 0)
    }
  }, [pathname, hash])
  return null
}

export function RootLayout() {
  useLocaleSync()
  useRealtime()
  // Re-key per top-level section so each page glides in; sub-tabs (e.g.
  // /account/security) animate inside their own layout instead.
  const section = useLocation().pathname.split('/')[1] ?? ''
  return (
    <div className="flex min-h-dvh flex-col">
      <ScrollManager />
      <SiteHeader />
      <main id="main" className="flex-1">
        <div key={section} className="animate-in fade-in-0 slide-in-from-bottom-2 duration-500 ease-out">
          <Suspense fallback={<PageLoader />}>
            <Outlet />
          </Suspense>
        </div>
      </main>
      <SiteFooter />
      <AuthTransitionOverlay />
    </div>
  )
}
