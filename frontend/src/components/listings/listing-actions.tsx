import { CheckCircle2, Loader2, Pencil, RotateCcw, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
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
import { Button, buttonVariants } from '@/components/ui/button'
import { useCloseListing, useDeleteListing, useReopenListing } from '@/features/listings/hooks'
import type { CloseReason, Listing } from '@/features/listings/types'
import { cn } from '@/lib/utils'
import { displayStatus } from '@/features/listings/status'

const REASONS: CloseReason[] = ['returned', 'self_resolved', 'not_relevant']

/** Owner controls: edit, close (with reason), reopen/renew, delete. */
export function ListingOwnerActions({ listing, compact }: { listing: Listing; compact?: boolean }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const status = displayStatus(listing)
  const [dialog, setDialog] = useState<null | 'close' | 'delete'>(null)
  const [reason, setReason] = useState<CloseReason>('returned')
  const close = useCloseListing(listing.id)
  const reopen = useReopenListing(listing.id)
  const del = useDeleteListing(listing.id)
  const size = compact ? 'sm' : 'lg'

  if (status === 'removed') return null

  return (
    <div className={cn('flex flex-wrap gap-2', !compact && 'flex-col sm:flex-row')}>
      <Link to={`/listings/${listing.id}/edit`} className={cn(buttonVariants({ variant: 'outline', size }), !compact && 'flex-1')}>
        <Pencil aria-hidden /> {t('listings.detail.edit')}
      </Link>
      {status === 'active' ? (
        <Button variant="outline" size={size} className={cn(!compact && 'flex-1')} onClick={() => setDialog('close')}>
          <CheckCircle2 aria-hidden /> {t('listings.detail.close')}
        </Button>
      ) : (
        <Button
          variant="outline"
          size={size}
          className={cn(!compact && 'flex-1')}
          disabled={reopen.isPending}
          onClick={() =>
            reopen.mutate(undefined, {
              onSuccess: () => toast.success(t(status === 'expired' ? 'listings.detail.renewedToast' : 'listings.detail.reopenedToast')),
              onError: (e) => toast.error(e.message),
            })
          }
        >
          {reopen.isPending ? <Loader2 className="animate-spin" aria-hidden /> : <RotateCcw aria-hidden />}
          {t(status === 'expired' ? 'listings.detail.renew' : 'listings.detail.reopen')}
        </Button>
      )}
      <Button variant="destructive" size={size} className={cn(!compact && 'flex-1')} onClick={() => setDialog('delete')}>
        <Trash2 aria-hidden /> {t('listings.detail.delete')}
      </Button>

      <AlertDialog open={dialog === 'close'} onOpenChange={(o) => !o && setDialog(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('listings.closeDialog.title')}</AlertDialogTitle>
            <AlertDialogDescription>{t('listings.closeDialog.description')}</AlertDialogDescription>
          </AlertDialogHeader>
          <div role="radiogroup" aria-label={t('listings.closeDialog.title')} className="grid gap-2">
            {REASONS.map((r) => (
              <label
                key={r}
                className={cn(
                  'flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 text-sm transition',
                  reason === r ? 'border-primary bg-primary/5 font-medium' : 'border-border hover:border-primary/40',
                )}
              >
                <input type="radio" name="close-reason" value={r} checked={reason === r} onChange={() => setReason(r)} className="accent-primary" />
                {t(`listings.closeDialog.${r}`)}
              </label>
            ))}
          </div>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('listings.cancel')}</AlertDialogCancel>
            <AlertDialogAction
              disabled={close.isPending}
              onClick={() =>
                close.mutate(reason, {
                  onSuccess: () => {
                    setDialog(null)
                    toast.success(t('listings.closeDialog.done'))
                  },
                  onError: (e) => toast.error(e.message),
                })
              }
            >
              {close.isPending && <Loader2 className="animate-spin" aria-hidden />}
              {t('listings.closeDialog.confirm')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={dialog === 'delete'} onOpenChange={(o) => !o && setDialog(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('listings.deleteDialog.title')}</AlertDialogTitle>
            <AlertDialogDescription>{t('listings.deleteDialog.description')}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('listings.cancel')}</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={del.isPending}
              onClick={() =>
                del.mutate(undefined, {
                  onSuccess: () => {
                    setDialog(null)
                    toast.success(t('listings.deleteDialog.done'))
                    navigate('/account/listings', { replace: true })
                  },
                  onError: (e) => toast.error(e.message),
                })
              }
            >
              {del.isPending && <Loader2 className="animate-spin" aria-hidden />}
              {t('listings.deleteDialog.confirm')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
