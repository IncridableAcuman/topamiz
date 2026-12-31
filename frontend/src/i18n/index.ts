import i18n from 'i18next'
import { initReactI18next, useTranslation } from 'react-i18next'
import uz from './locales/uz'

export const LANGUAGES = [
  { code: 'uz', label: 'O‘zbekcha', short: 'UZ' },
  { code: 'ru', label: 'Русский', short: 'RU' },
  { code: 'en', label: 'English', short: 'EN' },
] as const

export type Language = (typeof LANGUAGES)[number]['code']

export const STORAGE_KEY = 'topamiz-lang'

const isLanguage = (v: unknown): v is Language => LANGUAGES.some((l) => l.code === v)

/** Saved choice, else the browser's preferred languages (ru-*, en-*), else Uzbek. */
export function detectLanguage(): Language {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (isLanguage(saved)) return saved
  } catch {
    // storage unavailable (private mode)
  }
  const prefs = typeof navigator !== 'undefined' ? (navigator.languages ?? [navigator.language]) : []
  for (const p of prefs) {
    const code = p?.toLowerCase().split('-')[0]
    if (code === 'uz') return 'uz'
    if (code === 'ru') return 'ru'
    if (code === 'en') return 'en'
  }
  return 'uz'
}

// Uzbek is the default and the fallback, so it ships in the main bundle;
// Russian and English load on demand (≈ 150 kB less JavaScript up front).
const loaders: Record<Exclude<Language, 'uz'>, () => Promise<{ default: object }>> = {
  ru: () => import('./locales/ru'),
  en: () => import('./locales/en'),
}

/** Loads a language's strings once; resolves immediately for Uzbek or when already loaded. */
export async function loadLanguage(lng: string): Promise<void> {
  if (!isLanguage(lng) || lng === 'uz' || i18n.hasResourceBundle(lng, 'translation')) return
  const mod = await loaders[lng]()
  i18n.addResourceBundle(lng, 'translation', mod.default, true, true)
  if (i18n.language === lng) syncDocument(lng)
}

void i18n.use(initReactI18next).init({
  resources: { uz: { translation: uz } },
  lng: detectLanguage(),
  fallbackLng: 'uz',
  supportedLngs: ['uz', 'ru', 'en'],
  interpolation: { escapeValue: false }, // React escapes
  returnNull: false,
  // Some word-order slots (prefix/suffix) are intentionally empty in a language.
  returnEmptyString: true,
  react: { useSuspense: false },
  initAsync: false,
})

function syncDocument(lng: string) {
  if (typeof document === 'undefined') return
  document.documentElement.lang = lng
  document.title = i18n.t('meta.title')
}
syncDocument(i18n.language)
i18n.on('languageChanged', syncDocument)

export function currentLanguage(): Language {
  return isLanguage(i18n.resolvedLanguage) ? i18n.resolvedLanguage : 'uz'
}

/** Switches the UI language and remembers the choice. */
export async function setLanguage(lng: Language) {
  try {
    await loadLanguage(lng)
  } catch {
    return // offline or a failed chunk: keep the current language
  }
  try {
    localStorage.setItem(STORAGE_KEY, lng)
  } catch {
    // ignore
  }
  await i18n.changeLanguage(lng)
}

export function useLanguage() {
  const { i18n: inst } = useTranslation()
  const language = (isLanguage(inst.resolvedLanguage) ? inst.resolvedLanguage : 'uz') as Language
  return { language, setLanguage }
}

/**
 * Error text for a form field: client-side (zod) messages are i18n keys,
 * server messages arrive already localized and are shown as is.
 */
export function translateMessage(msg: string | undefined): string | undefined {
  if (!msg) return msg
  return i18n.exists(msg) ? i18n.t(msg as never) : msg
}

export default i18n
