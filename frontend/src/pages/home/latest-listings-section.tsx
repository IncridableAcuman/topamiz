import { ArrowRight } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { ListingCard } from '@/components/listings/listing-card'
import { type ListingKind, SAMPLE_LISTINGS } from '@/data/sample-listings'
import { cn } from '@/lib/utils'

type Filter = 'all' | ListingKind
const FILTERS: { value: Filter; label: string }[] = [
  { value: 'all', label: 'Hammasi' },
  { value: 'lost', label: "Yo'qolgan" },
  { value: 'found', label: 'Topilgan' },
]

export function LatestListingsSection() {
  const [filter, setFilter] = useState<Filter>('all')
  const items = SAMPLE_LISTINGS.filter((l) => filter === 'all' || l.kind === filter)

  return (
    <section className="mx-auto max-w-6xl px-4 pb-16 sm:px-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-semibold text-primary">So‘nggi e’lonlar</p>
          <h2 className="mt-2 text-3xl font-bold">Yaqinda qo‘shilganlar</h2>
          <p className="mt-2 text-sm text-muted-foreground">Haqiqiy e’lonlar platforma ishga tushgach shu yerda chiqadi; hozircha namunalar ko‘rsatilmoqda.</p>
        </div>
        <div role="tablist" aria-label="E'lon turi bo'yicha filtr" className="inline-flex self-start rounded-lg bg-muted p-1 sm:self-auto">
          {FILTERS.map((f) => (
            <button
              key={f.value}
              role="tab"
              aria-selected={filter === f.value}
              onClick={() => setFilter(f.value)}
              className={cn(
                'rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
                filter === f.value ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground',
              )}
            >
              {f.label}
            </button>
          ))}
        </div>
      </div>
      <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {items.map((l) => (
          <ListingCard key={l.id} listing={l} sample />
        ))}
      </div>
      <div className="mt-8 flex justify-center gap-6 text-sm font-medium">
        <Link to="/lost" className="inline-flex items-center gap-1 text-lost hover:underline">
          Barcha yo‘qolganlar <ArrowRight className="size-4" aria-hidden />
        </Link>
        <Link to="/found" className="inline-flex items-center gap-1 text-found hover:underline">
          Barcha topilganlar <ArrowRight className="size-4" aria-hidden />
        </Link>
      </div>
    </section>
  )
}
