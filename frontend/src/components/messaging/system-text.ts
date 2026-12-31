import type { TFunction } from 'i18next'
import type { Message } from '@/features/messaging/types'

const SYSTEM = {
  'chat.opened': 'chat.sys_chat_opened',
  'chat.closed': 'chat.sys_chat_closed',
  'handover.handed_over': 'chat.sys_handover_handed_over',
  'handover.completed': 'chat.sys_handover_completed',
} as const

/** Text of a message as shown: system keys are translated. */
export function messageText(t: TFunction, m: Pick<Message, 'kind' | 'body'>): string {
  if (m.kind !== 'system') return m.body
  const key = SYSTEM[m.body as keyof typeof SYSTEM]
  return key ? t(key) : t('chat.systemMessage')
}
