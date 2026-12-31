import { MapPinOff } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { nameIn, type Region } from '@/features/catalog/catalog'
import type { ListingKind, RegionCount } from '@/features/listings/types'
import { useLanguage } from '@/i18n'
import { cn } from '@/lib/utils'

// Uzbekistan's bounding box; equirectangular with a cos(41°) squeeze.
const W = 640
const H = 360
const LNG0 = 55.8
const LNG1 = 73.4
const LAT0 = 37.0
const LAT1 = 45.8
const PAD = 28
const KX = Math.cos((41 * Math.PI) / 180)
const sx = (W - 2 * PAD) / ((LNG1 - LNG0) * KX)
const sy = (H - 2 * PAD) / (LAT1 - LAT0)
const s = Math.min(sx, sy)
const ox = (W - (LNG1 - LNG0) * KX * s) / 2
const oy = (H - (LAT1 - LAT0) * s) / 2
const project = (lat: number, lng: number) => ({ x: ox + (lng - LNG0) * KX * s, y: oy + (LAT1 - lat) * s })

/**
 * A bubble map of listing counts by region, drawn from region centres.
 * No third-party map tiles: viewers' IPs are not sent to a tile provider
 * (see docs/DECISIONS.md).
 */
export function RegionMap({
  kind,
  regions,
  counts,
  selected,
  onSelect,
  loading,
}: {
  kind: ListingKind
  regions: Region[]
  counts: RegionCount[]
  selected?: string
  onSelect: (slug: string) => void
  loading?: boolean
}) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const byslug = new Map(counts.map((c) => [c.region.slug, c.count]))
  const max = Math.max(1, ...counts.map((c) => c.count))
  const total = counts.reduce((a, c) => a + c.count, 0)
  const tone = kind === 'lost' ? 'text-lost' : 'text-found'
  const ranked = [...counts].sort((a, b) => b.count - a.count)

  return (
    <div className="grid gap-4 lg:grid-cols-[1fr_260px]">
      <figure className={cn('relative overflow-hidden rounded-2xl border bg-card p-2 transition-opacity', loading && 'opacity-60')}>
        <svg viewBox={`0 0 ${W} ${H}`} className="h-auto w-full" role="group" aria-label={t('search.mapTitle')}>
          <defs>
            <pattern id="map-dots" width="16" height="16" patternUnits="userSpaceOnUse">
              <circle cx="2" cy="2" r="1" className="fill-muted-foreground/20" />
            </pattern>
          </defs>
          <rect width={W} height={H} fill="url(#map-dots)" />
          {regions.map((r) => {
            const { x, y } = project(r.lat, r.lng)
            const n = byslug.get(r.slug) ?? 0
            const rad = n ? 9 + 26 * Math.sqrt(n / max) : 4
            const on = selected === r.slug
            const label = t('search.mapRegion', { region: nameIn(r.names, language), count: n })
            return (
              <g
                key={r.slug}
                role="button"
                tabIndex={0}
                aria-label={label}
                aria-pressed={on}
                onClick={() => onSelect(on ? '' : r.slug)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault()
                    onSelect(on ? '' : r.slug)
                  }
                }}
                className={cn('cursor-pointer outline-none [&:focus-visible>circle:first-of-type]:stroke-ring', n ? tone : 'text-muted-foreground')}
              >
                <title>{label}</title>
                <circle cx={x} cy={y} r={rad} className={cn('fill-current stroke-2 transition-all duration-500', on ? 'opacity-90 stroke-foreground' : 'opacity-35 stroke-transparent hover:opacity-60')} />
                {n > 0 && (
                  <text x={x} y={y} dy="0.35em" textAnchor="middle" className="pointer-events-none fill-foreground text-[11px] font-bold tabular-nums">
                    {n}
                  </text>
                )}
              </g>
            )
          })}
        </svg>
        <figcaption className="px-2 pb-1 text-xs text-muted-foreground">{t('search.mapHint')}</figcaption>
      </figure>
      <div className="rounded-2xl border bg-card p-4">
        <h2 className="text-sm font-semibold">{t('search.mapTitle')}</h2>
        {total === 0 ? (
          <p className="mt-6 flex flex-col items-center gap-2 text-center text-sm text-muted-foreground">
            <MapPinOff className="size-6" aria-hidden /> {t('search.mapEmpty')}
          </p>
        ) : (
          <ul className="mt-3 space-y-1">
            {ranked.map((c) => (
              <li key={c.region.slug}>
                <button
                  type="button"
                  onClick={() => onSelect(c.region.slug)}
                  className={cn(
                    'relative flex w-full items-center justify-between overflow-hidden rounded-md px-2 py-1.5 text-left text-sm transition hover:bg-muted',
                    selected === c.region.slug && 'font-semibold',
                  )}
                >
                  <span className={cn('absolute inset-y-0 left-0 opacity-15', kind === 'lost' ? 'bg-lost' : 'bg-found')} style={{ width: `${(c.count / max) * 100}%` }} aria-hidden />
                  <span className="relative truncate">{nameIn(c.region.names, language)}</span>
                  <span className="relative tabular-nums">{c.count}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
