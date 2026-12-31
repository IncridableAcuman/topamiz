import { Scale } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Note, Shell } from '@/components/claims/claim-dialogs'
import { Button } from '@/components/ui/button'
import { useMyAppeal, useSubmitAppeal } from '@/features/admin/hooks'
import type { Listing } from '@/features/listings/types'

const MIN_REASON = 20

/** Under the "removed" banner: the owner contests the removal once, or sees the outcome. */
export function AppealPanel({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const appeal = useMyAppeal(listing.id, true)
  const submit = useSubmitAppeal(listing.id)
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState('')
  const [evidence, setEvidence] = useState('')
  if (appeal.isPending) return null
  const a = appeal.data
  // An appeal answers one removal: a rejected one for an earlier removal does not block a new appeal.
  const current = a && listing.removed_at && new Date(a.created_at) >= new Date(listing.removed_at) ? a : null

  if (current) {
    return (
      <div className="mt-3 rounded-lg border border-border bg-background/60 px-3 py-2 text-sm" role="status">
        <p className="flex items-center gap-2 font-medium">
          <Scale className="size-4 text-muted-foreground" aria-hidden /> {t(`appeal.status_${current.status}`)}
        </p>
        {current.resolution && <p className="mt-1 text-muted-foreground">{current.resolution}</p>}
      </div>
    )
  }
  const short = reason.trim().length < MIN_REASON
  return (
    <>
      <Button variant="outline" size="sm" className="mt-3" onClick={() => setOpen(true)}>
        <Scale aria-hidden /> {t('appeal.open')}
      </Button>
      <Shell
        open={open}
        onOpenChange={setOpen}
        title={t('appeal.title')}
        lead={t('appeal.lead')}
        action={t('appeal.send')}
        busy={submit.isPending}
        disabled={short}
        onConfirm={() =>
          submit.mutate(
            { reason: reason.trim(), evidence: evidence.trim() },
            {
              onSuccess: () => {
                toast.success(t('appeal.sent'))
                setOpen(false)
              },
              onError: (e) => toast.error(e.message),
            },
          )
        }
      >
        <Note id="appeal-reason" label={t('appeal.reason')} value={reason} onChange={setReason} rows={4} max={2000} hint={t('appeal.reasonHint', { min: MIN_REASON })} />
        <Note id="appeal-evidence" label={t('appeal.evidence')} value={evidence} onChange={setEvidence} rows={3} max={2000} hint={t('appeal.evidenceHint')} />
      </Shell>
    </>
  )
}
