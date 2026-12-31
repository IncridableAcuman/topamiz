import { AlertCircle, List, Loader2, Map as MapIcon, Plus, Search, SearchX, SlidersHorizontal, X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { EmptyState } from '@/components/empty-state'
import { ListingCard, ListingCardSkeleton } from '@/components/listings/listing-card'
import { RegionMap } from '@/components/listings/region-map'
import { Button, buttonVariants } from '@/components/ui/button'
import { nameIn, useCategories, useRegions } from '@/features/catalog/catalog'
import { CategoryIcon } from '@/features/catalog/category-icon'
import { useListingSearch, useRegionStats } from '@/features/listings/hooks'
import type { ListingFilter, ListingKind, ListingSort } from '@/features/listings/types'
import { useLanguage } from '@/i18n'
import { cn } from '@/lib/utils'

const COLORS = ['black', 'white', 'grey', 'silver', 'red', 'pink', 'orange', 'yellow', 'gold', 'beige', 'brown', 'green', 'blue', 'purple'] as const
const SORTS = [
  ['newest', 'search.sortNewest'],
  ['oldest', 'search.sortOldest'],
  ['occurred', 'search.sortOccurred'],
  ['relevance', 'search.sortRelevance'],
] as const satisfies readonly (readonly [ListingSort, string])[]
const ADVANCED = ['date_from', 'date_to', 'color', 'brand', 'sort'] as const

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
  const dateFrom = params.get('date_from') ?? ''
  const dateTo = params.get('date_to') ?? ''
  const color = params.get('color') ?? ''
  const brand = params.get('brand') ?? ''
  const sort = (params.get('sort') ?? '') as ListingSort | ''
  const view = params.get('view') === 'map' ? 'map' : 'list'
  const [text, setText] = useState(q)
  const [brandText, setBrandText] = useState(brand)
  const advancedCount = ADVANCED.filter((k) => params.get(k)).length
  const [showAdvanced, setShowAdvanced] = useState(advancedCount > 0)
  const { data: categories = [] } = useCategories()
  const { data: regions = [] } = useRegions()

  // Debounced keyword → URL.
  useEffect(() => {
    if (text.trim() === q) return
    const id = setTimeout(() => setParam('q', text.trim()), 350)
    return () => clearTimeout(id)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [text])
  useEffect(() => {
    if (brandText.trim() === brand) return
    const id = setTimeout(() => setParam('brand', brandText.trim()), 350)
    return () => clearTimeout(id)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [brandText])

  // Debounced writers run after later renders: build from the latest
  // params, not the ones captured when the timer started.
  const latest = useRef(params)
  useEffect(() => {
    latest.current = params
  }, [params])
  function setParam(key: string, value: string) {
    const next = new URLSearchParams(latest.current)
    if (value) next.set(key, value)
    else next.delete(key)
    latest.current = next
    setParams(next, { replace: true })
  }

  const filter: ListingFilter = {
    kind,
    category: category || undefined,
    region: region || undefined,
    q: q || undefined,
    date_from: dateFrom || undefined,
    date_to: dateTo || undefined,
    color: color || undefined,
    brand: brand || undefined,
    sort: sort || undefined,
  }
  const { data, isPending, isError, refetch, fetchNextPage, hasNextPage, isFetchingNextPage, isFetching } = useListingSearch(filter)
  const items = data?.pages.flatMap((p) => p.items) ?? []
  // The map shows every region, so it ignores the region filter itself.
  const stats = useRegionStats({ ...filter, region: undefined, sort: undefined }, view === 'map')
  const hasFilters = !!(category || region || q || advancedCount)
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
        <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
          <button
            type="button"
            aria-expanded={showAdvanced}
            aria-controls="advanced-filters"
            onClick={() => setShowAdvanced((v) => !v)}
            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-sm font-medium text-primary transition hover:bg-primary/10"
          >
            <SlidersHorizontal className="size-4" aria-hidden />
            {showAdvanced ? t('search.hideAdvanced') : t('search.advanced')}
            {advancedCount > 0 && <span className="grid size-5 place-items-center rounded-full bg-primary text-[11px] text-primary-foreground">{advancedCount}</span>}
          </button>
          <div role="group" aria-label={t('search.viewLabel')} className="inline-flex rounded-lg bg-muted p-0.5">
            {(
              [
                ['list', List, 'search.viewList'],
                ['map', MapIcon, 'search.viewMap'],
              ] as const
            ).map(([v, Icon, label]) => (
              <button
                key={v}
                type="button"
                aria-pressed={view === v}
                onClick={() => setParam('view', v === 'map' ? 'map' : '')}
                className={cn(
                  'inline-flex items-center gap-1.5 rounded-md px-3 py-1 text-sm font-medium transition-all',
                  view === v ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground',
                )}
              >
                <Icon className="size-4" aria-hidden /> {t(label)}
              </button>
            ))}
          </div>
        </div>
        {showAdvanced && (
          <div id="advanced-filters" className="mt-3 grid animate-in gap-2 fade-in slide-in-from-top-1 duration-200 sm:grid-cols-2 lg:grid-cols-5">
            <label className="space-y-1">
              <span className="text-xs font-medium text-muted-foreground">{t('search.dateFrom')}</span>
              <input type="date" value={dateFrom} max={dateTo || undefined} onChange={(e) => setParam('date_from', e.target.value)} className={selectCls} />
            </label>
            <label className="space-y-1">
              <span className="text-xs font-medium text-muted-foreground">{t('search.dateTo')}</span>
              <input type="date" value={dateTo} min={dateFrom || undefined} onChange={(e) => setParam('date_to', e.target.value)} className={selectCls} />
            </label>
            <label className="space-y-1">
              <span className="text-xs font-medium text-muted-foreground">{t('search.color')}</span>
              <select value={color} onChange={(e) => setParam('color', e.target.value)} className={selectCls}>
                <option value="">{t('search.anyColor')}</option>
                {COLORS.map((c) => (
                  <option key={c} value={c}>
                    {t(`colors.${c}`)}
                  </option>
                ))}
              </select>
            </label>
            <label className="space-y-1">
              <span className="text-xs font-medium text-muted-foreground">{t('search.brand')}</span>
              <input value={brandText} maxLength={60} onChange={(e) => setBrandText(e.target.value)} placeholder={t('search.brandPlaceholder')} className={selectCls} />
            </label>
            <label className="space-y-1">
              <span className="text-xs font-medium text-muted-foreground">{t('search.sort')}</span>
              <select value={sort || (q ? 'relevance' : 'newest')} onChange={(e) => setParam('sort', e.target.value)} className={selectCls}>
                {SORTS.map(([v, label]) => (
                  <option key={v} value={v} disabled={v === 'relevance' && !q}>
                    {t(label)}
                  </option>
                ))}
              </select>
            </label>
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
              setBrandText('')
              setParams(view === 'map' ? { view: 'map' } : {}, { replace: true })
            }}
            className="inline-flex items-center gap-1 font-medium text-primary hover:underline"
          >
            <X className="size-3.5" aria-hidden /> {t('listings.browse.clearFilters')}
          </button>
        )}
      </div>

      {view === 'map' && (
        <div className="mt-4">
          <RegionMap
            kind={kind}
            regions={regions}
            counts={stats.data ?? []}
            loading={stats.isFetching}
            selected={region}
            onSelect={(slug) => setParam('region', slug)}
          />
        </div>
      )}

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
