import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircle, MailCheck } from 'lucide-react'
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
import { Input } from '@/components/ui/input'
import { useRegister } from '@/features/auth/hooks'
import { type RegisterValues, registerSchema } from '@/features/auth/schemas'
import { translateMessage } from '@/i18n'
import { applyServerErrors } from '@/lib/form-errors'

export function RegisterPage() {
  const { t } = useTranslation()
  const reg = useRegister()
  const [formError, setFormError] = useState<string | null>(null)
  // Bumped on every failure so the alert shakes again.
  const [attempt, setAttempt] = useState(0)
  const [sentTo, setSentTo] = useState<string | null>(null)
  const { register, handleSubmit, setError, control, formState: { errors } } = useForm<RegisterValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: { full_name: '', email: '', password: '', confirm: '', terms: false },
  })
  const pw = useWatch({ control, name: 'password' })

  const onSubmit = handleSubmit(async ({ full_name, email, password }) => {
    setFormError(null)
    try {
      const res = await reg.mutateAsync({ full_name: full_name.trim(), email: email.trim(), password })
      // New account: signed in, GuestOnly moves on under the welcome overlay.
      if (!('access_token' in res)) setSentTo(email.trim())
    } catch (err) {
      setFormError(applyServerErrors(err, setError, ['full_name', 'email', 'password']))
      setAttempt((n) => n + 1)
    }
  })

  if (sentTo) {
    return (
      <StatusCard icon={<MailCheck className="size-6" aria-hidden />} tone="success" title={t('register.checkInbox')}>
        <p>
          {t('register.sentPrefix')}
          <span className="font-medium text-foreground">{sentTo}</span>
          {t('register.sentNext')}
        </p>
        <p className="mt-3 text-sm">{t('register.existsHint')}</p>
        <Link to="/login" className={buttonVariants({ size: 'lg', className: 'mt-8 h-11 px-6' })}>
          {t('common.goToLogin')}
        </Link>
      </StatusCard>
    )
  }

  return (
    <AuthLayout
      title={t('register.title')}
      subtitle={t('register.subtitle')}
      footer={
        <>
          {t('register.haveAccount')}{' '}
          <Link to="/login" className="font-medium text-primary hover:underline">
            {t('common.login')}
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
        <Field id="full_name" label={t('common.fullName')} error={errors.full_name?.message}>
          <Input id="full_name" autoComplete="name" autoFocus className="h-11" aria-invalid={!!errors.full_name} aria-describedby={describedBy('full_name', errors.full_name?.message)} {...register('full_name')} />
        </Field>
        <Field id="email" label={t('common.email')} error={errors.email?.message}>
          <Input id="email" type="email" autoComplete="email" inputMode="email" className="h-11" aria-invalid={!!errors.email} aria-describedby={describedBy('email', errors.email?.message)} {...register('email')} />
        </Field>
        <Field id="password" label={t('common.password')} error={errors.password?.message}>
          <PasswordInput id="password" autoComplete="new-password" className="h-11" aria-invalid={!!errors.password} aria-describedby={describedBy('password', errors.password?.message)} {...register('password')} />
          <PasswordRules value={pw} />
        </Field>
        <Field id="confirm" label={t('register.confirm')} error={errors.confirm?.message}>
          <PasswordInput id="confirm" autoComplete="new-password" className="h-11" aria-invalid={!!errors.confirm} aria-describedby={describedBy('confirm', errors.confirm?.message)} {...register('confirm')} />
        </Field>
        <div>
          <label className="flex items-start gap-2.5 text-sm">
            <input type="checkbox" className="mt-0.5 size-4 accent-[var(--primary)]" aria-invalid={!!errors.terms} {...register('terms')} />
            <span className="text-muted-foreground">
              {t('register.termsPrefix')}
              <Link to="/terms" className="font-medium text-foreground underline-offset-4 hover:underline">{t('register.termsLink')}</Link>
              {t('register.termsAnd')}
              <Link to="/privacy" className="font-medium text-foreground underline-offset-4 hover:underline">{t('register.privacyLink')}</Link>
              {t('register.termsSuffix')}
            </span>
          </label>
          {errors.terms && <p className="mt-1.5 text-[13px] text-destructive" role="alert">{translateMessage(errors.terms.message)}</p>}
        </div>
        <SubmitButton pending={reg.isPending} pendingText={t('register.pending')}>{t('register.submit')}</SubmitButton>
      </form>
    </AuthLayout>
  )
}
