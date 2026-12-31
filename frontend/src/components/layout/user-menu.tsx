import { Gavel, Inbox, Landmark, LayoutList, LogOut, Receipt, ShieldCheck, Sparkles, UserRound } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { useLogout } from '@/features/auth/hooks'
import type { Me } from '@/features/auth/types'
import { UserAvatar } from '@/features/auth/user-avatar'

export function UserMenu({ user }: { user: Me }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const logout = useLogout()
  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50" aria-label={t('nav.accountMenu')}>
        <UserAvatar user={user} className="size-9" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuGroup>
          <DropdownMenuLabel className="px-2 py-1.5">
            <span className="block truncate text-sm font-semibold text-foreground">{user.full_name}</span>
            <span className="block truncate text-xs font-normal">{user.email}</span>
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={() => navigate('/account')}>
          <UserRound aria-hidden /> {t('nav.profile')}
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => navigate('/account/listings')}>
          <LayoutList aria-hidden /> {t('listings.mine.tab')}
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => navigate('/account/matches')}>
          <Sparkles aria-hidden /> {t('matching.pageTitle')}
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => navigate('/account/claims')}>
          <Inbox aria-hidden /> {t('claims.pageTitle')}
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => navigate('/account/payments')}>
          <Receipt aria-hidden /> {t('payments.pageTitle')}
        </DropdownMenuItem>
        {(user.role === 'moderator' || user.role === 'admin') && (
          <DropdownMenuItem onClick={() => navigate('/admin/disputes')}>
            <Gavel aria-hidden /> {t('staff.disputesTitle')}
          </DropdownMenuItem>
        )}
        {(user.role === 'moderator' || user.role === 'admin') && (
          <DropdownMenuItem onClick={() => navigate('/admin/payments')}>
            <Landmark aria-hidden /> {t('staffPay.title')}
          </DropdownMenuItem>
        )}
        <DropdownMenuItem onClick={() => navigate('/account/security')}>
          <ShieldCheck aria-hidden /> {t('nav.security')}
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem variant="destructive" onClick={() => logout.mutate()}>
          <LogOut aria-hidden /> {t('common.logout')}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
