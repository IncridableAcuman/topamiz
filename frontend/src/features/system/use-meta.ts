import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'

export type Meta = {
  name: string
  version: string
  region: string
  currency: string
  locales: string[]
}

export const metaQueryKey = ['system', 'meta'] as const

export function useMeta() {
  return useQuery({
    queryKey: metaQueryKey,
    queryFn: ({ signal }) => api.get<Meta>('/api/v1/meta', { signal }),
    staleTime: 5 * 60_000,
  })
}
