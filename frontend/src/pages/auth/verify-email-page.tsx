import { CircleCheck, CircleX, Loader2 } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { StatusCard } from '@/components/auth/auth-layout'
import { Button, buttonVariants } from '@/components/ui/button'
import { useResendVerification, useVerifyEmail } from '@/features/auth/hooks'
import { useAuthStore } from '@/features/auth/store'
import { useUrlToken } from '@/features/auth/use-url-token'

export function VerifyEmailPage() {
  const { t } = useTranslation()
  const token = useUrlToken()
  const verify = useVerifyEmail()
  const started = useRef(false)
  const { status, user, setUser } = useAuthStore()

  useEffect(() => {
    // Tokens are single-use: guard against StrictMode's double effect.
    if (!token || started.current) return
    started.current = true
    verify.mutate(token, {
      onSuccess: () => {
        const u = useAuthStore.getState().user
        if (u) setUser({ ...u, email_verified: true })
      },
    })
  }, [token, verify, setUser])

  if (verify.isSuccess) {
    return (
      <StatusCard icon={<CircleCheck className="size-6" aria-hidden />} tone="success" title={t('verify.doneTitle')}>
        <p>
          {t('verify.donePrefix')}
          <span className="font-medium text-foreground">{verify.data.email}</span>
          {t('verify.doneText')}
        </p>
        <Link to={status === 'authenticated' ? '/account' : '/login'} className={buttonVariants({ size: 'lg', className: 'mt-8 h-11 px-6' })}>
          {status === 'authenticated' ? t('verify.toProfile') : t('common.login')}
        </Link>
      </StatusCard>
    )
  }

  if (!token || verify.isError) {
    return (
      <StatusCard icon={<CircleX className="size-6" aria-hidden />} tone="error" title={t('verify.invalidTitle')}>
        <p>{t('verify.invalidText')}</p>
        {status === 'authenticated' && user && !user.email_verified ? (
          <ResendButton />
        ) : (
          <Link to="/login" className={buttonVariants({ variant: 'outline', size: 'lg', className: 'mt-8 h-11 px-6' })}>
            {t('verify.loginAndResend')}
          </Link>
        )}
      </StatusCard>
    )
  }

  return (
    <StatusCard icon={<Loader2 className="size-6 animate-spin" aria-hidden />} title={t('verify.pendingTitle')}>
      <p role="status">{t('verify.pendingText')}</p>
    </StatusCard>
  )
}

export function ResendButton({ className = 'mt-8 h-11 px-6' }: { className?: string }) {
  const { t } = useTranslation()
  const resend = useResendVerification()
  if (resend.isSuccess) return <p className="mt-6 text-sm font-medium text-found" role="status">{t('verify.resent')}</p>
  return (
    <>
      <Button size="lg" variant="outline" className={className} disabled={resend.isPending} onClick={() => resend.mutate()}>
        {resend.isPending && <Loader2 className="animate-spin" aria-hidden />}
        {t('verify.resend')}
      </Button>
      {resend.isError && <p className="mt-3 text-sm text-destructive" role="alert">{resend.error.message}</p>}
    </>
  )
}
