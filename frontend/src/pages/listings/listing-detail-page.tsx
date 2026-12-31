import { AlertTriangle, ArrowLeft, BadgeCheck, CalendarDays, EyeOff, FileQuestion, Lock, MapPin, MessageCircleOff, ShieldCheck, Tag } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { Gallery } from '@/components/listings/gallery'
import { KindBadge } from '@/components/listings/kind-badge'
import { ListingOwnerActions } from '@/components/listings/listing-actions'
import { AppealPanel } from '@/components/listings/appeal-panel'
import { ReportListing } from '@/components/listings/report-listing'
import { StatusBadge } from '@/components/listings/status-badge'
import { ListingMatches, SimilarListings } from '@/components/matching/listing-matches'
import { ClaimCta, ListingClaimsPanel } from '@/components/claims/listing-claims'
import { displayStatus } from '@/features/listings/status'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { avatarSrc, initials } from '@/features/auth/avatar'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { nameIn } from '@/features/catalog/catalog'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { useListing } from '@/features/listings/hooks'
import type { Listing } from '@/features/listings/types'
import { useLanguage } from '@/i18n'
import { ApiError } from '@/lib/api'
import { formatDate, parseDateOnly } from '@/lib/format'
import { cn } from '@/lib/utils'

export function ListingDetailPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const { data: listing, isPending, error, refetch } = useListing(id)

  if (isPending) return <DetailSkeleton />
  if (error || !listing) {
    const missing = error instanceof ApiError && (error.status === 404 || error.status === 400)
    return (
      <section className="mx-auto max-w-3xl px-4 py-16 sm:px-6">
        <EmptyState icon={FileQuestion} title={missing ? t('listings.detail.notFoundTitle') : t('listings.browse.loadError')} hint={missing ? t('listings.detail.notFoundHint') : undefined}>
          {missing ? (
            <Link to="/" className={buttonVariants({ size: 'lg' })}>
              {t('common.backHome')}
            </Link>
          ) : (
            <Button size="lg" variant="outline" onClick={() => refetch()}>
              {t('common.retry')}
            </Button>
          )}
        </EmptyState>
      </section>
    )
  }
  return <ListingView listing={listing} />
}

