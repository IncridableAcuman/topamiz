import { Inbox, Loader2, ShieldQuestion } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { useEligibility, useListingClaims, useListingQuestions, useSetQuestions } from '@/features/claims/hooks'
import type { Listing } from '@/features/listings/types'
import { ClaimCard } from './claim-card'
import { QuestionsEditor } from './questions-editor'
import { cleanQuestions } from '@/features/claims/types'

/** Visitor CTA on a found listing: "This is mine" → claim form. */
export function ClaimCta({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const signedIn = useAuthStore((s) => s.status === 'authenticated')
  const el = useEligibility(listing.id, signedIn)
  if (!signedIn) {
    return (
      <>
        <Link to={`/login?next=${encodeURIComponent(`/listings/${listing.id}/claim`)}`} className={buttonVariants({ size: 'lg', className: 'h-11 w-full' })}>
          {t('claims.cta')}
        </Link>
        <p className="mt-3 text-center text-xs text-muted-foreground">{t('claims.ctaLogin')}</p>
      </>
    )
  }
  if (el.isPending) return <Skeleton className="h-11 w-full rounded-lg" />
  const e = el.data
  if (e?.open_claim_id) {
    return (
      <>
        <Link to={`/claims/${e.open_claim_id}`} className={buttonVariants({ size: 'lg', variant: 'outline', className: 'h-11 w-full' })}>
          {t('claims.viewMine')}
        </Link>
        <p className="mt-3 text-center text-xs text-muted-foreground">{t('claims.reason_claim_exists')}</p>
      </>
    )
  }
  if (e && !e.can_claim) {
    return (
      <>
        <Button size="lg" className="h-11 w-full" disabled>
          {t('claims.cta')}
        </Button>
        <p className="mt-3 text-center text-xs text-muted-foreground">{t(`claims.reason_${e.reason}` as never)}</p>
      </>
    )
  }
  return (
    <>
      <Link to={`/listings/${listing.id}/claim`} className={buttonVariants({ size: 'lg', className: 'h-11 w-full' })}>
        <ShieldQuestion aria-hidden /> {t('claims.cta')}
      </Link>
      <p className="mt-3 text-center text-xs text-muted-foreground">{t('claims.ctaHint')}</p>
    </>
  )
}

/** Finder's panel on their found listing: verification questions + claims. */
export function ListingClaimsPanel({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const questions = useListingQuestions(listing.id, true)
  const claims = useListingClaims(listing.id, true)
  return (
    <section aria-labelledby="claims-title" className="mt-12 grid gap-6 lg:grid-cols-2">
      <div>
        <h2 id="claims-title" className="flex items-center gap-2 text-xl font-bold tracking-tight">
          <Inbox className="size-5 text-primary" aria-hidden /> {t('claims.sectionTitle')}
        </h2>
        <div className="mt-4 space-y-3">
          {claims.isPending ? (
            <Skeleton className="h-20 rounded-xl" />
          ) : (claims.data ?? []).length === 0 ? (
            <p className="rounded-xl border border-dashed p-5 text-sm text-muted-foreground">{t('claims.sectionEmpty')}</p>
          ) : (
            claims.data!.map((c) => <ClaimCard key={c.id} claim={c} />)
          )}
        </div>
      </div>
      {questions.isPending ? <Skeleton className="h-48 rounded-2xl" /> : <QuestionsSetup listingId={listing.id} initial={questions.data ?? []} />}
    </section>
  )
}

function QuestionsSetup({ listingId, initial }: { listingId: string; initial: string[] }) {
  const { t } = useTranslation()
  const save = useSetQuestions(listingId)
  const [qs, setQs] = useState<string[]>(initial)
  const clean = cleanQuestions(qs)
  const dirty = clean.join('\n') !== initial.join('\n')
  return (
    <div className="rounded-2xl border border-primary/30 bg-primary/5 p-5">
      <h3 className="flex items-center gap-2 font-semibold">
        <ShieldQuestion className="size-4 text-primary" aria-hidden /> {t('claims.setupTitle')}
      </h3>
      <p className="mt-1 text-sm text-muted-foreground">{t('claims.setupLead')}</p>
      <div className="mt-4">
        {qs.length === 0 && <p className="mb-3 text-sm italic text-muted-foreground">{t('claims.setupEmpty')}</p>}
        <QuestionsEditor value={qs} onChange={setQs} max={5} placeholder={t('claims.setupPlaceholder')} idPrefix="setup" />
      </div>
      <p className="mt-3 text-xs text-muted-foreground">{t('claims.setupHint')}</p>
      <Button
        className="mt-4"
        disabled={!dirty || save.isPending || clean.some((q) => q.length < 5)}
        onClick={() => save.mutate(clean, { onSuccess: (d) => (setQs(d.questions), toast.success(t('claims.setupSaved'))), onError: (e) => toast.error(e.message) })}
      >
        {save.isPending && <Loader2 className="animate-spin" aria-hidden />}
        {t('claims.setupSave')}
      </Button>
    </div>
  )
}
