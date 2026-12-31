import { zodResolver } from '@hookform/resolvers/zod'
import { Laptop, LogOut, Smartphone } from 'lucide-react'
import { useForm, useWatch } from 'react-hook-form'
import { toast } from 'sonner'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { PasswordInput, PasswordRules } from '@/components/forms/password-input'
import { SubmitButton } from '@/components/forms/submit-button'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useChangePassword, useRevokeOtherSessions, useRevokeSession, useSessions } from '@/features/auth/hooks'
import { type ChangePasswordValues, changePasswordSchema } from '@/features/auth/schemas'
import { applyServerErrors } from '@/lib/form-errors'
import { describeUserAgent } from '@/lib/user-agent'
import { SectionCard } from './account-layout'

export function SecurityPage() {
  return (
    <div className="space-y-6">
      <SectionCard title="Parolni o‘zgartirish" description="Parol o‘zgargach, boshqa barcha qurilmalardan chiqarilasiz.">
        <ChangePasswordForm />
      </SectionCard>
      <SectionCard title="Faol sessiyalar" description="Hisobingizga kirilgan qurilmalar. Tanimagan qurilmani darhol chiqaring.">
        <SessionsList />
      </SectionCard>
    </div>
  )
}

function ChangePasswordForm() {
  const change = useChangePassword()
  const { register, handleSubmit, setError, reset, control, formState: { errors } } = useForm<ChangePasswordValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: { current_password: '', new_password: '', confirm: '' },
  })
  const pw = useWatch({ control, name: 'new_password' })

  const onSubmit = handleSubmit(async ({ current_password, new_password }) => {
    try {
      await change.mutateAsync({ current_password, new_password })
      reset()
      toast.success('Parol o‘zgartirildi')
    } catch (err) {
      const msg = applyServerErrors(err, setError, ['current_password', 'new_password'])
      if (msg) toast.error(msg)
    }
  })

  return (
    <form onSubmit={onSubmit} noValidate className="space-y-4">
      <Field id="current_password" label="Joriy parol" error={errors.current_password?.message}>
        <PasswordInput id="current_password" autoComplete="current-password" className="h-11" aria-invalid={!!errors.current_password} aria-describedby={describedBy('current_password', errors.current_password?.message)} {...register('current_password')} />
      </Field>
      <Field id="new_password" label="Yangi parol" error={errors.new_password?.message}>
        <PasswordInput id="new_password" autoComplete="new-password" className="h-11" aria-invalid={!!errors.new_password} aria-describedby={describedBy('new_password', errors.new_password?.message)} {...register('new_password')} />
        <PasswordRules value={pw} />
      </Field>
      <Field id="confirm" label="Yangi parolni takrorlang" error={errors.confirm?.message}>
        <PasswordInput id="confirm" autoComplete="new-password" className="h-11" aria-invalid={!!errors.confirm} aria-describedby={describedBy('confirm', errors.confirm?.message)} {...register('confirm')} />
      </Field>
      <div className="flex justify-end">
        <SubmitButton pending={change.isPending} className="w-auto px-6">
          Parolni yangilash
        </SubmitButton>
      </div>
    </form>
  )
}

const dateFmt = new Intl.DateTimeFormat('uz-UZ', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

function SessionsList() {
  const { data, isPending, isError, refetch } = useSessions()
  const revoke = useRevokeSession()
  const revokeOthers = useRevokeOtherSessions()

  if (isPending) {
    return (
      <div className="space-y-3" aria-busy="true">
        <Skeleton className="h-14 w-full" />
        <Skeleton className="h-14 w-full" />
      </div>
    )
  }
  if (isError) {
    return (
      <p className="text-sm text-destructive">
        Sessiyalarni yuklab bo‘lmadi.{' '}
        <button className="font-medium underline" onClick={() => refetch()}>
          Qayta urinish
        </button>
      </p>
    )
  }

  const others = data.filter((s) => !s.current).length
  return (
    <div>
      <ul className="divide-y divide-border">
        {data.map((s) => {
          const ua = describeUserAgent(s.user_agent)
          const Icon = ua.mobile ? Smartphone : Laptop
          return (
            <li key={s.id} className="flex items-center gap-3 py-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-secondary text-secondary-foreground">
                <Icon className="size-5" aria-hidden />
              </span>
              <div className="min-w-0 flex-1">
                <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
                  {ua.browser}
                  {ua.os && <span className="text-muted-foreground">· {ua.os}</span>}
                  {s.current && <span className="rounded-full bg-found-soft px-2 py-0.5 text-[11px] font-semibold text-found">Shu qurilma</span>}
                </p>
                <p className="truncate text-xs text-muted-foreground">
                  {s.ip || 'IP noma’lum'} · oxirgi faollik {dateFmt.format(new Date(s.last_used_at))}
                </p>
              </div>
              {!s.current && (
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => revoke.mutate(s.id, { onSuccess: () => toast.success('Qurilma chiqarildi') })}
                  disabled={revoke.isPending}
                  aria-label={`${ua.browser} ${ua.os} sessiyasini yopish`}
                >
                  Chiqarish
                </Button>
              )}
            </li>
          )
        })}
      </ul>
      {others > 0 && (
        <Button
          variant="outline"
          size="lg"
          className="mt-4 h-10 text-destructive hover:text-destructive"
          disabled={revokeOthers.isPending}
          onClick={() => revokeOthers.mutate(undefined, { onSuccess: (r) => toast.success(`${r.revoked} ta qurilma chiqarildi`) })}
        >
          <LogOut aria-hidden /> Boshqa barcha qurilmalardan chiqish
        </Button>
      )}
    </div>
  )
}
