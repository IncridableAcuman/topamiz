import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, ArrowRight, Check, HandHeart, MailWarning, SearchCheck } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useNavigate, useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { SubmitButton } from '@/components/forms/submit-button'
import { DetailsFields, PrivateField } from '@/components/listings/listing-fields'
import { QuestionsEditor } from '@/components/claims/questions-editor'
import { cleanQuestions } from '@/features/claims/types'
import { setQuestions } from '@/features/claims/hooks'
import { PhotoPicker, type PhotoItem } from '@/components/listings/photo-picker'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/features/auth/store'
import { listingsApi } from '@/features/listings/api'
import { listingKeys, useCreateListing } from '@/features/listings/hooks'
import { LISTING_FIELDS, listingSchema, toInput, type ListingFormValues } from '@/features/listings/schema'
import type { ListingKind } from '@/features/listings/types'
import { toDateOnly } from '@/lib/format'
import { applyServerErrors } from '@/lib/form-errors'
import { cn } from '@/lib/utils'
import { ResendButton } from '@/pages/auth/verify-email-page'

const STEPS = ['stepKind', 'stepDetails', 'stepVerify', 'stepPhotos'] as const
const DETAIL_FIELDS = ['title', 'category', 'description', 'region', 'place', 'occurred_on', 'color', 'brand'] as const

type Local = PhotoItem & { file: File }

export function PostListingPage() {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)!
  const [params] = useSearchParams()
  const preset = params.get('kind')
  const initialKind: ListingKind | null = preset === 'lost' || preset === 'found' ? preset : null

  if (!user.email_verified) {
    return (
      <section className="mx-auto max-w-xl px-4 py-16 text-center sm:px-6">
        <span className="mx-auto grid size-14 animate-pop place-items-center rounded-2xl bg-lost-soft text-lost">
          <MailWarning className="size-6" aria-hidden />
        </span>
        <h1 className="mt-5 text-2xl font-bold">{t('listings.form.verifyFirstTitle')}</h1>
        <p className="mt-2 text-muted-foreground">{t('listings.form.verifyFirstHint')}</p>
        <ResendButton />
      </section>
    )
  }
  return <Wizard initialKind={initialKind} />
}

