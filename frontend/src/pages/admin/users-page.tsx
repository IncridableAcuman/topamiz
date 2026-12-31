import { Search, ShieldCheck, Users } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { Choice, Note, Shell } from '@/components/claims/claim-dialogs'
import { EmptyState } from '@/components/empty-state'
import { Button, buttonVariants } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { useAdminUsers, useSetUserRole, useSetUserStatus } from '@/features/admin/hooks'
import type { AdminUser, UserRole, UserStatus } from '@/features/admin/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

const selectCls = 'h-9 rounded-lg border border-input bg-card px-2.5 text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50'
const STATUS_TONE: Record<UserStatus, string> = {
  active: 'bg-found-soft text-found',
  suspended: 'bg-accent text-accent-foreground',
  blocked: 'bg-destructive/10 text-destructive',
}

export function AdminUsersPage() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const me = useAuthStore((s) => s.user)
  const [params] = useSearchParams()
  const [text, setText] = useState(params.get('q') ?? '')
  const [f, setF] = useState({ query: params.get('q') ?? '', role: '', status: '', page: 1 })
  const q = useAdminUsers(f)
  const [editing, setEditing] = useState<AdminUser | null>(null)
  const items = q.data?.items ?? []
  const pages = q.data ? Math.max(1, Math.ceil(q.data.total / q.data.page_size)) : 1
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <Users className="size-7 text-primary" aria-hidden /> {t('admin.usersTitle')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('admin.usersLead')}</p>
      <form
        className="mt-6 flex flex-wrap gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          setF((s) => ({ ...s, query: text.trim(), page: 1 }))
        }}
      >
        <div className="relative min-w-56 flex-1">
          <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input value={text} onChange={(e) => setText(e.target.value)} placeholder={t('admin.usersSearch')} aria-label={t('admin.usersSearch')} className="pl-8" />
        </div>
        <select aria-label={t('admin.role')} className={selectCls} value={f.role} onChange={(e) => setF((s) => ({ ...s, role: e.target.value, page: 1 }))}>
          <option value="">{t('admin.allRoles')}</option>
          {(['user', 'moderator', 'admin'] as const).map((r) => <option key={r} value={r}>{t(`admin.role_${r}`)}</option>)}
        </select>
        <select aria-label={t('admin.status')} className={selectCls} value={f.status} onChange={(e) => setF((s) => ({ ...s, status: e.target.value, page: 1 }))}>
          <option value="">{t('admin.allStatuses')}</option>
          {(['active', 'suspended', 'blocked'] as const).map((s) => <option key={s} value={s}>{t(`admin.status_${s}`)}</option>)}
        </select>
        <Button type="submit" variant="outline">{t('admin.search')}</Button>
      </form>

      <div className="mt-5 space-y-2">
        {q.isPending ? (
          Array.from({ length: 4 }, (_, i) => <Skeleton key={i} className="h-16 rounded-xl" />)
        ) : items.length === 0 ? (
          <EmptyState icon={Users} title={t('admin.usersEmpty')} />
        ) : (
          items.map((u) => (
            <div key={u.id} className="flex flex-wrap items-center gap-3 rounded-xl border bg-card p-4">
              <div className="min-w-0 flex-1">
                <p className="flex flex-wrap items-center gap-2 font-medium">
                  <span className="truncate">{u.full_name}</span>
                  {u.role !== 'user' && (
                    <span className="inline-flex items-center gap-1 rounded-full bg-primary/10 px-2 py-0.5 text-xs text-primary">
                      <ShieldCheck className="size-3" aria-hidden /> {t(`admin.role_${u.role}`)}
                    </span>
                  )}
                  <span className={cn('rounded-full px-2 py-0.5 text-xs font-semibold', STATUS_TONE[u.status])}>{t(`admin.status_${u.status}`)}</span>
                </p>
                <p className="truncate text-sm text-muted-foreground">{u.email}</p>
                <p className="text-xs text-muted-foreground">
                  {t('admin.joined', { when: formatDateTime(new Date(u.created_at), language) })}
                  {u.last_login_at && <> · {t('admin.lastLogin', { when: formatDateTime(new Date(u.last_login_at), language) })}</>}
                </p>
              </div>
              <div className="flex gap-2">
                {me?.role === 'admin' && (
                  <Link to={`/admin/audit?actor_id=${u.id}`} className={buttonVariants({ variant: 'ghost', size: 'sm' })}>
                    {t('admin.historyShort')}
                  </Link>
                )}
                {u.id !== me?.id && (me?.role === 'admin' || u.role === 'user') && (
                  <Button size="sm" variant="outline" onClick={() => setEditing(u)}>
                    {t('admin.manage')}
                  </Button>
                )}
              </div>
            </div>
          ))
        )}
      </div>
      {pages > 1 && (
        <div className="mt-4 flex items-center gap-3 text-sm">
          <Button variant="outline" size="sm" disabled={f.page <= 1} onClick={() => setF((s) => ({ ...s, page: s.page - 1 }))}>←</Button>
          <span className="tabular-nums">{f.page} / {pages}</span>
          <Button variant="outline" size="sm" disabled={f.page >= pages} onClick={() => setF((s) => ({ ...s, page: s.page + 1 }))}>→</Button>
        </div>
      )}
      {editing && <ManageDialog user={editing} onClose={() => setEditing(null)} />}
    </section>
  )
}

function ManageDialog({ user, onClose }: { user: AdminUser; onClose: () => void }) {
  const { t } = useTranslation()
  const isAdmin = useAuthStore((s) => s.user?.role === 'admin')
  const setStatus = useSetUserStatus()
  const setRole = useSetUserRole()
  const [status, setStatusValue] = useState<UserStatus>(user.status)
  const [role, setRoleValue] = useState<UserRole>(user.role)
  const [reason, setReason] = useState('')
  const statusChanged = status !== user.status
  const roleChanged = role !== user.role
  const needsReason = statusChanged && status !== 'active'
  const busy = setStatus.isPending || setRole.isPending
  async function save() {
    try {
      if (statusChanged) await setStatus.mutateAsync({ id: user.id, status, reason: reason.trim() })
      if (roleChanged) await setRole.mutateAsync({ id: user.id, role })
      toast.success(t('admin.userSaved'))
      onClose()
    } catch (e) {
      toast.error((e as Error).message)
    }
  }
  return (
    <Shell
      open
      onOpenChange={(o) => !o && onClose()}
      title={user.full_name}
      lead={t('admin.manageLead')}
      action={t('admin.save')}
      destructive={status === 'blocked'}
      busy={busy}
      disabled={(!statusChanged && !roleChanged) || (needsReason && !reason.trim())}
      onConfirm={() => void save()}
    >
      <Choice
        name="user-status"
        label={t('admin.status')}
        value={status}
        onChange={setStatusValue}
        options={(['active', 'suspended', 'blocked'] as const).map((s) => [s, t(`admin.statusAction_${s}`)])}
      />
      {needsReason && <Note id="status-reason" label={t('admin.statusReason')} value={reason} onChange={setReason} rows={2} hint={t('admin.statusReasonHint')} />}
      {isAdmin && (
        <Choice name="user-role" label={t('admin.role')} value={role} onChange={setRoleValue} options={(['user', 'moderator', 'admin'] as const).map((r) => [r, t(`admin.role_${r}`)])} />
      )}
    </Shell>
  )
}
