import { z } from 'zod'
import { toDateOnly } from '@/lib/format'
import type { ListingInput } from './types'

/** Mirrors backend validation (internal/listings/service.go). Messages are i18n keys. */
export const listingSchema = z.object({
  kind: z.enum(['lost', 'found']),
  title: z.string().trim().min(3, 'listings.form.titleRequired').max(120, 'listings.form.titleLong'),
  category: z.string().min(1, 'listings.form.chooseCategory'),
  description: z.string().trim().max(4000, 'listings.form.tooLong'),
  region: z.string().min(1, 'listings.form.chooseRegion'),
  place: z.string().trim().max(200, 'listings.form.tooLong'),
  occurred_on: z
    .string()
    .min(1, 'listings.form.dateRequired')
    .refine((v) => v <= toDateOnly(new Date()), 'listings.form.dateFuture'),
  color: z.string().trim().max(40, 'listings.form.tooLong'),
  brand: z.string().trim().max(60, 'listings.form.tooLong'),
  private_details: z.string().trim().max(2000, 'listings.form.tooLong'),
})

export type ListingFormValues = z.infer<typeof listingSchema>
export const LISTING_FIELDS = ['title', 'category', 'description', 'region', 'place', 'occurred_on', 'color', 'brand', 'private_details'] as const

export function toInput(v: ListingFormValues, withKind: boolean): ListingInput {
  return {
    ...(withKind ? { kind: v.kind } : {}),
    title: v.title.trim(),
    description: v.description.trim(),
    category: v.category,
    region: v.region,
    place: v.place.trim(),
    occurred_on: v.occurred_on,
    color: v.color.trim() || null,
    brand: v.brand.trim() || null,
    private_details: v.private_details.trim(),
  }
}
