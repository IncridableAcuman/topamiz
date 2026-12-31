import { ImagePlus, Loader2, X } from 'lucide-react'
import { type DragEvent, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { MAX_PHOTOS, PHOTO_TYPES, usePhotoValidation } from '@/features/listings/photos'
import { cn } from '@/lib/utils'

export type PhotoItem = { key: string; src: string; busy?: boolean }

export function PhotoPicker({ items, onPick, onRemove, disabled }: { items: PhotoItem[]; onPick: (files: File[]) => void; onRemove: (key: string) => void; disabled?: boolean }) {
  const { t } = useTranslation()
  const input = useRef<HTMLInputElement>(null)
  const validate = usePhotoValidation()
  const [over, setOver] = useState(false)
  const full = items.length >= MAX_PHOTOS

  const take = (list: FileList | null) => {
    const files = validate(Array.from(list ?? []), items.length)
    if (files.length) onPick(files)
  }
  const onDrop = (e: DragEvent) => {
    e.preventDefault()
    setOver(false)
    if (!disabled && !full) take(e.dataTransfer.files)
  }

  return (
    <div className="space-y-3">
      {!full && (
        <div
          onDragOver={(e) => {
            e.preventDefault()
            setOver(true)
          }}
          onDragLeave={() => setOver(false)}
          onDrop={onDrop}
          className={cn(
            'flex flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed px-4 py-8 text-center transition-all',
            over ? 'scale-[1.01] border-primary bg-primary/5' : 'border-border hover:border-primary/40',
            disabled && 'pointer-events-none opacity-60',
          )}
        >
          <span className={cn('grid size-12 place-items-center rounded-xl bg-secondary text-secondary-foreground transition-transform', over && 'scale-110 -rotate-6')}>
            <ImagePlus className="size-6" aria-hidden />
          </span>
          <p className="text-sm">
            {t('listings.form.dropHere')}{' '}
            <button type="button" className="font-semibold text-primary hover:underline" onClick={() => input.current?.click()} disabled={disabled}>
              {t('listings.form.browse')}
            </button>
          </p>
          <p className="max-w-sm text-xs text-muted-foreground">{t('listings.form.photosHint')}</p>
          <input
            ref={input}
            type="file"
            accept={PHOTO_TYPES.join(',')}
            multiple
            className="sr-only"
            tabIndex={-1}
            aria-label={t('listings.form.photosLabel')}
            onChange={(e) => {
              take(e.target.files)
              e.target.value = ''
            }}
          />
        </div>
      )}
      {items.length > 0 && (
        <ul className="grid grid-cols-3 gap-2 sm:grid-cols-6">
          {items.map((it, i) => (
            <li key={it.key} className="group relative aspect-square animate-in overflow-hidden rounded-lg border border-border bg-muted fade-in zoom-in-90 duration-300">
              <img src={it.src} alt={t('listings.detail.photo', { n: i + 1 })} className={cn('size-full object-cover', it.busy && 'opacity-50')} />
              {it.busy && <Loader2 className="absolute inset-0 m-auto size-6 animate-spin text-primary" aria-hidden />}
              {i === 0 && <span className="absolute bottom-1 left-1 rounded bg-foreground/75 px-1.5 py-0.5 text-[10px] font-semibold text-background">{t('listings.form.cover')}</span>}
              {!it.busy && (
                <button
                  type="button"
                  onClick={() => onRemove(it.key)}
                  disabled={disabled}
                  aria-label={t('listings.form.removePhoto')}
                  className="absolute right-1 top-1 grid size-6 place-items-center rounded-full bg-foreground/70 text-background opacity-90 transition hover:bg-destructive sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100"
                >
                  <X className="size-3.5" aria-hidden />
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
