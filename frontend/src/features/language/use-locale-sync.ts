import { useEffect } from 'react'
import { useAuthStore } from '@/features/auth/store'
import type { Me } from '@/features/auth/types'
import { useLanguage } from '@/i18n'
import { api } from '@/lib/api'

/**
 * Keeps the account's saved language (used for emails) in step with the UI
 * language. The UI choice wins: it is what the person picked on this device.
 */
export function useLocaleSync() {
  const { language } = useLanguage()
  const user = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)
  useEffect(() => {
    if (!user || user.locale === language) return
    api
      .put<Me>('/api/v1/me/locale', { locale: language })
      .then((me) => setUser(me))
      .catch(() => {}) // best-effort; retried on the next change or sign-in
  }, [user, language, setUser])
}
