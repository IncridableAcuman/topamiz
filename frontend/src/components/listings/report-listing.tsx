import { Flag } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { toast } from 'sonner'
import { Choice, Note, Shell } from '@/components/claims/claim-dialogs'
import { useReportListing } from '@/features/admin/hooks'
import { REPORT_REASONS, type ListingReportReason } from '@/features/admin/types'
import { useAuthStore } from '@/features/auth/store'
import type { Listing } from '@/features/listings/types'

/** "Report" link under someone else's listing; guests are sent to log in. */
export function ReportListing({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const signedIn = useAuthStore((s) => s.status === 'authenticated')
  const [open, setOpen] = useState(false)
  const m = useReportListing(listing.id)
  const [reason, setReason] = useState<ListingReportReason>('scam')
  const [note, setNote] = useState('')
  return (
    <>
      <button
        type="button"
        onClick={() => (signedIn ? setOpen(true) : navigate(`/login?next=${encodeURIComponent(`/listings/${listing.id}`)}`))}
        className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground transition hover:text-destructive"
      >
        <Flag className="size-3.5" aria-hidden /> {t('admin.reportListing')}
      </button>
      <Shell
        open={open}
        onOpenChange={setOpen}
        title={t('admin.reportListingTitle')}
        lead={t('admin.reportListingLead')}
        action={t('admin.reportSend')}
        busy={m.isPending}
        onConfirm={() =>
          m.mutate(
            { reason, note: note.trim() },
            {
              onSuccess: () => {
                toast.success(t('admin.reportThanks'))
                setNote('')
                setOpen(false)
              },
              onError: (e) => toast.error(e.message),
            },
          )
        }
      >
        <Choice name="listing-report-reason" label={t('admin.reasonLabel')} value={reason} onChange={setReason} options={REPORT_REASONS.map((r) => [r, t(`admin.reason_${r}`)])} />
        <Note id="listing-report-note" label={t('admin.reportNote')} value={note} onChange={setNote} rows={2} />
      </Shell>
    </>
  )
}
