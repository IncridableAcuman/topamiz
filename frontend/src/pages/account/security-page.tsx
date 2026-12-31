import { zodResolver } from '@hookform/resolvers/zod'
import { Laptop, LogOut, Smartphone, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { PasswordInput, PasswordRules } from '@/components/forms/password-input'
import { SubmitButton } from '@/components/forms/submit-button'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useChangePassword, useDeleteAccount, useRevokeOtherSessions, useRevokeSession, useSessions } from '@/features/auth/hooks'
import { type ChangePasswordValues, changePasswordSchema } from '@/features/auth/schemas'
import { ApiError } from '@/lib/api'
import { applyServerErrors } from '@/lib/form-errors'
import { formatDateTime } from '@/lib/format'
import { describeUserAgent } from '@/lib/user-agent'
import { SectionCard } from './account-layout'

export function SecurityPage() {
  const { t } = useTranslation()
  return (
    <div className="space-y-6">
      <SectionCard title={t('security.changeTitle')} description={t('security.changeDesc')}>
        <ChangePasswordForm />
      </SectionCard>
      <SectionCard title={t('security.sessionsTitle')} description={t('security.sessionsDesc')}>
        <SessionsList />
      </SectionCard>
      <SectionCard title={t('security.deleteTitle')} description={t('security.deleteDesc')}>
        <DeleteAccount />
      </SectionCard>
    </div>
  )
}

function ChangePasswordForm() {
  const { t } = useTranslation()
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
      toast.success(t('security.changed'))
    } catch (err) {
      const msg = applyServerErrors(err, setError, ['current_password', 'new_password'])
      if (msg) toast.error(msg)
    }
  })

  return (
    <form onSubmit={onSubmit} noValidate className="space-y-4">
      <Field id="current_password" label={t('security.current')} error={errors.current_password?.message}>
        <PasswordInput id="current_password" autoComplete="current-password" className="h-11" aria-invalid={!!errors.current_password} aria-describedby={describedBy('current_password', errors.current_password?.message)} {...register('current_password')} />
      </Field>
      <Field id="new_password" label={t('security.newPassword')} error={errors.new_password?.message}>
        <PasswordInput id="new_password" autoComplete="new-password" className="h-11" aria-invalid={!!errors.new_password} aria-describedby={describedBy('new_password', errors.new_password?.message)} {...register('new_password')} />
        <PasswordRules value={pw} />
      </Field>
      <Field id="confirm" label={t('security.confirm')} error={errors.confirm?.message}>
        <PasswordInput id="confirm" autoComplete="new-password" className="h-11" aria-invalid={!!errors.confirm} aria-describedby={describedBy('confirm', errors.confirm?.message)} {...register('confirm')} />
      </Field>
      <div className="flex justify-end">
        <SubmitButton pending={change.isPending} className="w-auto px-6">
          {t('security.submit')}
        </SubmitButton>
      </div>
    </form>
  )
}

function SessionsList() {
  const { t, i18n } = useTranslation()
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
        {t('security.loadFailed')}{' '}
        <button className="font-medium underline" onClick={() => refetch()}>
          {t('common.retry')}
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
                  {s.current && <span className="rounded-full bg-found-soft px-2 py-0.5 text-[11px] font-semibold text-found">{t('security.thisDevice')}</span>}
                </p>
                <p className="truncate text-xs text-muted-foreground">
                  {s.ip || t('security.ipUnknown')} · {t('security.lastActive', { date: formatDateTime(new Date(s.last_used_at), i18n.resolvedLanguage as 'uz' | 'ru' | 'en') })}
                </p>
              </div>
              {!s.current && (
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => revoke.mutate(s.id, { onSuccess: () => toast.success(t('security.revoked')) })}
                  disabled={revoke.isPending}
                  aria-label={t('security.revokeAria', { device: `${ua.browser} ${ua.os}`.trim() })}
                >
                  {t('security.revoke')}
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
          onClick={() => revokeOthers.mutate(undefined, { onSuccess: (r) => toast.success(t('security.revokedCount', { count: r.revoked })) })}
        >
          <LogOut aria-hidden /> {t('security.revokeOthers')}
        </Button>
      )}
    </div>
  )
}

function DeleteAccount() {
  const { t } = useTranslation()
  const del = useDeleteAccount()
  const [open, setOpen] = useState(false)
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    del.mutate(password, {
      onSuccess: () => toast.success(t('security.deleted')),
      onError: (err) => {
        const field = err instanceof ApiError ? err.fields?.password : undefined
        setError(field ?? (err instanceof Error ? err.message : null))
      },
    })
  }

  return (
    <div className="space-y-3">
      <p className="text-sm text-muted-foreground">{t('security.deleteBlocked')}</p>
      <Button variant="outline" size="lg" className="h-10 text-destructive hover:text-destructive" onClick={() => setOpen(true)}>
        <Trash2 aria-hidden /> {t('security.deleteOpen')}
      </Button>
      <AlertDialog open={open} onOpenChange={(v) => (setOpen(v), v || (setPassword(''), setError(null)))}>
        <AlertDialogContent>
          <form onSubmit={submit} noValidate className="space-y-4">
            <AlertDialogHeader>
              <AlertDialogTitle>{t('security.deleteConfirmTitle')}</AlertDialogTitle>
              <AlertDialogDescription>{t('security.deleteConfirmLead')}</AlertDialogDescription>
            </AlertDialogHeader>
            <Field id="delete_password" label={t('security.deletePassword')} error={error ?? undefined}>
              <Input
                id="delete_password"
                type="password"
                autoComplete="current-password"
                className="h-11"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                aria-invalid={!!error}
                aria-describedby={describedBy('delete_password', error ?? undefined)}
              />
            </Field>
            <AlertDialogFooter>
              <AlertDialogCancel type="button">{t('security.deleteCancel')}</AlertDialogCancel>
              <Button type="submit" variant="destructive" disabled={!password || del.isPending}>
                {t('security.deleteSubmit')}
              </Button>
            </AlertDialogFooter>
          </form>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
