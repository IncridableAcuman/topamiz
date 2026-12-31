import { create } from 'zustand'
import type { AuthResponse, Me } from './types'

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous'

type AuthState = {
  status: AuthStatus
  /** Kept in memory only — never in localStorage, so XSS cannot persist it. */
  accessToken: string | null
  user: Me | null
  /** When the user deliberately signed out (here or in another tab). */
  signedOutAt: number | null
  setSession: (r: AuthResponse) => void
  setUser: (u: Me) => void
  clear: () => void
  /** Deliberate sign-out: protected pages then send the user home, not to /login. */
  signOut: () => void
}

/** Protected pages left within this window after a sign-out go home instead of to /login. */
export const SIGN_OUT_GRACE_MS = 5000

export function isRecentSignOut(signedOutAt: number | null, now = Date.now()): boolean {
  return signedOutAt !== null && now - signedOutAt < SIGN_OUT_GRACE_MS
}

export const useAuthStore = create<AuthState>((set) => ({
  status: 'loading',
  accessToken: null,
  user: null,
  signedOutAt: null,
  setSession: (r) => set({ status: 'authenticated', accessToken: r.access_token, user: r.user, signedOutAt: null }),
  setUser: (user) => set({ user }),
  clear: () => set({ status: 'anonymous', accessToken: null, user: null }),
  signOut: () => set({ status: 'anonymous', accessToken: null, user: null, signedOutAt: Date.now() }),
}))
