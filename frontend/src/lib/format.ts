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
