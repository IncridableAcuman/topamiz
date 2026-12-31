import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircle, CircleCheck, CircleX } from 'lucide-react'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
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
      <StatusCard icon={<CircleX className="size-6" aria-hidden />} tone="error" title="Havola yaroqsiz">
        <p>Havola noto‘g‘ri, allaqachon ishlatilgan yoki muddati tugagan (1 soat).</p>
        <Link to="/forgot-password" className={buttonVariants({ size: 'lg', className: 'mt-8 h-11 px-6' })}>
          Yangi havola so‘rash
        </Link>
      </StatusCard>
    )
  }

  if (reset.isSuccess) {
    return (
      <StatusCard icon={<CircleCheck className="size-6" aria-hidden />} tone="success" title="Parol yangilandi">
        <p>Xavfsizlik uchun barcha qurilmalardan chiqarildingiz. Yangi parol bilan kiring.</p>
        <Link to="/login" className={buttonVariants({ size: 'lg', className: 'mt-8 h-11 px-6' })}>
          Kirish
        </Link>
      </StatusCard>
    )
  }

  return (
    <AuthLayout title="Yangi parol o‘rnating" subtitle="Yangi parol o‘rnatilgach, barcha qurilmalardagi sessiyalar yopiladi.">
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {formError && (
          <Alert variant="destructive">
            <AlertCircle aria-hidden />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        )}
        <Field id="password" label="Yangi parol" error={errors.password?.message}>
          <PasswordInput id="password" autoComplete="new-password" autoFocus className="h-11" aria-invalid={!!errors.password} aria-describedby={describedBy('password', errors.password?.message)} {...register('password')} />
          <PasswordRules value={pw} />
        </Field>
        <Field id="confirm" label="Parolni takrorlang" error={errors.confirm?.message}>
          <PasswordInput id="confirm" autoComplete="new-password" className="h-11" aria-invalid={!!errors.confirm} aria-describedby={describedBy('confirm', errors.confirm?.message)} {...register('confirm')} />
        </Field>
        <SubmitButton pending={reset.isPending}>Parolni saqlash</SubmitButton>
      </form>
    </AuthLayout>
  )
}
