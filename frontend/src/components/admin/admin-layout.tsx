import { NavLink, Outlet } from 'react-router'
import { useTranslation } from 'react-i18next'
import { useAuthStore } from '@/features/auth/store'
import { cn } from '@/lib/utils'

const TABS = [
  { to: '/admin', label: 'admin.navDashboard', end: true, adminOnly: false },
  { to: '/admin/reports', label: 'admin.navReports', end: false, adminOnly: false },
  { to: '/admin/appeals', label: 'appeal.queueTitle', end: false, adminOnly: false },
  { to: '/admin/disputes', label: 'staff.disputesTitle', end: false, adminOnly: false },
  { to: '/admin/payments', label: 'staffPay.title', end: false, adminOnly: false },
  { to: '/admin/users', label: 'admin.navUsers', end: false, adminOnly: false },
  { to: '/admin/audit', label: 'admin.navAudit', end: false, adminOnly: true },
  { to: '/admin/system', label: 'system.title', end: false, adminOnly: true },
] as const

/** Section tabs shared by every staff page. */
export function AdminLayout() {
  const { t } = useTranslation()
  const isAdmin = useAuthStore((s) => s.user?.role === 'admin')
  return (
    <>
      <div className="border-b border-border bg-card/40">
        <nav aria-label={t('admin.sectionsLabel')} className="mx-auto flex max-w-5xl gap-1 overflow-x-auto px-4 sm:px-6">
          {TABS.filter((tab) => isAdmin || !tab.adminOnly).map((tab) => (
            <NavLink
              key={tab.to}
              to={tab.to}
              end={tab.end}
              className={({ isActive }) =>
                cn(
                  '-mb-px shrink-0 border-b-2 px-3 py-3 text-sm font-medium whitespace-nowrap transition-colors',
                  isActive ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground',
                )
              }
            >
              {t(tab.label)}
            </NavLink>
          ))}
        </nav>
      </div>
      <Outlet />
    </>
  )
}

export function StatTile({ label, value, hint, tone }: { label: string; value: string | number; hint?: string; tone?: 'warn' | 'lost' | 'found' }) {
  return (
    <div className="rounded-xl border bg-card p-4">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className={cn('mt-1 text-2xl font-bold tabular-nums', tone === 'warn' && 'text-destructive', tone === 'lost' && 'text-lost', tone === 'found' && 'text-found')}>{value}</p>
      {hint && <p className="mt-0.5 text-xs text-muted-foreground">{hint}</p>}
    </div>
  )
}

export function Tabs<T extends string>({ value, options, onChange }: { value: T; options: readonly (readonly [T, string])[]; onChange: (v: T) => void }) {
  return (
    <div role="tablist" className="inline-flex flex-wrap rounded-lg bg-muted p-1">
      {options.map(([v, label]) => (
        <button
          key={v || 'all'}
          role="tab"
          aria-selected={value === v}
          onClick={() => onChange(v)}
          className={cn('rounded-md px-3 py-1.5 text-sm font-medium transition-all', value === v ? 'bg-card shadow-xs' : 'text-muted-foreground hover:text-foreground')}
        >
          {label}
        </button>
      ))}
    </div>
  )
}
