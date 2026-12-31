import { Eye, MessagesSquare } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { StaffThread } from '@/components/admin/staff-thread'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useStaffConversation } from '@/features/admin/hooks'
import { ApiError } from '@/lib/api'

/** The claim's chat for a dispute investigation, opened only on request (audited). */
export function StaffChat({ claimId }: { claimId: string }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const q = useStaffConversation(claimId, open)
  return (
    <div className="rounded-2xl border bg-card p-5">
      <h2 className="flex items-center gap-2 font-semibold">
        <MessagesSquare className="size-5 text-primary" aria-hidden /> {t('admin.chatTitle')}
      </h2>
      {!open ? (
        <>
          <p className="mt-1 text-sm text-muted-foreground">{t('admin.chatLead')}</p>
          <Button className="mt-3" variant="outline" onClick={() => setOpen(true)}>
            <Eye aria-hidden /> {t('admin.chatOpen')}
          </Button>
        </>
      ) : q.isPending ? (
        <Skeleton className="mt-3 h-40 rounded-xl" />
      ) : q.error ? (
        <p className="mt-2 text-sm text-muted-foreground">
          {q.error instanceof ApiError && q.error.status === 404 ? t('admin.chatNone') : q.error.message}
        </p>
      ) : (
        <>
          <p className="mt-1 text-xs text-muted-foreground">
            {t('admin.chatAudited')}
            {q.data.handover && <> · {t('admin.handoverState', { status: t(`admin.handover_${q.data.handover.status}`) })}</>}
          </p>
          <div className="mt-3 max-h-[28rem] overflow-y-auto rounded-xl bg-muted/30 p-3">
            <StaffThread messages={q.data.messages} />
          </div>
        </>
      )}
    </div>
  )
}
