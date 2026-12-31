import { AlertCircle, Loader2, Plus, Search, SearchX, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { ListingCard, ListingCardSkeleton } from '@/components/listings/listing-card'
import { Button, buttonVariants } from '@/components/ui/button'
import { nameIn, useCategories, useRegions } from '@/features/catalog/catalog'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { useListingSearch } from '@/features/listings/hooks'
import type { ListingKind } from '@/features/listings/types'
import { useLanguage } from '@/i18n'
import { cn } from '@/lib/utils'

const selectCls =
  'h-11 w-full rounded-lg border border-input bg-background px-3 text-sm outline-none transition focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/40'

/** /lost and /found: filterable feed. Filters live in the URL so results can be shared. */
export function BrowsePage({ kind }: { kind: ListingKind }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const category = params.get('category') ?? ''
  const region = params.get('region') ?? ''
  const q = params.get('q') ?? ''
  const [text, setText] = useState(q)
  const { data: categories = [] } = useCategories()
  const { data: regions = [] } = useRegions()

  // Debounced keyword → URL.
  useEffect(() => {
    if (text.trim() === q) return
    const id = setTimeout(() => setParam('q', text.trim()), 350)
    return () => clearTimeout(id)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [text])

  function setParam(key: string, value: string) {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  const filter = { kind, category: category || undefined, region: region || undefined, q: q || undefined }
  const { data, isPending, isError, refetch, fetchNextPage, hasNextPage, isFetchingNextPage, isFetching } = useListingSearch(filter)
  const items = data?.pages.flatMap((p) => p.items) ?? []
  const hasFilters = !!(category || region || q)
  const accent = kind === 'lost' ? 'text-lost' : 'text-found'

  return (
    <section className="mx-auto max-w-6xl px-4 py-10 sm:px-6 md:py-14">
      <header className="flex flex-col gap-5 md:flex-row md:items-end md:justify-between">
        <div className="max-w-2xl">
          <div role="tablist" aria-label={t('listings.browse.kindTabs')} className="mb-5 inline-flex rounded-lg bg-muted p-1">
            {(['lost', 'found'] as const).map((k) => (
              <button
                key={k}
                role="tab"
                aria-selected={k === kind}
                onClick={() => k !== kind && navigate(`/${k}${params.size ? `?${params}` : ''}`)}
                className={cn(
                  'rounded-md px-4 py-1.5 text-sm font-medium transition-all',
                  k === kind ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground',
                )}
              >
                {t(k === 'lost' ? 'nav.lost' : 'nav.found')}
              </button>
            ))}
          </div>
          <h1 className="text-3xl font-bold tracking-tight md:text-4xl">
            <span className={accent}>●</span> {t(kind === 'lost' ? 'listings.browse.titleLost' : 'listings.browse.titleFound')}
          </h1>
          <p className="mt-2 text-muted-foreground">{t(kind === 'lost' ? 'listings.browse.leadLost' : 'listings.browse.leadFound')}</p>
        </div>
        <Link to={`/post?kind=${kind}`} className={cn(buttonVariants({ size: 'lg' }), 'h-11 self-start px-5 md:self-auto')}>
          <Plus aria-hidden /> {t('nav.post')}
        </Link>
      </header>

      <div className="sticky top-16 z-30 -mx-4 mt-8 border-y border-border/60 bg-background/85 px-4 py-3 backdrop-blur sm:mx-0 sm:rounded-2xl sm:border sm:px-3">
        <div className="grid gap-2 sm:grid-cols-[1fr_200px_200px]">
          <label className="relative">
            <span className="sr-only">{t('listings.browse.searchLabel')}</span>
            {isFetching && !isFetchingNextPage ? (
              <Loader2 className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 animate-spin text-primary" aria-hidden />
            ) : (
              <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
            )}
            <input
              type="search"
              value={text}
              onChange={(e) => setText(e.target.value)}
              placeholder={t('listings.browse.searchPlaceholder')}
              className={cn(selectCls, 'pl-9')}
            />
          </label>
          <label>
            <span className="sr-only">{t('listings.form.category')}</span>
            <select value={category} onChange={(e) => setParam('category', e.target.value)} className={selectCls}>
              <option value="">{t('listings.browse.allCategories')}</option>
              {categories.map((c) => (
                <option key={c.slug} value={c.slug}>
                  {nameIn(c.names, language)}
                </option>
              ))}
            </select>
          </label>
          <label>
            <span className="sr-only">{t('listings.form.region')}</span>
            <select value={region} onChange={(e) => setParam('region', e.target.value)} className={selectCls}>
              <option value="">{t('listings.browse.allRegions')}</option>
              {regions.map((r) => (
                <option key={r.slug} value={r.slug}>
                  {nameIn(r.names, language)}
                </option>
              ))}
            </select>
          </label>
        </div>
        {categories.length > 0 && (
          <div className="mt-3 flex gap-2 overflow-x-auto pb-0.5 [scrollbar-width:none]">
            {categories.map((c) => {
              const on = c.slug === category
              return (
                <button
                  key={c.slug}
                  type="button"
                  aria-pressed={on}
                  onClick={() => setParam('category', on ? '' : c.slug)}
                  className={cn(
                    'inline-flex shrink-0 items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition-all',
                    on ? 'border-primary bg-primary text-primary-foreground shadow-sm' : 'border-border bg-card text-muted-foreground hover:border-primary/40 hover:text-foreground',
                  )}
                >
                  <CategoryIcon icon={c.icon} className="size-3.5" aria-hidden /> {nameIn(c.names, language)}
                </button>
              )
            })}
          </div>
        )}
      </div>

      <div className="mt-6 flex min-h-6 items-center justify-between gap-3 text-sm text-muted-foreground">
        <p aria-live="polite">
          {!isPending &&
            !isError &&
            (hasNextPage ? t('listings.browse.resultsMore', { count: items.length }) : t('listings.browse.results', { count: items.length }))}
        </p>
        {hasFilters && (
          <button
            type="button"
            onClick={() => {
              setText('')
              setParams({}, { replace: true })
            }}
            className="inline-flex items-center gap-1 font-medium text-primary hover:underline"
          >
            <X className="size-3.5" aria-hidden /> {t('listings.browse.clearFilters')}
          </button>
        )}
      </div>

      <div className="mt-4">
        {isPending ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            {Array.from({ length: 8 }, (_, i) => (
              <ListingCardSkeleton key={i} />
            ))}
          </div>
        ) : isError ? (
          <EmptyState icon={AlertCircle} title={t('listings.browse.loadError')}>
            <Button variant="outline" size="lg" onClick={() => refetch()}>
              {t('common.retry')}
            </Button>
          </EmptyState>
        ) : items.length === 0 ? (
          <EmptyState icon={SearchX} title={t('listings.browse.emptyTitle')} hint={t('listings.browse.emptyHint')}>
            <Link to={`/post?kind=${kind}`} className={buttonVariants({ size: 'lg' })}>
              <Plus aria-hidden /> {t('nav.post')}
            </Link>
          </EmptyState>
        ) : (
          <>
            <div className={cn('grid gap-4 transition-opacity sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4', isFetching && !isFetchingNextPage && 'opacity-60')}>
              {items.map((l, i) => (
                <ListingCard
                  key={l.id}
                  listing={l}
                  className="animate-in fill-mode-both fade-in slide-in-from-bottom-3 duration-500"
                  style={{ animationDelay: `${(i % 24) * 40}ms` }}
                />
              ))}
            </div>
            {hasNextPage && (
              <div className="mt-8 flex justify-center">
                <Button variant="outline" size="lg" className="h-11 px-6" onClick={() => fetchNextPage()} disabled={isFetchingNextPage}>
                  {isFetchingNextPage && <Loader2 className="animate-spin" aria-hidden />}
                  {t('listings.browse.loadMore')}
                </Button>
              </div>
            )}
          </>
        )}
      </div>
    </section>
  )
}
