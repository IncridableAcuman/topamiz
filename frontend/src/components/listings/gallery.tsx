import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { mediaUrl } from '@/features/listings/api'
import type { ListingImage } from '@/features/listings/types'
import { cn } from '@/lib/utils'

export function Gallery({ images }: { images: ListingImage[] }) {
  const { t } = useTranslation()
  const [i, setI] = useState(0)
  const idx = Math.min(i, images.length - 1)
  const cur = images[idx]
  const go = (d: number) => setI((idx + d + images.length) % images.length)

  return (
    <div className="space-y-2">
      <div
        className="group relative overflow-hidden rounded-2xl border border-border bg-muted"
        onKeyDown={(e) => {
          if (e.key === 'ArrowLeft') go(-1)
          if (e.key === 'ArrowRight') go(1)
        }}
      >
        <a href={mediaUrl(cur.url)} target="_blank" rel="noreferrer" className="block">
          <img key={cur.id} src={mediaUrl(cur.url)} alt={t('listings.detail.photo', { n: idx + 1 })} className="aspect-[4/3] w-full animate-in object-contain fade-in duration-300" />
        </a>
        {images.length > 1 && (
          <>
            {([-1, 1] as const).map((d) => (
              <button
                key={d}
                type="button"
                onClick={() => go(d)}
                aria-label={t(d < 0 ? 'listings.detail.prevPhoto' : 'listings.detail.nextPhoto')}
                className={cn(
                  'absolute top-1/2 grid size-10 -translate-y-1/2 place-items-center rounded-full bg-card/85 shadow backdrop-blur transition hover:bg-card sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100',
                  d < 0 ? 'left-3' : 'right-3',
                )}
              >
                {d < 0 ? <ChevronLeft className="size-5" aria-hidden /> : <ChevronRight className="size-5" aria-hidden />}
              </button>
            ))}
            <span className="absolute bottom-3 right-3 rounded-full bg-foreground/70 px-2.5 py-0.5 text-xs font-medium text-background">
              {idx + 1} / {images.length}
            </span>
          </>
        )}
      </div>
      {images.length > 1 && (
        <div className="flex gap-2 overflow-x-auto pb-1">
          {images.map((im, n) => (
            <button
              key={im.id}
              type="button"
              onClick={() => setI(n)}
              aria-label={t('listings.detail.photo', { n: n + 1 })}
              aria-current={n === idx}
              className={cn(
                'size-16 shrink-0 overflow-hidden rounded-lg border-2 transition',
                n === idx ? 'border-primary' : 'border-transparent opacity-70 hover:opacity-100',
              )}
            >
              <img src={mediaUrl(im.thumb_url)} alt="" className="size-full object-cover" />
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
