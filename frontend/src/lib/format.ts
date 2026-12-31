/** Money is stored in tiyin (1 so'm = 100 tiyin); never use floats for amounts. */
export function formatUZS(tiyin: number): string {
  const som = Math.trunc(tiyin / 100)
  const grouped = String(som).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return `${grouped} so'm`
}

const rtf = new Intl.RelativeTimeFormat('uz', { numeric: 'auto' })

export function relativeDays(date: Date, now = new Date()): string {
  const days = Math.round((date.getTime() - now.getTime()) / 86_400_000)
  return rtf.format(days, 'day')
}

const UZ_MONTHS = ['yanvar', 'fevral', 'mart', 'aprel', 'may', 'iyun', 'iyul', 'avgust', 'sentabr', 'oktabr', 'noyabr', 'dekabr']

/**
 * "31-dekabr, 10:45" (adds the year when it differs from now). Browsers'
 * Intl data lacks Uzbek month names, so they are spelled out here.
 */
export function formatDateTimeUz(date: Date, now = new Date()): string {
  const hh = String(date.getHours()).padStart(2, '0')
  const mm = String(date.getMinutes()).padStart(2, '0')
  const year = date.getFullYear() !== now.getFullYear() ? ` ${date.getFullYear()}-yil` : ''
  return `${date.getDate()}-${UZ_MONTHS[date.getMonth()]}${year}, ${hh}:${mm}`
}
