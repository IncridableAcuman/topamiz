import { ArrowLeft, Ban, Loader2, Lock, ShieldCheck, Sparkles } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { Button, buttonVariants } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useEligibility, useSubmitClaim } from '@/features/claims/hooks'
import { useListing } from '@/features/listings/hooks'
import { ApiError } from '@/lib/api'
import { cn } from '@/lib/utils'

const NO_LINK = ''

export function ClaimFormPage() {
  const { t } = useTranslation()
  const { id = '' } = useParams()
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const listing = useListing(id)
  const el = useEligibility(id)
  const submit = useSubmitClaim(id)
  const [answers, setAnswers] = useState<Record<number, string>>({})
  const [proof, setProof] = useState('')
  const [picked, setPicked] = useState<string | null>(null)
  const [honest, setHonest] = useState(false)
  const [tried, setTried] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (listing.isPending || el.isPending) {
    return (
      <section className="mx-auto max-w-2xl space-y-4 px-4 py-10 sm:px-6">
        <Skeleton className="h-8 w-56" />
        <Skeleton className="h-40 rounded-2xl" />
        <Skeleton className="h-60 rounded-2xl" />
      </section>
    )
  }
  if (listing.isError || el.isError || !listing.data || !el.data) {
    return (
      <section className="mx-auto max-w-2xl px-4 py-16 sm:px-6">
        <EmptyState icon={Ban} title={t('listings.detail.notFoundTitle')}>
          <Link to="/found" className={buttonVariants({ size: 'lg' })}>
            {t('nav.found')}
          </Link>
        </EmptyState>
      </section>
    )
  }
  const l = listing.data
  const e = el.data
  if (!e.can_claim) {
    return (
      <section className="mx-auto max-w-2xl px-4 py-16 sm:px-6">
        <EmptyState icon={Ban} title={t('claims.notAllowed')} hint={t(`claims.reason_${e.reason}` as never)}>
          <div className="flex flex-wrap justify-center gap-2">
            {e.open_claim_id && (
              <Link to={`/claims/${e.open_claim_id}`} className={buttonVariants({ size: 'lg' })}>
                {t('claims.viewMine')}
              </Link>
            )}
            <Link to={`/listings/${id}`} className={buttonVariants({ size: 'lg', variant: 'outline' })}>
              {t('listings.detail.back')}
            </Link>
          </div>
        </EmptyState>
      </section>
    )
  }

  const preferred = params.get('lost')
  const lost = picked ?? (e.lost_listings.some((o) => o.id === preferred) ? preferred! : (e.lost_listings[0]?.id ?? NO_LINK))
  const missing = e.questions.map((_, i) => !(answers[i] ?? '').trim())
  const proofShort = proof.trim().length < 20
  const invalid = missing.some(Boolean) || proofShort || !honest

  async function onSubmit(ev: React.FormEvent) {
    ev.preventDefault()
    setTried(true)
    setError(null)
    if (invalid) return
    try {
      const c = await submit.mutateAsync({
        answers: e.questions.map((_, i) => answers[i].trim()),
        proof: proof.trim(),
        ...(lost ? { lost_listing_id: lost } : {}),
      })
      navigate(`/claims/${c.id}`, { replace: true })
    } catch (err) {
      setError(err instanceof ApiError ? err.message : String(err))
    }
  }

  return (
    <section className="mx-auto max-w-2xl animate-in px-4 py-8 fade-in slide-in-from-bottom-2 duration-500 sm:px-6 md:py-12">
      <Link to={`/listings/${id}`} className="mb-6 inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {l.title}
      </Link>
      <h1 className="text-3xl font-bold tracking-tight">{t('claims.formTitle')}</h1>
      <p className="mt-2 flex items-start gap-2 text-muted-foreground">
        <Lock className="mt-1 size-4 shrink-0 text-primary" aria-hidden /> {t('claims.formLead')}
      </p>

      <form onSubmit={onSubmit} noValidate className="mt-8 space-y-6">
        <fieldset className="space-y-4 rounded-2xl border bg-card p-5">
          <legend className="px-1 text-sm font-semibold">{t('claims.questionsTitle')}</legend>
          {e.questions.length === 0 ? (
            <p className="text-sm text-muted-foreground">{t('claims.questionsNone')}</p>
          ) : (
            e.questions.map((q, i) => (
              <div key={i} className="space-y-1.5">
                <Label htmlFor={`answer-${i}`}>
                  {i + 1}. {q}
                </Label>
                <Textarea
                  id={`answer-${i}`}
                  rows={2}
                  maxLength={500}
                  value={answers[i] ?? ''}
                  placeholder={t('claims.answerPlaceholder')}
                  aria-invalid={tried && missing[i]}
                  onChange={(ev) => setAnswers((a) => ({ ...a, [i]: ev.target.value }))}
                />
                {tried && missing[i] && <p className="text-xs text-destructive">{t('claims.required')}</p>}
              </div>
            ))
          )}
        </fieldset>

        <div className="space-y-1.5">
          <Label htmlFor="proof">{t('claims.proof')}</Label>
          <p id="proof-hint" className="text-xs text-muted-foreground">
            {t('claims.proofHint')}
          </p>
          <Textarea
            id="proof"
            rows={5}
            maxLength={2000}
            value={proof}
            placeholder={t('claims.proofPlaceholder')}
            aria-describedby="proof-hint"
            aria-invalid={tried && proofShort}
            onChange={(ev) => setProof(ev.target.value)}
          />
          <div className="flex justify-between text-xs">
            <span className="text-destructive">{tried && proofShort ? t('claims.proofShort') : ''}</span>
            <span className="tabular-nums text-muted-foreground">{proof.trim().length} / 2000</span>
          </div>
        </div>

        {e.lost_listings.length > 0 && (
          <fieldset className="space-y-2">
            <legend className="text-sm font-medium">{t('claims.lostListing')}</legend>
            <p className="text-xs text-muted-foreground">{t('claims.lostListingHint')}</p>
            {[...e.lost_listings, { id: NO_LINK, title: t('claims.lostNone'), score: null }].map((o) => (
              <label
                key={o.id || 'none'}
                className={cn(
                  'flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 text-sm transition',
                  lost === o.id ? 'border-primary bg-primary/5 font-medium' : 'border-border hover:border-primary/40',
                )}
              >
                <input type="radio" name="lost-listing" checked={lost === o.id} onChange={() => setPicked(o.id)} className="accent-primary" />
                <span className="flex-1 truncate">{o.title}</span>
                {o.score != null && (
                  <span className="inline-flex items-center gap-1 rounded-full border border-dashed border-primary/50 px-2 py-0.5 text-xs text-primary">
                    <Sparkles className="size-3" aria-hidden /> {t('matching.score', { score: o.score })}
                  </span>
                )}
              </label>
            ))}
          </fieldset>
        )}

        <label className={cn('flex items-start gap-3 rounded-xl border p-4 text-sm', tried && !honest ? 'border-destructive' : 'border-border')}>
          <input type="checkbox" checked={honest} onChange={(ev) => setHonest(ev.target.checked)} className="mt-0.5 accent-primary" />
          <span>
            <ShieldCheck className="mr-1 inline size-4 text-primary" aria-hidden />
            {t('claims.honesty')}
          </span>
        </label>

        {error && (
          <p role="alert" className="rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive">
            {error}
          </p>
        )}
        <Button type="submit" size="lg" className="h-11 w-full" disabled={submit.isPending}>
          {submit.isPending && <Loader2 className="animate-spin" aria-hidden />}
          {t('claims.submit')}
        </Button>
      </form>
    </section>
  )
}
