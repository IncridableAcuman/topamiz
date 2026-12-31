import { useEffect, useState } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router'

/**
 * Reads ?token= once and then removes it from the address bar so the
 * single-use secret does not linger in history, screenshots or Referer
 * headers. The initializer stays pure: React may discard and re-run it when
 * a lazy page suspends, so the URL is only rewritten after commit.
 */
export function useUrlToken(): string | null {
  const [params] = useSearchParams()
  const [token] = useState(() => params.get('token'))
  const navigate = useNavigate()
  const location = useLocation()

  useEffect(() => {
    if (!params.has('token')) return
    const next = new URLSearchParams(params)
    next.delete('token')
    const qs = next.toString()
    navigate({ pathname: location.pathname, search: qs ? `?${qs}` : '', hash: location.hash }, { replace: true })
  }, [params, navigate, location.pathname, location.hash])

  return token
}
