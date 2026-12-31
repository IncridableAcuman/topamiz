import { Bell, CheckCheck, Sparkles } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { type AppNotification, type MatchNotificationData, useMarkRead, useNotifications, useUnreadCount } from '@/features/notifications/hooks'
import { useLanguage } from '@/i18n'
import { formatDateTime, formatUZS } from '@/lib/format'
import { cn } from '@/lib/utils'

type ClaimData = { claim_id: string; listing_title: string; amount?: number }
const isClaim = (n: AppNotification): n is AppNotification & { data: ClaimData } => /^(claim|dispute|reward|payment|handover)\./.test(n.kind)
type MessageData = { conversation_id: string; listing_title: string }
const isMessage = (n: AppNotification): n is AppNotification & { data: MessageData } => n.kind === 'message.new'
const CLAIM_TEXT = {
  'claim.new': 'notifications.claimNew',
  'claim.info_requested': 'notifications.claimInfo',
  'claim.answered': 'notifications.claimAnswered',
  'claim.approved': 'notifications.claimApproved',
  'claim.rejected': 'notifications.claimRejected',
  'claim.cancelled': 'notifications.claimCancelled',
  'claim.expired': 'notifications.claimExpired',
  'dispute.opened': 'notifications.disputeOpened',
  'dispute.resolved': 'notifications.disputeResolved',
  'reward.offered': 'notifications.rewardOffered',
  'reward.agreed': 'notifications.rewardAgreed',
  'reward.waived': 'notifications.rewardWaived',
  'reward.cancelled': 'notifications.rewardCancelled',
  'payment.paid': 'notifications.paymentPaid',
  'payment.refund_requested': 'notifications.paymentRefundRequested',
  'payment.refunded': 'notifications.paymentRefunded',
  'handover.handed_over': 'notifications.handoverHandedOver',
  'handover.completed': 'notifications.handoverCompleted',
  'handover.code_locked': 'notifications.handoverCodeLocked',
  'handover.reminder': 'notifications.handoverReminder',
} as const satisfies Record<string, string>
type ClaimKind = keyof typeof CLAIM_TEXT
const CLAIM_TEXT_BY: Record<string, (typeof CLAIM_TEXT)[ClaimKind] | undefined> = CLAIM_TEXT

type ListingData = { listing_id: string; listing_title: string; reason?: string }
type ListingKind = 'listing.removed' | 'listing.restored' | 'listing.appeal_resolved'
const LISTING_TEXT = {
  'listing.removed': 'notifications.listingRemoved',
  'listing.restored': 'notifications.listingRestored',
  'listing.appeal_resolved': 'notifications.appealResolved',
} as const satisfies Record<ListingKind, string>
const APPEAL_OUTCOME = { accepted: 'appeal.status_accepted', rejected: 'appeal.status_rejected' } as const
const isListing = (n: AppNotification): n is AppNotification & { data: ListingData & { outcome?: string } } => n.kind in LISTING_TEXT

const isMatch = (n: AppNotification): n is AppNotification & { data: MatchNotificationData } => n.kind === 'match.new'

export function NotificationBell() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const { data: unread = 0 } = useUnreadCount()
  const list = useNotifications(open)
  const markRead = useMarkRead()
  const items = list.data?.items ?? []

  function openItem(n: AppNotification) {
    if (!n.read) markRead.mutate([n.id])
    if (isMatch(n)) navigate(`/matches/${n.data.match_id}`)
    else if (isMessage(n)) navigate(`/messages/${n.data.conversation_id}`)
    else if (isClaim(n)) navigate(`/claims/${n.data.claim_id}`)
    else if (isListing(n)) navigate(`/listings/${n.data.listing_id}`)
  }

  return (
    <DropdownMenu open={open} onOpenChange={setOpen}>
      <DropdownMenuTrigger
        className="relative grid size-9 place-items-center rounded-full text-muted-foreground outline-none transition hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
        aria-label={unread ? `${t('notifications.open')}: ${t('notifications.unread', { count: unread })}` : t('notifications.open')}
      >
        <Bell className={cn('size-5', unread > 0 && 'motion-safe:animate-[bell_1.2s_ease-in-out_1]')} aria-hidden />
        {unread > 0 && (
          <span className="absolute -right-0.5 -top-0.5 grid h-4.5 min-w-4.5 animate-in place-items-center rounded-full bg-lost px-1 text-[10px] font-bold text-white zoom-in">
            {unread > 9 ? '9+' : unread}
          </span>
        )}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-[min(22rem,calc(100vw-2rem))] p-0">
        <div className="flex items-center justify-between border-b px-3 py-2.5">
          <span className="text-sm font-semibold">{t('notifications.title')}</span>
          {unread > 0 && (
            <button type="button" onClick={() => markRead.mutate([])} className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline">
              <CheckCheck className="size-3.5" aria-hidden /> {t('notifications.markAll')}
            </button>
          )}
        </div>
        <div className="max-h-96 overflow-y-auto p-1">
          {list.isPending ? (
            <div className="space-y-2 p-2">
              <Skeleton className="h-12" />
              <Skeleton className="h-12" />
            </div>
          ) : items.length === 0 ? (
            <p className="px-3 py-8 text-center text-sm text-muted-foreground">{t('notifications.empty')}</p>
          ) : (
            items.map((n) => (
              <DropdownMenuItem key={n.id} onClick={() => openItem(n)} className="items-start gap-3 px-2.5 py-2.5">
                <span className={cn('mt-0.5 grid size-8 shrink-0 place-items-center rounded-full', n.read ? 'bg-muted text-muted-foreground' : 'bg-primary/10 text-primary')}>
                  <Sparkles className="size-4" aria-hidden />
                </span>
                <span className="min-w-0 flex-1">
                  <span className={cn('line-clamp-2 text-sm', !n.read && 'font-medium')}>
                    {isMatch(n)
                      ? t(n.data.other_kind === 'found' ? 'notifications.matchLost' : 'notifications.matchFound', { listing: n.data.listing_title, other: n.data.other_title })
                      : isMessage(n)
                        ? t('notifications.messageNew', { listing: n.data.listing_title })
                        : isListing(n)
                        ? t(LISTING_TEXT[n.kind as ListingKind], { listing: n.data.listing_title, outcome: n.data.outcome === 'accepted' || n.data.outcome === 'rejected' ? t(APPEAL_OUTCOME[n.data.outcome]) : '' })
                        : isClaim(n) && CLAIM_TEXT_BY[n.kind]
                        ? t(CLAIM_TEXT_BY[n.kind]!, { listing: n.data.listing_title, amount: n.data.amount != null ? formatUZS(n.data.amount) : '' })
                        : t('notifications.generic')}
                  </span>
                  <span className="mt-0.5 block text-xs text-muted-foreground">
                    {isMatch(n) && <>{t('matching.score', { score: n.data.score })} · </>}
                    {formatDateTime(new Date(n.created_at), language)}
                  </span>
                </span>
                {!n.read && <span className="mt-2 size-2 shrink-0 rounded-full bg-primary" aria-hidden />}
              </DropdownMenuItem>
            ))
          )}
        </div>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
