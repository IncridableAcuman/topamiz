import { EyeOff, ShieldAlert } from 'lucide-react'
import { useState } from 'react'
import { useWatch, type UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { nameIn, useCategories, useRegions } from '@/features/catalog/catalog'
import type { ListingFormValues } from '@/features/listings/schema'
import { useLanguage } from '@/i18n'
import { toDateOnly } from '@/lib/format'
import { cn } from '@/lib/utils'

type Form = UseFormReturn<ListingFormValues>

const selectCls =
  'h-10 w-full rounded-lg border border-input bg-transparent px-3 text-sm outline-none transition focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 dark:bg-input/30'

function Optional() {
  const { t } = useTranslation()
  return <span className="font-normal text-muted-foreground"> {t('listings.form.optional')}</span>
}

export function DetailsFields({ form }: { form: Form }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const { data: categories = [] } = useCategories()
  const { data: regions = [] } = useRegions()
  const { register, formState, control } = form
  const e = formState.errors
  const [kind, categorySlug] = useWatch({ control, name: ['kind', 'category'] })
  const category = categories.find((c) => c.slug === categorySlug)
  const [today] = useState(() => toDateOnly(new Date()))

  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field id="title" label={t('listings.form.title')} error={e.title?.message} className="sm:col-span-2">
        <Input
          id="title"
          maxLength={120}
          autoFocus
          placeholder={t(kind === 'lost' ? 'listings.form.titlePlaceholderLost' : 'listings.form.titlePlaceholderFound')}
          aria-invalid={!!e.title}
          aria-describedby={describedBy('title', e.title?.message)}
          {...register('title')}
        />
      </Field>
      <Field id="category" label={t('listings.form.category')} error={e.category?.message}>
        <select id="category" className={selectCls} aria-invalid={!!e.category} aria-describedby={describedBy('category', e.category?.message)} {...register('category')}>
          <option value="">{t('listings.form.chooseCategory')}</option>
          {categories.map((c) => (
            <option key={c.slug} value={c.slug}>
              {nameIn(c.names, language)}
            </option>
          ))}
        </select>
      </Field>
      <Field id="occurred_on" label={t(kind === 'lost' ? 'listings.form.dateLost' : 'listings.form.dateFound')} error={e.occurred_on?.message}>
        <Input
          id="occurred_on"
          type="date"
          max={today}
          aria-invalid={!!e.occurred_on}
          aria-describedby={describedBy('occurred_on', e.occurred_on?.message)}
          {...register('occurred_on')}
        />
      </Field>
      {category?.sensitive && kind === 'found' && (
        <p className="flex animate-in gap-2 rounded-lg border border-lost/30 bg-lost-soft/60 p-3 text-sm fade-in slide-in-from-top-1 sm:col-span-2">
          <ShieldAlert className="mt-0.5 size-4 shrink-0 text-lost" aria-hidden /> {t('listings.form.sensitiveWarning')}
        </p>
      )}
      <Field id="region" label={t('listings.form.region')} error={e.region?.message}>
        <select id="region" className={selectCls} aria-invalid={!!e.region} aria-describedby={describedBy('region', e.region?.message)} {...register('region')}>
          <option value="">{t('listings.form.chooseRegion')}</option>
          {regions.map((r) => (
            <option key={r.slug} value={r.slug}>
              {nameIn(r.names, language)}
            </option>
          ))}
        </select>
      </Field>
      <Field id="place" label={t('listings.form.place')} error={e.place?.message}>
        <Input id="place" maxLength={200} placeholder={t('listings.form.placePlaceholder')} aria-invalid={!!e.place} {...register('place')} />
      </Field>
      <Field id="color" label={t('listings.form.color')} error={e.color?.message}>
        <Input id="color" maxLength={40} placeholder={t('listings.form.colorPlaceholder')} aria-invalid={!!e.color} {...register('color')} />
      </Field>
      <Field id="brand" label={t('listings.form.brand')} error={e.brand?.message}>
        <Input id="brand" maxLength={60} placeholder={t('listings.form.brandPlaceholder')} aria-invalid={!!e.brand} {...register('brand')} />
      </Field>
      <Field
        id="description"
        label={t('listings.form.description')}
        error={e.description?.message}
        hint={t('listings.form.descriptionHint')}
        className="sm:col-span-2"
      >
        <Textarea
          id="description"
          rows={5}
          maxLength={4000}
          aria-invalid={!!e.description}
          aria-describedby={describedBy('description', e.description?.message, true)}
          {...register('description')}
        />
      </Field>
    </div>
  )
}

export function PrivateField({ form, className }: { form: Form; className?: string }) {
  const { t } = useTranslation()
  const e = form.formState.errors
  const kind = useWatch({ control: form.control, name: 'kind' })
  return (
    <div className={cn('rounded-xl border border-primary/25 bg-primary/5 p-4 sm:p-5', className)}>
      <div className="mb-3 flex items-start gap-3">
        <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary text-primary-foreground">
          <EyeOff className="size-4" aria-hidden />
        </span>
        <div>
          <p className="font-semibold">
            {t('listings.form.privateLabel')}
            <Optional />
          </p>
          <p className="mt-1 text-sm text-muted-foreground">{t(kind === 'lost' ? 'listings.form.privateHintLost' : 'listings.form.privateHintFound')}</p>
        </div>
      </div>
      <Field id="private_details" label={t('listings.form.privateBadge')} error={e.private_details?.message}>
        <Textarea
          id="private_details"
          rows={4}
          maxLength={2000}
          className="bg-card"
          placeholder={t('listings.form.privatePlaceholder')}
          aria-invalid={!!e.private_details}
          aria-describedby={describedBy('private_details', e.private_details?.message)}
          {...form.register('private_details')}
        />
      </Field>
    </div>
  )
}
