import { Loader2 } from 'lucide-react'
import type { ReactNode } from 'react'
import { Navigate, useLocation, useSearchParams } from 'react-router'
import { safeNext } from './safe-next'
import { useAuthStore } from './store'

function FullPageSpinner() {
  return (
    <div className="grid min-h-[50vh] place-items-center" role="status" aria-label="Yuklanmoqda">
      <Loader2 className="size-6 animate-spin text-muted-foreground" aria-hidden />
    </div>
  )
}

export function RequireAuth({ children }: { children: ReactNode }) {
  const status = useAuthStore((s) => s.status)
  const location = useLocation()
  if (status === 'loading') return <FullPageSpinner />
  if (status === 'anonymous') {
    const next = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?next=${next}`} replace />
  }
  return children
}

export function GuestOnly({ children }: { children: ReactNode }) {
  const status = useAuthStore((s) => s.status)
  const [params] = useSearchParams()
  if (status === 'loading') return <FullPageSpinner />
  if (status === 'authenticated') return <Navigate to={safeNext(params.get('next'))} replace />
  return children
}
