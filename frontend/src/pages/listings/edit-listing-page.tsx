import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'
import { PageLoader } from '@/components/brand-loader'
import { SubmitButton } from '@/components/forms/submit-button'
import { DetailsFields, PrivateField } from '@/components/listings/listing-fields'
import { PhotoPicker, type PhotoItem } from '@/components/listings/photo-picker'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { buttonVariants } from '@/components/ui/button'
import { listingsApi, mediaUrl } from '@/features/listings/api'
import { listingKeys, useListing, useRemoveImage, useUpdateListing } from '@/features/listings/hooks'
import { LISTING_FIELDS, listingSchema, toInput, type ListingFormValues } from '@/features/listings/schema'
import type { Listing } from '@/features/listings/types'
import { applyServerErrors } from '@/lib/form-errors'
import { NotFoundPage } from '@/pages/not-found-page'

export function EditListingPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const { data, isPending, error } = useListing(id)
  if (isPending) return <PageLoader label={t('common.loadingEllipsis')} />
  if (error || !data) return <NotFoundPage />
  if (!data.is_owner || data.status === 'removed') return <Navigate to={`/listings/${data.id}`} replace />
  return <EditForm listing={data} />
}

function EditForm({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const qc = useQueryClient()
  const update = useUpdateListing(listing.id)
  const removeImage = useRemoveImage(listing.id)
  const [formError, setFormError] = useState<string | null>(null)
  const [uploading, setUploading] = useState<PhotoItem[]>([])

  const form = useForm<ListingFormValues>({
    resolver: zodResolver(listingSchema),
    mode: 'onTouched',
    defaultValues: {
      kind: listing.kind,
      title: listing.title,
      category: listing.category.slug,
      description: listing.description,
      region: listing.region.slug,
      place: listing.place,
      occurred_on: listing.occurred_on,
      color: listing.color ?? '',
      brand: listing.brand ?? '',
      private_details: listing.private_details ?? '',
    },
  })

  async function onSubmit(values: ListingFormValues) {
    setFormError(null)
    try {
      await update.mutateAsync(toInput(values, false))
      toast.success(t('listings.form.saved'))
      navigate(`/listings/${listing.id}`)
    } catch (err) {
      setFormError(applyServerErrors(err, form.setError, LISTING_FIELDS))
    }
  }

  async function upload(files: File[]) {
    const items = files.map((f) => ({ key: crypto.randomUUID(), src: URL.createObjectURL(f), busy: true, file: f }))
    setUploading((u) => [...u, ...items])
    for (const it of items) {
      try {
        const img = await listingsApi.addImage(listing.id, it.file)
        qc.setQueryData<Listing>(listingKeys.detail(listing.id), (l) => (l ? { ...l, images: [...l.images, img] } : l))
        toast.success(t('listings.form.photoAdded'))
      } catch (err) {
        toast.error(t('listings.form.uploadFailed', { error: (err as Error).message }))
      } finally {
        URL.revokeObjectURL(it.src)
        setUploading((u) => u.filter((x) => x.key !== it.key))
      }
    }
    void qc.invalidateQueries({ queryKey: ['listings', 'search'] })
  }

  const items: PhotoItem[] = [...listing.images.map((im) => ({ key: im.id, src: mediaUrl(im.thumb_url) })), ...uploading]

  return (
    <section className="mx-auto max-w-2xl animate-in px-4 py-8 fade-in duration-300 sm:px-6 md:py-12">
      <Link to={`/listings/${listing.id}`} className="inline-flex items-center gap-1.5 text-sm font-medium text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden /> {t('listings.detail.back')}
      </Link>
      <h1 className="mt-4 text-3xl font-bold tracking-tight">{t('listings.form.editTitle')}</h1>

      <div className="mt-8 space-y-3">
        <p className="font-semibold">{t('listings.form.photosLabel')}</p>
        <p className="text-sm text-muted-foreground">{t('listings.form.photosInstant')}</p>
        <PhotoPicker
          items={items}
          onPick={(files) => void upload(files)}
          onRemove={(key) =>
            removeImage.mutate(key, {
              onSuccess: () => toast.success(t('listings.form.photoRemoved')),
              onError: (e) => toast.error(e.message),
            })
          }
          disabled={removeImage.isPending}
        />
      </div>

      <form onSubmit={form.handleSubmit(onSubmit)} noValidate className="mt-10 space-y-8 border-t border-border pt-8">
        {formError && (
          <Alert variant="destructive" className="animate-shake">
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        )}
        <DetailsFields form={form} />
        <PrivateField form={form} />
        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link to={`/listings/${listing.id}`} className={buttonVariants({ variant: 'ghost', size: 'lg', className: 'h-11' })}>
            {t('listings.cancel')}
          </Link>
          <SubmitButton pending={update.isPending} pendingText={t('listings.form.saving')} className="sm:w-auto sm:px-8">
            {t('listings.form.save')}
          </SubmitButton>
        </div>
      </form>
    </section>
  )
}
