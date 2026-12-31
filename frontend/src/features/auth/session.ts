import { toast } from 'sonner'
import i18n from '@/i18n'
import { ApiError, configureAuth } from '@/lib/api'
import { authApi } from './api'
import { useAuthStore } from './store'
import { useAuthTransition } from './transition'

let inflight: Promise<string | null> | null = null

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

/**
 * Exchanges the HttpOnly refresh cookie for a new access token. Concurrent
 * callers share one request, because each refresh token works only once.
 */
export function refreshSession(): Promise<string | null> {
  inflight ??= doRefresh().finally(() => {
    inflight = null
  })
  return inflight
}

async function doRefresh(attempt = 0): Promise<string | null> {
  try {
    const res = await authApi.refresh()
    useAuthStore.getState().setSession(res)
    return res.access_token
  } catch (err) {
    // Another tab rotated the cookie a moment ago; the browser now holds the new one.
    if (err instanceof ApiError && err.code === 'refresh_in_progress' && attempt < 3) {
      await sleep(250 * (attempt + 1))
      return doRefresh(attempt + 1)
    }
    if (err instanceof ApiError && err.status === 0) {
      // Network problem: don't sign the user out, just report failure.
      if (useAuthStore.getState().status === 'loading') useAuthStore.getState().clear()
      return null
    }
    useAuthStore.getState().clear()
    return null
  }
}

const channel = typeof BroadcastChannel !== 'undefined' ? new BroadcastChannel('topamiz-auth') : null

/** Tells other open tabs that this user signed out. */
export function broadcastLogout() {
  channel?.postMessage('logout')
}

let installed = false

/** Wires the API client to the auth store and restores the session on load. */
export function initAuth() {
  if (installed) return
  installed = true
  configureAuth({
    getToken: () => useAuthStore.getState().accessToken,
    refresh: refreshSession,
    onExpired: () => {
      if (useAuthStore.getState().status === 'authenticated') {
        toast.error(i18n.t('errors.sessionExpired'))
      }
      useAuthStore.getState().clear()
    },
  })
  channel?.addEventListener('message', (e) => {
    if (e.data === 'logout') useAuthStore.getState().signOut()
  })
  void refreshSession()
}

/** Test helper. */
export function resetAuthForTests() {
  installed = false
  inflight = null
  configureAuth(null)
  useAuthStore.setState({ status: 'loading', accessToken: null, user: null, signedOutAt: null })
  useAuthTransition.setState({ kind: null, phase: 'working', name: null, email: null })
}
