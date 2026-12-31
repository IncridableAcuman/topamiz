import { ArrowRight, Check, Lock, Search, ShieldCheck, Sparkles } from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
import { buttonVariants } from '@/components/ui/button'
import { nameIn, useRegions } from '@/features/catalog/catalog'
import { useLanguage } from '@/i18n'
import type { ListingKind } from '@/features/listings/types'
import { cn } from '@/lib/utils'

export function HeroSection() {
  const { t } = useTranslation()
  return (
    <section className="relative overflow-hidden">
      <div aria-hidden className="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(60rem_30rem_at_80%_-10%,color-mix(in_oklch,var(--primary)_14%,transparent),transparent),radial-gradient(40rem_24rem_at_-10%_110%,color-mix(in_oklch,var(--lost)_10%,transparent),transparent)]" />
      <div className="mx-auto grid max-w-6xl items-center gap-12 px-4 pb-16 pt-12 sm:px-6 md:pt-20 lg:grid-cols-[1.15fr_1fr] lg:pb-24">
        <div>
          <p className="inline-flex items-center gap-2 rounded-full border border-border bg-card px-3 py-1 text-xs font-medium text-muted-foreground shadow-xs">
            <ShieldCheck className="size-3.5 text-primary" aria-hidden /> {t('home.hero.badge')}
          </p>
          <h1 className="mt-5 text-4xl font-extrabold leading-[1.05] sm:text-5xl lg:text-6xl">
            {t('home.hero.titleA')} <span className="text-primary">{t('home.hero.titleB')}</span>
          </h1>
          <p className="mt-5 max-w-xl text-lg text-muted-foreground">
            {t('home.hero.lead')}
          </p>
          <HeroSearch />
          <div className="mt-6 flex flex-wrap gap-3">
            <Link to="/post?kind=lost" className={cn(buttonVariants({ size: 'lg' }), 'h-11 bg-lost px-5 text-lost-foreground hover:bg-lost/90')}>
              {t('home.hero.iLost')} <ArrowRight aria-hidden />
            </Link>
            <Link to="/post?kind=found" className={cn(buttonVariants({ size: 'lg' }), 'h-11 bg-found px-5 text-found-foreground hover:bg-found/90')}>
              {t('home.hero.iFound')} <ArrowRight aria-hidden />
            </Link>
          </div>
        </div>
        <MatchPreview />
      </div>
    </section>
  )
}

function HeroSearch() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [kind, setKind] = useState<ListingKind>('lost')
  const [q, setQ] = useState('')
  const [region, setRegion] = useState('')
  const { data: regions = [] } = useRegions()
  const { language } = useLanguage()

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    const params = new URLSearchParams()
    if (q.trim()) params.set('q', q.trim())
    if (region) params.set('region', region)
    const qs = params.toString()
    navigate(`/${kind}${qs ? `?${qs}` : ''}`)
  }

  return (
    <form id="search" role="search" aria-label={t('home.hero.searchLabel')} onSubmit={onSubmit} className="mt-8 rounded-2xl border border-border bg-card p-2 shadow-lg shadow-primary/5">
      <div role="radiogroup" aria-label={t('home.hero.kindLabel')} className="mb-2 inline-flex rounded-lg bg-muted p-1">
        {(['lost', 'found'] as const).map((k) => (
          <button
            key={k}
            type="button"
            role="radio"
            aria-checked={kind === k}
            onClick={() => setKind(k)}
            className={cn(
              'rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
              kind === k ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {k === 'lost' ? t('nav.lost') : t('nav.found')}
          </button>
        ))}
      </div>
      <div className="flex flex-col gap-2 sm:flex-row">
        <label className="relative flex-1">
          <span className="sr-only">{t('home.hero.keyword')}</span>
          <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={t('home.hero.placeholder')}
            className="h-11 w-full rounded-lg border border-input bg-background pl-9 pr-3 text-sm outline-none transition focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/40"
          />
        </label>
        <label className="sm:w-48">
          <span className="sr-only">{t('home.hero.region')}</span>
          <select
            value={region}
            onChange={(e) => setRegion(e.target.value)}
            className="h-11 w-full rounded-lg border border-input bg-background px-3 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/40"
          >
            <option value="">{t('home.hero.allRegions')}</option>
            {regions.map((r) => (
              <option key={r.slug} value={r.slug}>
                {nameIn(r.names, language)}
              </option>
            ))}
          </select>
        </label>
        <button type="submit" className={cn(buttonVariants({ size: 'lg' }), 'h-11 px-5')}>
          <Search aria-hidden /> {t('home.hero.search')}
        </button>
      </div>
    </form>
  )
}

/** Decorative illustration of how a lost and a found post get matched. */
function MatchPreview() {
  const { t } = useTranslation()
  const tags = [t('home.hero.tagBlack'), 'Apple', t('home.hero.tagCase')]
  return (
    <div aria-hidden className="relative mx-auto w-full max-w-md select-none lg:mx-0 lg:justify-self-end">
      <div className="rotate-[-3deg] rounded-2xl border border-border bg-card p-4 shadow-md">
        <MiniPost kind="lost" title={t('home.hero.previewLostTitle')} meta={t('home.hero.previewLostMeta')} tags={tags} />
      </div>
      <div className="relative z-10 -my-3 flex justify-center">
        <div className="flex items-center gap-2 rounded-full border border-primary/20 bg-primary px-4 py-2 text-sm font-semibold text-primary-foreground shadow-lg shadow-primary/30">
          <Sparkles className="size-4" /> {t('home.hero.match')}
        </div>
      </div>
      <div className="ml-6 rotate-[2deg] rounded-2xl border border-border bg-card p-4 shadow-md">
        <MiniPost kind="found" title={t('home.hero.previewFoundTitle')} meta={t('home.hero.previewFoundMeta')} tags={tags} />
        <div className="mt-4 space-y-2 rounded-xl bg-muted/70 p-3 text-xs">
          <p className="flex items-center gap-2 font-medium"><Lock className="size-3.5 text-primary" /> {t('home.hero.verifyTitle')}</p>
          <p className="flex items-center gap-2 text-muted-foreground"><Check className="size-3.5 text-found" /> {t('home.hero.verifyImei')}</p>
          <p className="flex items-center gap-2 text-muted-foreground"><Check className="size-3.5 text-found" /> {t('home.hero.verifyLock')}</p>
        </div>
      </div>
    </div>
  )
}

function MiniPost({ kind, title, meta, tags }: { kind: ListingKind; title: string; meta: string; tags: string[] }) {
  const { t } = useTranslation()
  return (
    <div className="flex gap-3">
      <div className={cn('grid size-14 shrink-0 place-items-center rounded-xl', kind === 'lost' ? 'bg-lost-soft text-lost' : 'bg-found-soft text-found')}>
        <Search className="size-6" strokeWidth={1.75} />
      </div>
      <div className="min-w-0">
        <p className={cn('text-[11px] font-semibold uppercase tracking-wide', kind === 'lost' ? 'text-lost' : 'text-found')}>{t(`listing.${kind}`)}</p>
        <p className="truncate font-semibold">{title}</p>
        <p className="truncate text-xs text-muted-foreground">{meta}</p>
        <div className="mt-2 flex flex-wrap gap-1">
          {tags.map((tag) => (
            <span key={tag} className="rounded-md bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">{tag}</span>
          ))}
        </div>
      </div>
    </div>
  )
}
