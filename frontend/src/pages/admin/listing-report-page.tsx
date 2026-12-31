import { ArrowLeft, Ban, CheckCircle2, ExternalLink, RotateCcw } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'
import { Choice, Note, Shell } from '@/components/claims/claim-dialogs'
import { EmptyState } from '@/components/empty-state'
import { Gallery } from '@/components/listings/gallery'
import { KindBadge } from '@/components/listings/kind-badge'
import { StatusBadge } from '@/components/listings/status-badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useDismissListingReports, useRemoveListing, useRestoreListing, useStaffListing } from '@/features/admin/hooks'
import { REPORT_REASONS, type ListingReportReason } from '@/features/admin/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'

export function AdminListingReportPage() {
  const { id = '' } = useParams()
  const { t } = useTranslation()
  const { language } = useLanguage()
  const q = useStaffListing(id)
  const restore = useRestoreListing(id)
  const dismiss = useDismissListingReports(id)
  const [removing, setRemoving] = useState(false)
  const fail = (e: Error) => toast.error(e.message)

  if (q.isPending) return <section className="mx-auto max-w-3xl px-4 py-12"><Skeleton className="h-96 rounded-xl" /></section>
  if (!q.data) return <section className="mx-auto max-w-3xl px-4 py-12"><EmptyState icon={Ban} title={t('admin.listingNotFound')} /></section>
  const { listing: l, reports } = q.data
  const open = reports.filter((r) => r.status === 'open').length
  return (
    <section className="mx-auto max-w-3xl px-4 py-8 sm:px-6 md:py-12">
      <Link to="/admin/reports" className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {t('admin.backReports')}
      </Link>
      <div className="mt-4 flex flex-wrap items-center gap-2">
        <KindBadge kind={l.kind} />
        <StatusBadge listing={l} />
        {l.removed_reason && <span className="text-sm text-destructive">{t(`admin.reason_${l.removed_reason}`)}</span>}
      </div>
      <h1 className="mt-2 text-2xl font-bold tracking-tight">{l.title}</h1>
      <p className="mt-1 text-sm text-muted-foreground">
        {l.category.name} · {l.region.name}
        {l.place && <> · {l.place}</>} · {l.owner?.display_name}
      </p>
      {l.images.length > 0 && <div className="mt-4"><Gallery images={l.images} /></div>}
      {l.description && <p className="mt-4 text-sm whitespace-pre-line">{l.description}</p>}
      <p className="mt-3 text-xs text-muted-foreground">{t('admin.privateHidden')}</p>
      {l.status !== 'removed' && (
        <a href={`/listings/${l.id}`} target="_blank" rel="noreferrer" className="mt-3 inline-flex items-center gap-1 text-sm text-primary hover:underline">
          {t('admin.openPublic')} <ExternalLink className="size-3.5" aria-hidden />
        </a>
      )}

      <div className="mt-6 flex flex-wrap gap-2">
        {l.status === 'removed' ? (
          <Button variant="outline" disabled={restore.isPending} onClick={() => restore.mutate(undefined, { onSuccess: () => toast.success(t('admin.restored')), onError: fail })}>
            <RotateCcw aria-hidden /> {t('admin.restore')}
          </Button>
        ) : (
          <Button variant="destructive" onClick={() => setRemoving(true)}>
            <Ban aria-hidden /> {t('admin.remove')}
          </Button>
        )}
        {open > 0 && l.status !== 'removed' && (
          <Button variant="outline" disabled={dismiss.isPending} onClick={() => dismiss.mutate(undefined, { onSuccess: () => toast.success(t('admin.dismissed')), onError: fail })}>
            <CheckCircle2 aria-hidden /> {t('admin.dismiss')}
          </Button>
        )}
      </div>

      <h2 className="mt-8 text-lg font-semibold">{t('admin.reportsCount', { count: reports.length })}</h2>
      <ul className="mt-3 space-y-2">
        {reports.map((r) => (
          <li key={r.id} className="rounded-xl border bg-card p-3 text-sm">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-medium">{t(`admin.reason_${r.reason}`)}</span>
              {r.reporter_id === null && <span className="rounded-full bg-amber-500/15 px-2 py-0.5 text-xs font-medium text-amber-700 dark:text-amber-300">{t('admin.autoFlag')}</span>}
              <span className="rounded-full bg-muted px-2 py-0.5 text-xs">{t(`admin.report${r.status[0].toUpperCase()}${r.status.slice(1)}` as 'admin.reportOpen')}</span>
              <span className="ml-auto text-xs text-muted-foreground">{formatDateTime(new Date(r.created_at), language)}</span>
            </div>
            {r.note && <p className="mt-1 text-muted-foreground">{r.note}</p>}
          </li>
        ))}
      </ul>
      {reports.length === 0 && <p className="mt-2 text-sm text-muted-foreground">{t('admin.reportsEmpty')}</p>}
      <p className="mt-6">
        <Link to={`/admin/audit?target_type=listing&target_id=${l.id}`} className={buttonVariants({ variant: 'link', className: 'px-0' })}>
          {t('admin.historyLink')}
        </Link>
      </p>
      <RemoveDialog id={id} open={removing} onOpenChange={setRemoving} />
    </section>
  )
}

function RemoveDialog({ id, open, onOpenChange }: { id: string; open: boolean; onOpenChange: (o: boolean) => void }) {
  const { t } = useTranslation()
  const m = useRemoveListing(id)
  const [reason, setReason] = useState<ListingReportReason>('scam')
  const [note, setNote] = useState('')
  return (
    <Shell
      open={open}
      onOpenChange={onOpenChange}
      title={t('admin.removeTitle')}
      lead={t('admin.removeLead')}
      action={t('admin.remove')}
      destructive
      busy={m.isPending}
      onConfirm={() =>
        m.mutate(
          { reason, note: note.trim() },
          { onSuccess: () => (onOpenChange(false), toast.success(t('admin.removed_done'))), onError: (e) => toast.error(e.message) },
        )
      }
    >
      <Choice name="remove-reason" label={t('admin.reasonLabel')} value={reason} onChange={setReason} options={REPORT_REASONS.map((r) => [r, t(`admin.reason_${r}`)])} />
      <Note id="remove-note" label={t('admin.removeNote')} value={note} onChange={setNote} rows={2} hint={t('admin.removeNoteHint')} />
    </Shell>
  )
}
