import { Loader2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { useReportMatch } from '@/features/matching/hooks'
import type { ReportReason } from '@/features/matching/types'
import { cn } from '@/lib/utils'

const REASONS: ReportReason[] = ['different_item', 'different_place', 'different_time', 'other']

export function ReportDialog({ matchId, open, onOpenChange }: { matchId: string; open: boolean; onOpenChange: (o: boolean) => void }) {
  const { t } = useTranslation()
  const report = useReportMatch(matchId)
  const [reason, setReason] = useState<ReportReason>('different_item')
  const [comment, setComment] = useState('')
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{t('matching.reportTitle')}</AlertDialogTitle>
          <AlertDialogDescription>{t('matching.reportLead')}</AlertDialogDescription>
        </AlertDialogHeader>
        <div role="radiogroup" aria-label={t('matching.reportReason')} className="grid gap-2">
          {REASONS.map((r) => (
            <label
              key={r}
              className={cn(
                'flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 text-sm transition',
                reason === r ? 'border-primary bg-primary/5 font-medium' : 'border-border hover:border-primary/40',
              )}
            >
              <input type="radio" name="report-reason" checked={reason === r} onChange={() => setReason(r)} className="accent-primary" />
              {t(`matching.reason_${r}`)}
            </label>
          ))}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="report-comment">{t('matching.reportComment')}</Label>
          <Textarea id="report-comment" rows={3} maxLength={500} value={comment} onChange={(e) => setComment(e.target.value)} />
        </div>
        <AlertDialogFooter>
          <AlertDialogCancel>{t('listings.cancel')}</AlertDialogCancel>
          <AlertDialogAction
            disabled={report.isPending}
            onClick={() =>
              report.mutate(
                { reason, comment: comment.trim() },
                {
                  onSuccess: () => {
                    onOpenChange(false)
                    toast.success(t('matching.reported'))
                  },
                  onError: (e) => toast.error(e.message),
                },
              )
            }
          >
            {report.isPending && <Loader2 className="animate-spin" aria-hidden />}
            {t('matching.reportSend')}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
