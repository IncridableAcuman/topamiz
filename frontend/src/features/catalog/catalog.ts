import { useQuery } from '@tanstack/react-query'
import type { Language } from '@/i18n'
import { api } from '@/lib/api'

export type Names = { uz: string; ru: string; en: string }
export type Category = { id: number; slug: string; icon: string; names: Names; sensitive: boolean }
export type Region = { id: number; slug: string; names: Names; lat: number; lng: number }

export const nameIn = (n: Names, lang: Language) => n[lang] || n.uz

const STALE = 30 * 60_000 // reference data changes rarely

export const useCategories = () =>
  useQuery({
    queryKey: ['catalog', 'categories'],
    queryFn: () => api.get<{ items: Category[] }>('/api/v1/categories', { skipAuth: true }),
    select: (d) => d.items,
    staleTime: STALE,
  })

export const useRegions = () =>
  useQuery({
    queryKey: ['catalog', 'regions'],
    queryFn: () => api.get<{ items: Region[] }>('/api/v1/regions', { skipAuth: true }),
    select: (d) => d.items,
    staleTime: STALE,
  })
