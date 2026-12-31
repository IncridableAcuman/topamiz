import { useTranslation } from 'react-i18next'
import { messageText } from '@/components/messaging/system-text'
import type { StaffMessage } from '@/features/admin/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

/** Read-only chat for moderators: owner on the left, finder on the right. */
export function StaffThread({ messages, highlight }: { messages: StaffMessage[]; highlight?: number }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  if (messages.length === 0) return <p className="py-6 text-center text-sm text-muted-foreground">{t('chat.empty')}</p>
  return (
    <ol className="space-y-2">
      {messages.map((m) =>
        m.kind === 'system' ? (
          <li key={m.id} className="py-1 text-center text-xs text-muted-foreground">
            {messageText(t, m)} · {formatDateTime(new Date(m.created_at), language)}
          </li>
        ) : (
          <li key={m.id} className={cn('flex', m.sender_role === 'finder' && 'justify-end')}>
            <div
              className={cn(
                'max-w-[85%] rounded-2xl px-3 py-2 text-sm',
                m.sender_role === 'finder' ? 'bg-found-soft' : 'bg-muted',
                m.id === highlight && 'ring-2 ring-destructive',
              )}
            >
              <p className="text-[11px] font-semibold text-muted-foreground">{t(m.sender_role === 'finder' ? 'admin.roleFinder' : 'admin.roleOwner')}</p>
              <p className="break-words whitespace-pre-wrap">{m.body}</p>
              <p className="mt-0.5 text-right text-[10px] text-muted-foreground">{formatDateTime(new Date(m.created_at), language)}</p>
            </div>
          </li>
        ),
      )}
    </ol>
  )
}
