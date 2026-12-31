/** Uzbekistan's 14 top-level administrative regions; names live in i18n (`regions.<slug>`). */
export const REGIONS = [
  { slug: 'toshkent-sh' },
  { slug: 'toshkent' },
  { slug: 'andijon' },
  { slug: 'buxoro' },
  { slug: 'fargona' },
  { slug: 'jizzax' },
  { slug: 'xorazm' },
  { slug: 'namangan' },
  { slug: 'navoiy' },
  { slug: 'qashqadaryo' },
  { slug: 'qoraqalpogiston' },
  { slug: 'samarqand' },
  { slug: 'sirdaryo' },
  { slug: 'surxondaryo' },
] as const

export type RegionSlug = (typeof REGIONS)[number]['slug']
