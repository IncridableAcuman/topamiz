import { create } from 'zustand'
import type { AuthResponse, Me } from './types'

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous'

type AuthState = {
  status: AuthStatus
  /** Kept in memory only — never in localStorage, so XSS cannot persist it. */
  accessToken: string | null
  user: Me | null
  setSession: (r: AuthResponse) => void
  setUser: (u: Me) => void
  clear: () => void
}

export const useAuthStore = create<AuthState>((set) => ({
  status: 'loading',
  accessToken: null,
  user: null,
  setSession: (r) => set({ status: 'authenticated', accessToken: r.access_token, user: r.user }),
  setUser: (user) => set({ user }),
  clear: () => set({ status: 'anonymous', accessToken: null, user: null }),
}))
