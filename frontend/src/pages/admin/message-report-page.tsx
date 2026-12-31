import { ArrowLeft, CheckCircle2, Eye, MessageSquareWarning, ShieldAlert, UserX } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'
import { Note } from '@/components/claims/claim-dialogs'
import { EmptyState } from '@/components/empty-state'
import { StaffThread } from '@/components/admin/staff-thread'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useMessageReport, useReviewMessageReport } from '@/features/admin/hooks'

export function AdminMessageReportPage() {
  const { id = '' } = useParams()
  const { t } = useTranslation()
  const q = useMessageReport(id)
  const review = useReviewMessageReport(id)
  const [note, setNote] = useState('')

  if (q.isPending) return <section className="mx-auto max-w-3xl px-4 py-12"><Skeleton className="h-96 rounded-xl" /></section>
  if (!q.data) return <section className="mx-auto max-w-3xl px-4 py-12"><EmptyState icon={MessageSquareWarning} title={t('admin.reportNotFound')} /></section>
  const r = q.data
  const decide = (outcome: 'actioned' | 'dismissed') =>
    review.mutate({ outcome, note: note.trim() }, { onSuccess: () => toast.success(t('admin.reviewed')), onError: (e) => toast.error(e.message) })
  return (
    <section className="mx-auto max-w-3xl px-4 py-8 sm:px-6 md:py-12">
      <Link to="/admin/reports?tab=messages" className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {t('admin.backReports')}
      </Link>
      <h1 className="mt-4 text-2xl font-bold tracking-tight">{t('admin.messageReportTitle')}</h1>
      <p className="mt-1 text-sm">
        <span className="font-medium">{t(`chat.reason_${r.reason}`)}</span>
        {r.note && <span className="text-muted-foreground"> — «{r.note}»</span>}
      </p>
      <p className="mt-3 flex items-start gap-2 rounded-lg bg-accent/60 p-3 text-xs text-accent-foreground">
        <Eye className="mt-0.5 size-4 shrink-0" aria-hidden /> {t('admin.contextAudit')}
      </p>
      <div className="mt-4 rounded-xl border bg-card p-3">
        <StaffThread messages={r.context} highlight={r.message.id} />
      </div>

      {r.status === 'open' ? (
        <div className="mt-6 space-y-3">
          <Note id="review-note" label={t('admin.reviewNote')} value={note} onChange={setNote} rows={2} />
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => decide('actioned')} disabled={review.isPending}>
              <ShieldAlert aria-hidden /> {t('admin.markActioned')}
            </Button>
            <Button variant="outline" onClick={() => decide('dismissed')} disabled={review.isPending}>
              <CheckCircle2 aria-hidden /> {t('admin.markDismissed')}
            </Button>
          </div>
          <p className="text-xs text-muted-foreground">{t('admin.actionHint')}</p>
        </div>
      ) : (
        <p className="mt-6 rounded-lg bg-muted p-3 text-sm">{t(r.status === 'actioned' ? 'admin.reportActioned' : 'admin.reportDismissed')}</p>
      )}
      <div className="mt-6 flex flex-wrap gap-2">
        {r.message.sender_id && (
          <Link to={`/admin/users?q=${r.message.sender_id}`} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
            <UserX aria-hidden /> {t('admin.senderAccount')}
          </Link>
        )}
        <Link to={`/claims/${r.claim_id}`} className={buttonVariants({ variant: 'ghost', size: 'sm' })}>
          {t('admin.openClaim')}
        </Link>
      </div>
    </section>
  )
}