function ListingView({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const navigate = useNavigate()
  const status = displayStatus(listing)
  const lost = listing.kind === 'lost'
  const date = (s: string) => formatDate(new Date(s), language)

  return (
    <section className="mx-auto max-w-6xl animate-in px-4 py-8 fade-in slide-in-from-bottom-2 duration-500 sm:px-6 md:py-12">
      <button
        type="button"
        onClick={() => (window.history.length > 1 ? navigate(-1) : navigate(`/${listing.kind}`))}
        className="inline-flex items-center gap-1.5 text-sm font-medium text-muted-foreground transition hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden /> {t('listings.detail.back')}
      </button>

      {status === 'removed' && listing.is_owner && listing.removed_reason ? (
        <div role="status" className="mt-5 flex items-start gap-3 rounded-xl border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm">
          <AlertTriangle className="mt-0.5 size-4 shrink-0 text-destructive" aria-hidden />
          <div>
            <p className="font-medium">{t('admin.removedOwnerTitle', { reason: t(`admin.reason_${listing.removed_reason}`) })}</p>
            {listing.removed_note && <p className="mt-1 text-muted-foreground">{listing.removed_note}</p>}
            <p className="mt-1 text-xs text-muted-foreground">{t('admin.removedOwnerHint')}</p>
            <AppealPanel listing={listing} />
          </div>
        </div>
      ) : (
        status !== 'active' && (
          <div role="status" className="mt-5 flex items-center gap-3 rounded-xl border border-border bg-muted/60 px-4 py-3 text-sm">
            <AlertTriangle className="size-4 shrink-0 text-muted-foreground" aria-hidden />
            {t(`listings.detail.${status}Banner`)}
          </div>
        )
      )}

      <div className="mt-6 grid gap-8 lg:grid-cols-[minmax(0,1fr)_360px]">
        <div className="min-w-0 space-y-8">
          {listing.images.length > 0 ? (
            <Gallery images={listing.images} />
          ) : (
            <div className={cn('grid aspect-[16/9] place-items-center rounded-2xl border border-border', lost ? 'bg-lost-soft/60' : 'bg-found-soft/60')}>
              {listing.images_hidden ? (
                <div className="flex max-w-sm flex-col items-center gap-3 px-6 text-center text-sm text-muted-foreground">
                  <Lock className="size-10" strokeWidth={1.5} aria-hidden />
                  {t('listings.detail.hiddenPhotos')}
                </div>
              ) : (
                <CategoryIcon icon={listing.category.icon} className={cn('size-20', lost ? 'text-lost/60' : 'text-found/60')} strokeWidth={1.25} aria-hidden />
              )}
            </div>
          )}

          <div>
            <div className="flex flex-wrap items-center gap-2">
              <KindBadge kind={listing.kind} />
              <StatusBadge listing={listing} />
            </div>
            <h1 className="mt-3 text-2xl font-bold tracking-tight [overflow-wrap:anywhere] md:text-3xl">{listing.title}</h1>
            <p className="mt-2 text-sm text-muted-foreground">
              {t('listings.detail.posted', { date: date(listing.created_at) })}
              {status === 'active' && <> · {t('listings.detail.activeUntil', { date: date(listing.expires_at) })}</>}
            </p>
          </div>

          <dl className="grid gap-px overflow-hidden rounded-xl border border-border bg-border sm:grid-cols-2 sm:[&>*:last-child:nth-child(odd)]:col-span-2">
            <Fact icon={<CategoryIcon icon={listing.category.icon} />} label={t('listings.detail.category')} value={nameIn(listing.category.names, language)} />
            <Fact icon={<MapPin />} label={t('listings.detail.region')} value={nameIn(listing.region.names, language)} />
            {listing.place && <Fact icon={<MapPin />} label={t('listings.detail.place')} value={listing.place} />}
            <Fact
              icon={<CalendarDays />}
              label={t(lost ? 'listings.detail.dateLost' : 'listings.detail.dateFound')}
              value={formatDate(parseDateOnly(listing.occurred_on), language)}
            />
            {listing.color && <Fact icon={<Tag />} label={t('listings.detail.color')} value={listing.color} />}
            {listing.brand && <Fact icon={<Tag />} label={t('listings.detail.brand')} value={listing.brand} />}
          </dl>

          <div>
            <h2 className="text-lg font-semibold">{t('listings.detail.description')}</h2>
            <p className="mt-2 whitespace-pre-line leading-relaxed text-foreground/90 [overflow-wrap:anywhere]">
              {listing.description || <span className="text-muted-foreground">{t('listings.detail.noDescription')}</span>}
            </p>
          </div>
        </div>

        <aside className="space-y-4 lg:sticky lg:top-24 lg:self-start">
          {listing.is_owner ? (
            <div className="space-y-4 rounded-2xl border border-primary/30 bg-primary/5 p-5">
              <p className="text-sm font-semibold text-primary">{t('listings.detail.ownerBanner')}</p>
              <ListingOwnerActions listing={listing} />
              <div className="rounded-xl border border-border bg-card p-4">
                <p className="flex items-center gap-2 text-sm font-semibold">
                  <EyeOff className="size-4 text-primary" aria-hidden /> {t('listings.detail.privateTitle')}
                </p>
                <p className="mt-1 text-xs text-muted-foreground">{t('listings.detail.privateHint')}</p>
                <p className={cn('mt-3 whitespace-pre-line text-sm [overflow-wrap:anywhere]', !listing.private_details && 'text-muted-foreground italic')}>
                  {listing.private_details || t('listings.detail.privateEmpty')}
                </p>
              </div>
            </div>
          ) : (
            status === 'active' && (
              <div className="rounded-2xl border border-border bg-card p-5 shadow-xs">
                {lost ? (
                  <>
                    <Link to="/post?kind=found" className={buttonVariants({ size: 'lg', className: 'h-11 w-full' })}>
                      {t('listings.detail.ctaLost')}
                    </Link>
                    <p className="mt-3 text-center text-xs text-muted-foreground">{t('claims.ctaLostHint')}</p>
                  </>
                ) : (
                  <ClaimCta listing={listing} />
                )}
              </div>
            )
          )}

          {listing.owner && (
            <div className="rounded-2xl border border-border bg-card p-5">
              <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{t('listings.detail.postedBy')}</p>
              <div className="mt-3 flex items-center gap-3">
                <Avatar className="size-11 bg-secondary">
                  {listing.owner.avatar_url && <AvatarImage src={avatarSrc(listing.owner.avatar_url)} alt="" />}
                  <AvatarFallback className="bg-secondary font-semibold text-secondary-foreground">{initials(listing.owner.display_name)}</AvatarFallback>
                </Avatar>
                <div className="min-w-0">
                  <p className="truncate font-semibold">{listing.owner.display_name}</p>
                  <p className="text-xs text-muted-foreground">{t('listings.detail.memberSince', { date: date(listing.owner.member_since) })}</p>
                </div>
              </div>
              {listing.owner.email_verified && (
                <p className="mt-3 inline-flex items-center gap-1.5 text-xs font-medium text-found">
                  <BadgeCheck className="size-4" aria-hidden /> {t('listings.detail.emailVerified')}
                </p>
              )}
            </div>
          )}

          <ul className="space-y-2.5 rounded-2xl bg-muted/50 p-5 text-xs text-muted-foreground">
            <li className="flex gap-2">
              <MessageCircleOff className="size-4 shrink-0" aria-hidden /> {t('listings.detail.contactHidden')}
            </li>
            {listing.category.sensitive && (
              <li className="flex gap-2">
                <ShieldCheck className="size-4 shrink-0" aria-hidden /> {t('listings.detail.hiddenPhotos')}
              </li>
            )}
          </ul>
          {!listing.is_owner && status !== 'removed' && (
            <div className="text-center">
              <ReportListing listing={listing} />
            </div>
          )}
        </aside>
      </div>
      {listing.is_owner && listing.kind === 'found' && <ListingClaimsPanel listing={listing} />}
      {listing.is_owner ? <ListingMatches listing={listing} /> : <SimilarListings listing={listing} />}
    </section>
  )
}

function Fact({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="flex items-start gap-3 bg-card p-4">
      <span className="mt-0.5 text-muted-foreground [&_svg]:size-4" aria-hidden>
        {icon}
      </span>
      <div className="min-w-0">
        <dt className="text-xs text-muted-foreground">{label}</dt>
        <dd className="mt-0.5 font-medium [overflow-wrap:anywhere]">{value}</dd>
      </div>
    </div>
  )
}

function DetailSkeleton() {
  return (
    <section className="mx-auto max-w-6xl px-4 py-8 sm:px-6 md:py-12" aria-busy="true">
      <Skeleton className="h-4 w-20" />
      <div className="mt-6 grid gap-8 lg:grid-cols-[minmax(0,1fr)_360px]">
        <div className="space-y-6">
          <Skeleton className="aspect-[16/9] rounded-2xl" />
          <Skeleton className="h-8 w-3/4" />
          <Skeleton className="h-24 rounded-xl" />
        </div>
        <Skeleton className="h-48 rounded-2xl" />
      </div>
    </section>
  )
}