function Wizard({ initialKind }: { initialKind: ListingKind | null }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const create = useCreateListing()
  const qc = useQueryClient()
  const [step, setStep] = useState(initialKind ? 1 : 0)
  const [photos, setPhotos] = useState<Local[]>([])
  const [progress, setProgress] = useState<{ done: number; total: number } | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const top = useRef<HTMLDivElement>(null)

  const [today] = useState(() => toDateOnly(new Date()))
  const form = useForm<ListingFormValues>({
    resolver: zodResolver(listingSchema),
    mode: 'onTouched',
    defaultValues: {
      kind: initialKind ?? 'lost',
      title: '',
      category: '',
      description: '',
      region: '',
      place: '',
      occurred_on: today,
      color: '',
      brand: '',
      private_details: '',
    },
  })
  const kind = useWatch({ control: form.control, name: 'kind' })
  const [questions, setQuestionList] = useState<string[]>([])

  // Free preview blobs when leaving the page.
  const photosRef = useRef(photos)
  useEffect(() => {
    photosRef.current = photos
  }, [photos])
  useEffect(() => () => photosRef.current.forEach((p) => URL.revokeObjectURL(p.src)), [])

  const goto = (n: number) => {
    setStep(n)
    top.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
  async function next() {
    if (step === 1 && !(await form.trigger(DETAIL_FIELDS))) return
    if (step === 2 && !(await form.trigger('private_details'))) return
    goto(step + 1)
  }

  const busy = create.isPending || progress !== null

  async function onSubmit(values: ListingFormValues) {
    setFormError(null)
    let listing
    try {
      listing = await create.mutateAsync(toInput(values, true))
    } catch (err) {
      const msg = applyServerErrors(err, form.setError, LISTING_FIELDS)
      const bad = Object.keys(form.formState.errors)
      if (bad.some((f) => (DETAIL_FIELDS as readonly string[]).includes(f))) goto(1)
      else if (bad.includes('private_details')) goto(2)
      setFormError(msg)
      return
    }
    // The listing exists now; questions and photos are best-effort.
    const qs = cleanQuestions(questions)
    if (listing.kind === 'found' && qs.length) {
      try {
        await setQuestions(listing.id, qs)
      } catch (err) {
        toast.error((err as Error).message)
      }
    }
    if (photos.length) {
      setProgress({ done: 0, total: photos.length })
      for (const [i, p] of photos.entries()) {
        setPhotos((cur) => cur.map((x) => (x.key === p.key ? { ...x, busy: true } : x)))
        try {
          await listingsApi.addImage(listing.id, p.file)
        } catch (err) {
          toast.error(t('listings.form.uploadFailed', { error: (err as Error).message }))
        }
        setProgress({ done: i + 1, total: photos.length })
      }
      // The cached listing predates its photos.
      await qc.invalidateQueries({ queryKey: listingKeys.detail(listing.id) })
      void qc.invalidateQueries({ queryKey: ['listings'] })
    }
    toast.success(t('listings.form.published'))
    navigate(`/listings/${listing.id}`, { replace: true })
  }

  return (
    <section ref={top} className="mx-auto max-w-2xl scroll-mt-20 px-4 py-8 sm:px-6 md:py-12">
      <header>
        <h1 className="text-3xl font-bold tracking-tight">{t('listings.form.postTitle')}</h1>
        <p className="mt-1.5 text-muted-foreground">{t('listings.form.postLead')}</p>
      </header>

      <ol aria-label={t('listings.form.steps')} className="mt-8 grid grid-cols-4 gap-2">
        {STEPS.map((s, i) => (
          <li key={s} aria-current={i === step ? 'step' : undefined}>
            <div className={cn('h-1.5 overflow-hidden rounded-full bg-muted')}>
              <div className={cn('h-full rounded-full bg-primary transition-all duration-500', i < step ? 'w-full' : i === step ? 'w-1/2' : 'w-0')} />
            </div>
            <p className={cn('mt-2 hidden items-center gap-1 text-xs font-medium sm:flex', i <= step ? 'text-foreground' : 'text-muted-foreground')}>
              {i < step && <Check className="size-3.5 text-primary" aria-hidden />}
              {t(`listings.form.${s}`)}
            </p>
          </li>
        ))}
      </ol>
      <p className="mt-2 text-xs text-muted-foreground sm:hidden">
        {t('listings.form.stepOf', { n: step + 1, total: STEPS.length })} · {t(`listings.form.${STEPS[step]}`)}
      </p>

      <form
        noValidate
        onSubmit={(e) => {
          // Enter on an earlier step advances instead of publishing.
          if (step < STEPS.length - 1) {
            e.preventDefault()
            if (step > 0) void next()
            return
          }
          void form.handleSubmit(onSubmit)(e)
        }} className="mt-8">
        {formError && (
          <Alert variant="destructive" className="mb-6 animate-shake">
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        )}
        <div key={step} className="animate-in fade-in slide-in-from-right-4 duration-300">
          {step === 0 && (
            <fieldset>
              <legend className="mb-4 text-lg font-semibold">{t('listings.form.kindQuestion')}</legend>
              <div className="grid gap-3 sm:grid-cols-2">
                {(['lost', 'found'] as const).map((k) => {
                  const Icon = k === 'lost' ? SearchCheck : HandHeart
                  const on = kind === k
                  return (
                    <button
                      key={k}
                      type="button"
                      aria-pressed={on}
                      onClick={() => {
                        form.setValue('kind', k)
                        goto(1)
                      }}
                      className={cn(
                        'group flex flex-col items-start gap-3 rounded-2xl border-2 p-5 text-left transition-all hover:-translate-y-0.5 hover:shadow-md',
                        on ? (k === 'lost' ? 'border-lost bg-lost-soft/50' : 'border-found bg-found-soft/50') : 'border-border bg-card',
                      )}
                    >
                      <span className={cn('grid size-11 place-items-center rounded-xl transition-transform group-hover:scale-110', k === 'lost' ? 'bg-lost-soft text-lost' : 'bg-found-soft text-found')}>
                        <Icon className="size-5" aria-hidden />
                      </span>
                      <span className="font-semibold">{t(k === 'lost' ? 'listings.form.kindLostTitle' : 'listings.form.kindFoundTitle')}</span>
                      <span className="text-sm text-muted-foreground">{t(k === 'lost' ? 'listings.form.kindLostHint' : 'listings.form.kindFoundHint')}</span>
                    </button>
                  )
                })}
              </div>
            </fieldset>
          )}
          {step === 1 && <DetailsFields form={form} />}
          {step === 2 && (
            <>
              <PrivateField form={form} />
              {kind === 'found' && (
                <div className="mt-4 rounded-xl border border-primary/25 bg-primary/5 p-4 sm:p-5">
                  <p className="font-semibold">{t('claims.setupTitle')}</p>
                  <p className="mb-3 mt-1 text-sm text-muted-foreground">{t('claims.setupLead')}</p>
                  <QuestionsEditor value={questions} onChange={setQuestionList} max={5} placeholder={t('claims.setupPlaceholder')} idPrefix="wizard-q" />
                  <p className="mt-3 text-xs text-muted-foreground">{t('claims.setupHint')}</p>
                </div>
              )}
            </>
          )}
          {step === 3 && (
            <div>
              <p className="mb-3 font-semibold">
                {t('listings.form.photosLabel')} <span className="font-normal text-muted-foreground">{t('listings.form.optional')}</span>
              </p>
              <PhotoPicker
                items={photos}
                disabled={busy}
                onPick={(files) =>
                  setPhotos((cur) => [...cur, ...files.map((file) => ({ key: crypto.randomUUID(), src: URL.createObjectURL(file), file }))])
                }
                onRemove={(key) =>
                  setPhotos((cur) => {
                    const gone = cur.find((p) => p.key === key)
                    if (gone) URL.revokeObjectURL(gone.src)
                    return cur.filter((p) => p.key !== key)
                  })
                }
              />
            </div>
          )}
        </div>

        {step > 0 && (
          <div className="mt-8 flex flex-col-reverse gap-3 border-t border-border pt-6 sm:flex-row sm:justify-between">
            <Button type="button" variant="ghost" size="lg" className="h-11" onClick={() => goto(step - 1)} disabled={busy}>
              <ArrowLeft aria-hidden /> {t('listings.form.back')}
            </Button>
            {step < STEPS.length - 1 ? (
              <Button type="submit" size="lg" className="h-11 px-6">
                {t('listings.form.next')} <ArrowRight aria-hidden />
              </Button>
            ) : (
              <SubmitButton
                pending={busy}
                pendingText={progress ? t('listings.form.uploading', progress) : t('listings.form.publishing')}
                className="sm:w-auto sm:px-8"
              >
                {t('listings.form.submit')}
              </SubmitButton>
            )}
          </div>
        )}
      </form>
    </section>
  )
}
