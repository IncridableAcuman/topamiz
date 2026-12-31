import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircle, CircleCheck, CircleX } from 'lucide-react'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { AuthLayout, StatusCard } from '@/components/auth/auth-layout'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { PasswordInput, PasswordRules } from '@/components/forms/password-input'
import { SubmitButton } from '@/components/forms/submit-button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { buttonVariants } from '@/components/ui/button'
import { useResetPassword } from '@/features/auth/hooks'
import { type ResetValues, resetSchema } from '@/features/auth/schemas'
import { useAuthStore } from '@/features/auth/store'
import { useUrlToken } from '@/features/auth/use-url-token'
import { ApiError } from '@/lib/api'
import { applyServerErrors } from '@/lib/form-errors'

export function ResetPasswordPage() {
  const { t } = useTranslation()
  const token = useUrlToken()
  const reset = useResetPassword()
  const clear = useAuthStore((s) => s.clear)
  const [formError, setFormError] = useState<string | null>(null)
  const [invalidToken, setInvalidToken] = useState(!token)
  const { register, handleSubmit, setError, control, formState: { errors } } = useForm<ResetValues>({
    resolver: zodResolver(resetSchema),
    defaultValues: { password: '', confirm: '' },
  })
  const pw = useWatch({ control, name: 'password' })

  const onSubmit = handleSubmit(async ({ password }) => {
    setFormError(null)
    try {
      await reset.mutateAsync({ token: token!, password })
      clear() // every session was revoked server-side
    } catch (err) {
      if (err instanceof ApiError && err.code === 'invalid_token') setInvalidToken(true)
      else setFormError(applyServerErrors(err, setError, ['password']))
    }
  })

  if (invalidToken) {
    return (
      <StatusCard icon={<CircleX className="size-6" aria-hidden />} tone="error" title={t('reset.invalidTitle')}>
        <p>{t('reset.invalidText')}</p>
        <Link to="/forgot-password" className={buttonVariants({ size: 'lg', className: 'mt-8 h-11 px-6' })}>
          {t('reset.requestNew')}
        </Link>
      </StatusCard>
    )
  }

  if (reset.isSuccess) {
    return (
      <StatusCard icon={<CircleCheck className="size-6" aria-hidden />} tone="success" title={t('reset.doneTitle')}>
        <p>{t('reset.doneText')}</p>
        <Link to="/login" className={buttonVariants({ size: 'lg', className: 'mt-8 h-11 px-6' })}>
          {t('common.login')}
        </Link>
      </StatusCard>
    )
  }

  return (
    <AuthLayout title={t('reset.title')} subtitle={t('reset.subtitle')}>
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {formError && (
          <Alert variant="destructive">
            <AlertCircle aria-hidden />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        )}
        <Field id="password" label={t('reset.newPassword')} error={errors.password?.message}>
          <PasswordInput id="password" autoComplete="new-password" autoFocus className="h-11" aria-invalid={!!errors.password} aria-describedby={describedBy('password', errors.password?.message)} {...register('password')} />
          <PasswordRules value={pw} />
        </Field>
        <Field id="confirm" label={t('reset.confirm')} error={errors.confirm?.message}>
          <PasswordInput id="confirm" autoComplete="new-password" className="h-11" aria-invalid={!!errors.confirm} aria-describedby={describedBy('confirm', errors.confirm?.message)} {...register('confirm')} />
        </Field>
        <SubmitButton pending={reset.isPending}>{t('reset.submit')}</SubmitButton>
      </form>
    </AuthLayout>
  )
}
