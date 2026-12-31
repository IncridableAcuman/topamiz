import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Navigate, useLocation, useSearchParams } from 'react-router'
import { PageLoader } from '@/components/brand-loader'
import { safeNext } from './safe-next'
import { isRecentSignOut, useAuthStore } from './store'
import { useAuthTransition } from './transition'

export function RequireAuth({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const status = useAuthStore((s) => s.status)
  const leaving = useAuthTransition((s) => s.kind === 'logout')
  const signedOutAt = useAuthStore((s) => s.signedOutAt)
  const location = useLocation()
  if (status === 'loading') return <PageLoader label={t('loader.checkingSession')} />
  // A deliberate sign-out heads home; never bounce through /login. (React may
  // keep this page mounted for a moment while the router moves to "/".)
  if (status === 'anonymous' && (leaving || isRecentSignOut(signedOutAt))) {
    return <Navigate to="/" replace />
  }
  if (status === 'anonymous') {
    const next = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?next=${next}`} replace />
  }
  return children
}

export function GuestOnly({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const status = useAuthStore((s) => s.status)
  const [params] = useSearchParams()
  if (status === 'loading') return <PageLoader label={t('loader.checkingSession')} />
  if (status === 'authenticated') return <Navigate to={safeNext(params.get('next'))} replace />
  return children
}

/** Moderators and admins only; others see a 403 message (the API enforces it too). */
export function RequireStaff({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)
  if (user && user.role !== 'moderator' && user.role !== 'admin') {
    return (
      <section className="mx-auto max-w-xl px-4 py-20 text-center sm:px-6">
        <p className="text-lg font-semibold">{t('staff.forbidden')}</p>
      </section>
    )
  }
  return <RequireAuth>{children}</RequireAuth>
}
