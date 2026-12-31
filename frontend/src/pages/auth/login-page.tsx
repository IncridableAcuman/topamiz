import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircle } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { AuthLayout } from '@/components/auth/auth-layout'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { PasswordInput } from '@/components/forms/password-input'
import { SubmitButton } from '@/components/forms/submit-button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Input } from '@/components/ui/input'
import { useLogin } from '@/features/auth/hooks'
import { type LoginValues, loginSchema } from '@/features/auth/schemas'
import { applyServerErrors } from '@/lib/form-errors'

export function LoginPage() {
  const { t } = useTranslation()
  const [params] = useSearchParams()
  const login = useLogin()
  const [formError, setFormError] = useState<string | null>(null)
  // Bumped on every failure so the alert shakes again.
  const [attempt, setAttempt] = useState(0)
  const { register, handleSubmit, setError, formState: { errors } } = useForm<LoginValues>({ resolver: zodResolver(loginSchema) })

  // GuestOnly redirects to ?next= once the session is set.
  const onSubmit = handleSubmit(async (values) => {
    setFormError(null)
    try {
      await login.mutateAsync(values)
    } catch (err) {
      setFormError(applyServerErrors(err, setError, ['email', 'password']))
      setAttempt((n) => n + 1)
    }
  })

  return (
    <AuthLayout
      title={t('login.title')}
      subtitle={t('login.subtitle')}
      footer={
        <>
          {t('login.noAccount')}{' '}
          <Link to={`/register${params.get('next') ? `?next=${encodeURIComponent(params.get('next')!)}` : ''}`} className="font-medium text-primary hover:underline">
            {t('login.register')}
          </Link>
        </>
      }
    >
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {formError && (
          <Alert key={attempt} variant="destructive" className="animate-shake">
            <AlertCircle aria-hidden />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        )}
        <Field id="email" label={t('common.email')} error={errors.email?.message}>
          <Input id="email" type="email" autoComplete="email" inputMode="email" autoFocus className="h-11" aria-invalid={!!errors.email} aria-describedby={describedBy('email', errors.email?.message)} {...register('email')} />
        </Field>
        <Field
          id="password"
          label={t('common.password')}
          error={errors.password?.message}
          action={
            <Link to="/forgot-password" className="text-[13px] font-medium text-primary hover:underline">
              {t('login.forgot')}
            </Link>
          }
        >
          <PasswordInput id="password" autoComplete="current-password" className="h-11" aria-invalid={!!errors.password} aria-describedby={describedBy('password', errors.password?.message)} {...register('password')} />
        </Field>
        <SubmitButton pending={login.isPending} pendingText={t('login.pending')}>
          {t('common.login')}
        </SubmitButton>
      </form>
    </AuthLayout>
  )
}
