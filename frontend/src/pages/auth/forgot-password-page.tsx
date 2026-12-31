import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircle, MailCheck } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { AuthLayout, StatusCard } from '@/components/auth/auth-layout'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { SubmitButton } from '@/components/forms/submit-button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { buttonVariants } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useForgotPassword } from '@/features/auth/hooks'
import { type ForgotValues, forgotSchema } from '@/features/auth/schemas'
import { applyServerErrors } from '@/lib/form-errors'

export function ForgotPasswordPage() {
  const { t } = useTranslation()
  const forgot = useForgotPassword()
  const [formError, setFormError] = useState<string | null>(null)
  const { register, handleSubmit, setError, getValues, formState: { errors } } = useForm<ForgotValues>({ resolver: zodResolver(forgotSchema) })

  const onSubmit = handleSubmit(async ({ email }) => {
    setFormError(null)
    try {
      await forgot.mutateAsync(email.trim())
    } catch (err) {
      setFormError(applyServerErrors(err, setError, ['email']))
    }
  })

  if (forgot.isSuccess) {
    return (
      <StatusCard icon={<MailCheck className="size-6" aria-hidden />} tone="success" title={t('forgot.checkInbox')}>
        <p>
          {t('forgot.sentPrefix')}
          <span className="font-medium text-foreground">{getValues('email')}</span>
          {t('forgot.sentSuffix')}
        </p>
        <Link to="/login" className={buttonVariants({ variant: 'outline', size: 'lg', className: 'mt-8 h-11 px-6' })}>
          {t('common.backToLogin')}
        </Link>
      </StatusCard>
    )
  }

  return (
    <AuthLayout
      title={t('forgot.title')}
      subtitle={t('forgot.subtitle')}
      footer={<Link to="/login" className="font-medium text-primary hover:underline">{t('common.backToLogin')}</Link>}
    >
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {formError && (
          <Alert variant="destructive">
            <AlertCircle aria-hidden />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        )}
        <Field id="email" label={t('common.email')} error={errors.email?.message}>
          <Input id="email" type="email" autoComplete="email" inputMode="email" autoFocus className="h-11" aria-invalid={!!errors.email} aria-describedby={describedBy('email', errors.email?.message)} {...register('email')} />
        </Field>
        <SubmitButton pending={forgot.isPending}>{t('forgot.submit')}</SubmitButton>
      </form>
    </AuthLayout>
  )
}
