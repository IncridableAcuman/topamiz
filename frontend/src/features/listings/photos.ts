import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

export const MAX_PHOTOS = 6
const MAX_BYTES = 10 * 1024 * 1024
export const PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/webp']

/** Validates picked files (type, size, count) and reports problems as toasts. */
export function usePhotoValidation() {
  const { t } = useTranslation()
  return (files: File[], current: number): File[] => {
    const ok: File[] = []
    for (const f of files) {
      if (!PHOTO_TYPES.includes(f.type)) toast.error(t('listings.form.photoBadType', { name: f.name }))
      else if (f.size > MAX_BYTES) toast.error(t('listings.form.photoTooBig', { name: f.name }))
      else ok.push(f)
    }
    const room = MAX_PHOTOS - current
    if (ok.length > room) toast.error(t('listings.form.photoLimit'))
    return ok.slice(0, Math.max(room, 0))
  }
}

