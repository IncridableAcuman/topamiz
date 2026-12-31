/** Uzbekistan's 14 top-level administrative regions (Phase 9 moves this to the API). */
export const REGIONS = [
  { slug: 'toshkent-sh', name: 'Toshkent shahri' },
  { slug: 'toshkent', name: 'Toshkent viloyati' },
  { slug: 'andijon', name: 'Andijon' },
  { slug: 'buxoro', name: 'Buxoro' },
  { slug: 'fargona', name: "Farg'ona" },
  { slug: 'jizzax', name: 'Jizzax' },
  { slug: 'xorazm', name: 'Xorazm' },
  { slug: 'namangan', name: 'Namangan' },
  { slug: 'navoiy', name: 'Navoiy' },
  { slug: 'qashqadaryo', name: 'Qashqadaryo' },
  { slug: 'qoraqalpogiston', name: "Qoraqalpog'iston Respublikasi" },
  { slug: 'samarqand', name: 'Samarqand' },
  { slug: 'sirdaryo', name: 'Sirdaryo' },
  { slug: 'surxondaryo', name: 'Surxondaryo' },
] as const

export type RegionSlug = (typeof REGIONS)[number]['slug']
