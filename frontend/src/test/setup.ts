import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import i18n, { loadLanguage } from '@/i18n'

// Existing assertions are written against the Uzbek copy. Every language is
// loaded up front so tests can switch synchronously.
await Promise.all([loadLanguage('ru'), loadLanguage('en')])
void i18n.changeLanguage('uz')

afterEach(async () => {
  cleanup()
  vi.restoreAllMocks()
  localStorage.clear()
  if (i18n.language !== 'uz') await i18n.changeLanguage('uz')
})

// jsdom lacks these browser APIs used by layout components.
window.scrollTo = vi.fn() as unknown as typeof window.scrollTo
Element.prototype.scrollIntoView = vi.fn()
if (!window.matchMedia) {
  window.matchMedia = (query: string) =>
    ({ matches: false, media: query, onchange: null, addEventListener: vi.fn(), removeEventListener: vi.fn(), addListener: vi.fn(), removeListener: vi.fn(), dispatchEvent: vi.fn() }) as unknown as MediaQueryList
}
