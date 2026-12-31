import { Scale } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'
import { Tabs } from '@/components/admin/admin-layout'
import { Note, Shell } from '@/components/claims/claim-dialogs'
import { EmptyState } from '@/components/empty-state'
import { KindBadge } from '@/components/listings/kind-badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useResolveAppeal, useStaffAppeals } from '@/features/admin/hooks'
import type { AppealStatus, StaffAppeal } from '@/features/admin/types'
import { useLanguage } from '@/i18n'
import { formatDateTime } from '@/lib/format'

/** Owners contesting removals. The moderator who removed a listing cannot decide its appeal. */
export function AdminAppealsPage() {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const [status, setStatus] = useState<AppealStatus>('open')
  const [page, setPage] = useState(1)
  const q = useStaffAppeals(status, page)
  const items = q.data?.items ?? []
  return (
    <section className="mx-auto max-w-5xl px-4 py-8 sm:px-6 md:py-12">
      <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
        <Scale className="size-7 text-primary" aria-hidden /> {t('appeal.queueTitle')}
      </h1>
      <p className="mt-2 text-muted-foreground">{t('appeal.queueLead')}</p>
      <div className="mt-6">
        <Tabs
          value={status}
          options={[
            ['open', t('appeal.tab_open')],
            ['accepted', t('appeal.tab_accepted')],
            ['rejected', t('appeal.tab_rejected')],
          ]}
          onChange={(v) => {
            setStatus(v)
            setPage(1)
          }}
        />
      </div>
      <ul className="mt-5 space-y-3">
        {q.isPending ? (
          Array.from({ length: 2 }, (_, i) => <Skeleton key={i} className="h-32 rounded-xl" />)
        ) : items.length === 0 ? (
          <EmptyState icon={Scale} title={t('appeal.queueEmpty')} />
        ) : (
          items.map((a) => (
            <li key={a.id} className="rounded-xl border bg-card p-4">
              <div className="flex flex-wrap items-center gap-2">
                <KindBadge kind={a.listing.kind} />
                <Link to={`/admin/listings/${a.listing.id}`} className="min-w-0 flex-1 truncate font-medium hover:underline">
                  {a.listing.title}
                </Link>
                {a.listing.removed_reason && <span className="text-sm text-destructive">{t(`admin.reason_${a.listing.removed_reason}`)}</span>}
                <span className="text-xs text-muted-foreground">{formatDateTime(new Date(a.created_at), language)}</span>
              </div>
              <p className="mt-3 whitespace-pre-wrap text-sm">{a.reason}</p>
              {a.evidence && (
                <p className="mt-2 whitespace-pre-wrap rounded-lg bg-muted/60 px-3 py-2 text-sm">
                  <span className="font-medium">{t('appeal.evidence')}: </span>
                  {a.evidence}
                </p>
              )}
              {a.status === 'open' ? <Decide appeal={a} /> : a.resolution && <p className="mt-2 text-sm text-muted-foreground">{a.resolution}</p>}
            </li>
          ))
        )}
      </ul>
      {q.data?.has_more && (
        <Button variant="outline" className="mt-3" onClick={() => setPage((n) => n + 1)} disabled={q.isFetching}>
          {t('listings.browse.loadMore')}
        </Button>
      )}
    </section>
  )
}

function Decide({ appeal }: { appeal: StaffAppeal }) {
  const { t } = useTranslation()
  const m = useResolveAppeal()
  const [outcome, setOutcome] = useState<'accepted' | 'rejected' | null>(null)
  const [note, setNote] = useState('')
  const needsNote = outcome === 'rejected' && note.trim().length < 10
  return (
    <div className="mt-3 flex flex-wrap gap-2">
      <Button size="sm" onClick={() => setOutcome('accepted')}>
        {t('appeal.accept')}
      </Button>
      <Button size="sm" variant="outline" onClick={() => setOutcome('rejected')}>
        {t('appeal.reject')}
      </Button>
      <Shell
        open={outcome !== null}
        onOpenChange={(o) => !o && setOutcome(null)}
        title={t(outcome === 'accepted' ? 'appeal.acceptTitle' : 'appeal.rejectTitle')}
        lead={t(outcome === 'accepted' ? 'appeal.acceptLead' : 'appeal.rejectLead')}
        action={t(outcome === 'accepted' ? 'appeal.accept' : 'appeal.reject')}
        destructive={outcome === 'rejected'}
        busy={m.isPending}
        disabled={needsNote}
        onConfirm={() =>
          outcome &&
          m.mutate(
            { id: appeal.id, outcome, note: note.trim() },
            {
              onSuccess: () => {
                toast.success(t('appeal.resolved'))
                setOutcome(null)
              },
              onError: (e) => toast.error(e.message),
            },
          )
        }
      >
        <Note id={`appeal-note-${appeal.id}`} label={t('appeal.note')} value={note} onChange={setNote} rows={3} max={1000} hint={t('appeal.noteHint')} />
      </Shell>
    </div>
  )
}
