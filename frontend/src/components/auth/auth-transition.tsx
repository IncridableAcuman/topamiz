import { LogOut } from 'lucide-react'
import type { TFunction } from 'i18next'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useAuthTransition } from '@/features/auth/transition'
import { TIME_SCALE } from '@/lib/timing'
import { cn } from '@/lib/utils'

/** How long the "done" card stays up before it fades away (ms). */
const HOLD = { login: 1500, register: 2300, logout: 1300 } as const
const EXIT_MS = 320

export function AuthTransitionOverlay() {
  const { t } = useTranslation()
  const { kind, phase, name, email, seq, hide } = useAuthTransition()
  const [leaving, setLeaving] = useState<number | null>(null)

  useEffect(() => {
    if (!kind || phase !== 'done') return
    const t1 = setTimeout(() => setLeaving(seq), HOLD[kind] * TIME_SCALE)
    const t2 = setTimeout(hide, (HOLD[kind] + EXIT_MS) * TIME_SCALE)
    return () => {
      clearTimeout(t1)
      clearTimeout(t2)
    }
  }, [kind, phase, seq, hide])

  if (!kind) return null
  const exiting = leaving === seq
  const text = copy(t, kind, phase, name, email)

  return (
    <div
      className={cn(
        'fixed inset-0 z-[70] grid place-items-center bg-background/75 px-4 backdrop-blur-md',
        exiting ? 'animate-out fill-mode-forwards fade-out-0 duration-300' : 'animate-in fade-in-0 duration-300',
      )}
      data-testid="auth-transition"
    >
      <div
        role="status"
        aria-live="polite"
        className={cn(
          'relative w-full max-w-sm overflow-hidden rounded-3xl border border-border bg-card px-8 pb-9 pt-10 text-center shadow-2xl shadow-primary/10',
          exiting ? 'animate-out fill-mode-forwards zoom-out-95 duration-300' : 'animate-in zoom-in-90 slide-in-from-bottom-3 duration-500 ease-out',
        )}
      >
        <div className="mx-auto grid size-20 place-items-center">
          {phase === 'working' ? <Spinner /> : kind === 'logout' ? <Farewell /> : <Check />}
        </div>
        <p key={`${phase}-t`} className="mt-6 animate-in text-xl font-bold tracking-tight fill-mode-both fade-in slide-in-from-bottom-2 delay-150 duration-500">
          {text.title}
        </p>
        <p key={`${phase}-s`} className="mt-2 animate-in text-sm text-muted-foreground fill-mode-both fade-in slide-in-from-bottom-2 delay-300 duration-500">
          {text.sub}
        </p>
        {phase === 'done' && (
          <span
            key={seq}
            className="absolute inset-x-0 bottom-0 h-1 origin-left animate-progress bg-primary/70"
            style={{ animationDuration: `${HOLD[kind] * TIME_SCALE}ms` }}
            aria-hidden
          />
        )}
      </div>
    </div>
  )
}

function copy(t: TFunction, kind: 'login' | 'register' | 'logout', phase: 'working' | 'done', name: string | null, email: string | null) {
  if (kind === 'logout') {
    return phase === 'working'
      ? { title: t('transition.logoutWorkingTitle'), sub: t('transition.logoutWorkingSub') }
      : { title: t('transition.logoutDoneTitle'), sub: t('transition.logoutDoneSub') }
  }
  if (kind === 'register') {
    return {
      title: t('transition.registerTitle'),
      sub: email ? (name ? t('transition.registerSubNamed', { name, email }) : t('transition.registerSub', { email })) : t('transition.welcome'),
    }
  }
  return { title: name ? t('transition.welcomeNamed', { name }) : t('transition.welcome'), sub: t('transition.loginSub') }
}

function Check() {
  return (
    <span className="relative grid size-20 animate-pop place-items-center rounded-full bg-found-soft text-found">
      <span className="absolute inset-0 animate-ring rounded-full bg-found/20 [animation-iteration-count:2]" aria-hidden />
      <svg viewBox="0 0 52 52" className="relative size-14" fill="none" stroke="currentColor" strokeWidth={3.5} strokeLinecap="round" strokeLinejoin="round" aria-hidden>
        <circle cx="26" cy="26" r="23" className="animate-draw [stroke-dasharray:145] [stroke-dashoffset:145]" />
        <path d="M15.5 27.5l7 7 14-15" className="animate-draw [animation-delay:0.4s] [stroke-dasharray:34] [stroke-dashoffset:34]" />
      </svg>
    </span>
  )
}

function Farewell() {
  return (
    <span className="grid size-20 animate-pop place-items-center rounded-full bg-primary/10 text-primary">
      <LogOut className="size-9 animate-in slide-in-from-left-3 duration-700" aria-hidden />
    </span>
  )
}

function Spinner() {
  return (
    <span className="relative grid size-20 place-items-center" aria-hidden>
      <span className="absolute inset-0 rounded-full border-4 border-primary/15" />
      <span className="absolute inset-0 animate-spin rounded-full border-4 border-transparent border-t-primary [animation-duration:0.8s]" />
      <span className="absolute inset-3 animate-spin rounded-full border-4 border-transparent border-b-primary/60 [animation-direction:reverse] [animation-duration:1.2s]" />
    </span>
  )
}
