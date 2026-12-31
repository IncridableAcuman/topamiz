import { ArrowLeft, Loader2, ScrollText, Search } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'
import { ClaimBody, ClaimTimeline, DisputeCard } from '@/components/claims/claim-body'
import { ClaimStatusBadge } from '@/components/claims/claim-status-badge'
import { EmptyState } from '@/components/empty-state'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { StaffChat } from '@/components/admin/staff-chat'
import { useInvestigate, useResolve, useStaffDispute } from '@/features/claims/hooks'
import { cn } from '@/lib/utils'

const OUTCOMES = ['upheld', 'overturned', 'dismissed'] as const

export function DisputeDetailPage() {
  const { t } = useTranslation()
  const { id = '' } = useParams()
  const q = useStaffDispute(id)
  const investigate = useInvestigate(id)
  const resolve = useResolve(id)
  const [outcome, setOutcome] = useState<(typeof OUTCOMES)[number]>('upheld')
  const [text, setText] = useState('')
  if (q.isPending) return <Skeleton className="mx-auto mt-10 h-96 max-w-5xl rounded-2xl" />
  if (!q.data) return <EmptyState icon={Search} title={t('claims.notFound')} />
  const { dispute: d, claim: c } = q.data
  const active = d.status === 'open' || d.status === 'investigating'
  return (
    <section className="mx-auto max-w-5xl space-y-6 px-4 py-8 sm:px-6 md:py-12">
      <Link to="/admin/disputes" className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {t('staff.back')}
      </Link>
      <p role="note" className="flex items-center gap-2 rounded-xl bg-lost-soft/60 px-4 py-3 text-sm text-lost">
        <ScrollText className="size-4" aria-hidden /> {t('staff.auditNotice')}
      </p>
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">{c.listing?.title}</h1>
          <p className="mt-1 flex items-center gap-2 text-sm text-muted-foreground">
            {t('staff.claimStatus')}: <ClaimStatusBadge status={c.status} />
          </p>
        </div>
        {d.status === 'open' && (
          <Button onClick={() => investigate.mutate(undefined, { onSuccess: () => toast.success(t('staff.investigating')), onError: (e) => toast.error(e.message) })} disabled={investigate.isPending}>
            {investigate.isPending && <Loader2 className="animate-spin" aria-hidden />}
            {t('staff.investigate')}
          </Button>
        )}
      </header>
      <DisputeCard dispute={d} />
      <ClaimBody claim={c} />
      <ClaimTimeline events={c.events} />
      {active && (
        <form
          className="space-y-4 rounded-2xl border bg-card p-5"
          onSubmit={(e) => {
            e.preventDefault()
            resolve.mutate({ outcome, resolution: text.trim() }, { onSuccess: () => toast.success(t('staff.resolved')), onError: (err) => toast.error(err.message) })
          }}
        >
          <h2 className="font-semibold">{t('staff.resolveTitle')}</h2>
          <div role="radiogroup" aria-label={t('staff.outcome')} className="grid gap-2">
            {OUTCOMES.map((o) => (
              <label key={o} className={cn('flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 text-sm', outcome === o ? 'border-primary bg-primary/5 font-medium' : 'border-border')}>
                <input type="radio" name="outcome" checked={outcome === o} onChange={() => setOutcome(o)} className="accent-primary" />
                {t(`staff.outcome_${o}`)}
              </label>
            ))}
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="resolution">{t('staff.resolution')}</Label>
            <Textarea id="resolution" rows={4} maxLength={2000} value={text} onChange={(e) => setText(e.target.value)} />
          </div>
          <Button type="submit" disabled={text.trim().length < 10 || resolve.isPending}>
            {resolve.isPending && <Loader2 className="animate-spin" aria-hidden />}
            {t('staff.resolve')}
          </Button>
        </form>
      )}
      <StaffChat claimId={c.id} />
    </section>
  )
}
