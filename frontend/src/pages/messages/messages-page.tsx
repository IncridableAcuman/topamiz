import { MessagesSquare } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { messageText } from '@/components/messaging/system-text'
import { EmptyState } from '@/components/empty-state'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { UserAvatar } from '@/features/auth/user-avatar'
import { useConversations } from '@/features/messaging/hooks'
import type { Conversation } from '@/features/messaging/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

export function MessagesPage() {
  const { t } = useTranslation()
  const { data, isPending, isError, refetch } = useConversations()
  return (
    <section className="mx-auto max-w-3xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="text-2xl font-bold tracking-tight md:text-3xl">{t('chat.pageTitle')}</h1>
      <p className="mt-1 text-sm text-muted-foreground">{t('chat.lead')}</p>
      <div className="mt-6">
        {isPending ? (
          <div className="space-y-3">
            <Skeleton className="h-20 rounded-2xl" />
            <Skeleton className="h-20 rounded-2xl" />
          </div>
        ) : isError ? (
          <EmptyState icon={MessagesSquare} title={t('chat.loadError')}>
            <Button variant="outline" onClick={() => refetch()}>
              {t('common.retry')}
            </Button>
          </EmptyState>
        ) : data.items.length === 0 ? (
          <EmptyState icon={MessagesSquare} title={t('chat.empty')} hint={t('chat.emptyHint')} />
        ) : (
          <ul className="space-y-2">
            {data.items.map((c) => (
              <li key={c.id}>
                <ConversationRow c={c} />
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  )
}

function ConversationRow({ c }: { c: Conversation }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const name = c.other?.display_name ?? t('chat.unknownUser')
  const last = c.last_message
  return (
    <Link
      to={`/messages/${c.id}`}
      className={cn('flex items-center gap-3 rounded-2xl border bg-card p-4 transition hover:border-primary/40 hover:shadow-sm', c.unread > 0 && 'border-primary/40')}
    >
      <UserAvatar user={{ full_name: name, avatar_url: c.other?.avatar_url ?? null }} className="size-11" />
      <span className="min-w-0 flex-1">
        <span className="flex items-baseline justify-between gap-2">
          <span className={cn('truncate', c.unread > 0 ? 'font-semibold' : 'font-medium')}>{name}</span>
          <span className="shrink-0 text-xs text-muted-foreground">{formatDateTime(new Date(c.last_message_at), language)}</span>
        </span>
        <span className="block truncate text-xs text-muted-foreground">
          {t(c.role === 'owner' ? 'chat.withFinder' : 'chat.withOwner')} · {c.listing?.title}
        </span>
        {last && (
          <span className={cn('mt-0.5 block truncate text-sm', c.unread > 0 ? 'text-foreground' : 'text-muted-foreground', last.kind === 'system' && 'italic')}>
            {last.mine && `${t('chat.you')}: `}
            {messageText(t, last)}
          </span>
        )}
      </span>
      {c.unread > 0 ? (
        <span className="grid h-6 min-w-6 shrink-0 place-items-center rounded-full bg-primary px-1.5 text-xs font-bold text-primary-foreground" aria-label={t('chat.unread', { count: c.unread })}>
          {c.unread > 99 ? '99+' : c.unread}
        </span>
      ) : (
        c.status === 'closed' && <span className="shrink-0 rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">{t('chat.closedTag')}</span>
      )}
    </Link>
  )
}
