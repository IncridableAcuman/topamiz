import i18n, { currentLanguage, type Language } from '@/i18n'

/** Money is stored in tiyin (1 so'm = 100 tiyin); never use floats for amounts. */
export function formatUZS(tiyin: number, lng: Language = currentLanguage()): string {
  const som = Math.trunc(tiyin / 100)
  const grouped = String(som).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return `${grouped} ${i18n.t('money.currency', { lng })}`
}

export function relativeDays(date: Date, now = new Date(), lng: Language = currentLanguage()): string {
  const days = Math.round((date.getTime() - now.getTime()) / 86_400_000)
  return new Intl.RelativeTimeFormat(lng, { numeric: 'auto' }).format(days, 'day')
}

const UZ_MONTHS = ['yanvar', 'fevral', 'mart', 'aprel', 'may', 'iyun', 'iyul', 'avgust', 'sentabr', 'oktabr', 'noyabr', 'dekabr']

/**
 * Date + time in the UI language, adding the year only when it differs from
 * now. Uzbek: "31-dekabr, 10:45" (browsers' Intl data lacks Uzbek month
 * names, so they are spelled out); ru/en use Intl.
 */
export function formatDateTime(date: Date, lng: Language = currentLanguage(), now = new Date()): string {
  const sameYear = date.getFullYear() === now.getFullYear()
  if (lng === 'uz') {
    const hh = String(date.getHours()).padStart(2, '0')
    const mm = String(date.getMinutes()).padStart(2, '0')
    const year = sameYear ? '' : ` ${date.getFullYear()}-yil`
    return `${date.getDate()}-${UZ_MONTHS[date.getMonth()]}${year}, ${hh}:${mm}`
  }
  return new Intl.DateTimeFormat(lng === 'ru' ? 'ru-RU' : 'en-GB', {
    day: 'numeric',
    month: 'long',
    ...(sameYear ? {} : { year: 'numeric' }),
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

/** Parses "YYYY-MM-DD" as a local calendar date (no UTC shift). */
export function parseDateOnly(s: string): Date {
  const [y, m, d] = s.split('-').map(Number)
  return new Date(y, (m ?? 1) - 1, d ?? 1)
}

/** Local "YYYY-MM-DD" (for <input type="date">). */
export function toDateOnly(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** Calendar date in the UI language: "14-dekabr", "14 декабря", "14 December" (+ year if not this year). */
export function formatDate(date: Date, lng: Language = currentLanguage(), now = new Date()): string {
  const sameYear = date.getFullYear() === now.getFullYear()
  if (lng === 'uz') return `${date.getDate()}-${UZ_MONTHS[date.getMonth()]}${sameYear ? '' : ` ${date.getFullYear()}-yil`}`
  return new Intl.DateTimeFormat(lng === 'ru' ? 'ru-RU' : 'en-GB', { day: 'numeric', month: 'long', ...(sameYear ? {} : { year: 'numeric' }) }).format(date)
}
