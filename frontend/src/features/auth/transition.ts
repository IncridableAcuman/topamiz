import { create } from 'zustand'

export type TransitionKind = 'login' | 'register' | 'logout'

type TransitionState = {
  kind: TransitionKind | null
  phase: 'working' | 'done'
  name: string | null
  email: string | null
  /** Bumped on every change so timers restart. */
  seq: number
  begin: (kind: TransitionKind) => void
  finish: (kind: TransitionKind, who?: { full_name: string; email: string }) => void
  hide: () => void
}

/**
 * Drives the full-screen overlay that tells the user what just happened
 * ("Xush kelibsiz, Ali!", "Tizimdan chiqdingiz") while the page changes
 * underneath it.
 */
export const useAuthTransition = create<TransitionState>((set) => ({
  kind: null,
  phase: 'working',
  name: null,
  email: null,
  seq: 0,
  begin: (kind) => set((s) => ({ kind, phase: 'working', name: null, email: null, seq: s.seq + 1 })),
  finish: (kind, who) =>
    set((s) => ({ kind, phase: 'done', name: who ? firstName(who.full_name) : s.name, email: who?.email ?? s.email, seq: s.seq + 1 })),
  hide: () => set((s) => ({ kind: null, seq: s.seq + 1 })),
}))

function firstName(full: string) {
  return full.trim().split(/\s+/)[0] ?? full
}
