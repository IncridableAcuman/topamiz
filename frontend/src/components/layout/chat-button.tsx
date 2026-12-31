import { MessagesSquare } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { NavLink } from 'react-router'
import { useUnreadMessages } from '@/features/messaging/hooks'
import { cn } from '@/lib/utils'

/** Header link to the private chats with the unread count. */
export function ChatButton() {
  const { t } = useTranslation()
  const { data: unread = 0 } = useUnreadMessages()
  return (
    <NavLink
      to="/messages"
      className={({ isActive }) =>
        cn(
          'relative grid size-9 place-items-center rounded-full text-muted-foreground outline-none transition hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50',
          isActive && 'bg-muted text-foreground',
        )
      }
      aria-label={unread ? `${t('chat.open')}: ${t('chat.unread', { count: unread })}` : t('chat.open')}
    >
      <MessagesSquare className="size-5" aria-hidden />
      {unread > 0 && (
        <span className="absolute -right-0.5 -top-0.5 grid h-4.5 min-w-4.5 animate-in place-items-center rounded-full bg-primary px-1 text-[10px] font-bold text-primary-foreground zoom-in">
          {unread > 9 ? '9+' : unread}
        </span>
      )}
    </NavLink>
  )
}
