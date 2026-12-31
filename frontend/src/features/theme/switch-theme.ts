import { flushSync } from 'react-dom'

export type ThemeChoice = 'light' | 'dark' | 'system'

let lastPointer: { x: number; y: number } | null = null
if (typeof window !== 'undefined') {
  window.addEventListener('pointerdown', (e) => (lastPointer = { x: e.clientX, y: e.clientY }), { capture: true, passive: true })
}

/**
 * Changes the theme with a circular reveal from where the user clicked
 * (View Transitions API); falls back to an instant switch.
 */
export function switchTheme(next: ThemeChoice, setTheme: (t: string) => void, e?: { clientX: number; clientY: number }) {
  const doc = document as Document & { startViewTransition?: (cb: () => void) => { ready: Promise<void> } }
  const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  if (!doc.startViewTransition || reduce) {
    setTheme(next)
    return
  }
  const x = e?.clientX ?? lastPointer?.x ?? window.innerWidth - 40
  const y = e?.clientY ?? lastPointer?.y ?? 32
  const r = Math.hypot(Math.max(x, window.innerWidth - x), Math.max(y, window.innerHeight - y))
  const vt = doc.startViewTransition(() => flushSync(() => setTheme(next)))
  vt.ready
    .then(() => {
      document.documentElement.animate(
        { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${r}px at ${x}px ${y}px)`] },
        { duration: 550, easing: 'cubic-bezier(0.4, 0, 0.2, 1)', pseudoElement: '::view-transition-new(root)' },
      )
    })
    .catch(() => {})
}
