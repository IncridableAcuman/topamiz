import { api, API_URL } from '@/lib/api'
import type { CloseReason, Listing, ListingFilter, ListingImage, ListingInput, ListingPage, RegionCount } from './types'

const L = '/api/v1/listings'

/** Image URLs come back relative to the API origin. */
export const mediaUrl = (path: string) => (path.startsWith('/') ? API_URL + path : path)

export function qs(f: ListingFilter & { page?: number; limit?: number }) {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(f)) if (v !== undefined && v !== '' && v !== null) p.set(k, String(v))
  const s = p.toString()
  return s ? `?${s}` : ''
}

export const listingsApi = {
  search: (f: ListingFilter, page: number, limit = 24) => api.get<ListingPage>(`${L}${qs({ ...f, page, limit })}`),
  regionStats: (f: ListingFilter) => api.get<{ items: RegionCount[] }>(`${L}/stats/regions${qs(f)}`),
  get: (id: string) => api.get<Listing>(`${L}/${id}`),
  mine: (page = 1) => api.get<ListingPage>(`/api/v1/me/listings?page=${page}`),
  create: (b: ListingInput) => api.post<Listing>(L, b),
  update: (id: string, b: ListingInput) => api.patch<Listing>(`${L}/${id}`, b),
  close: (id: string, reason: CloseReason) => api.post<Listing>(`${L}/${id}/close`, { reason }),
  reopen: (id: string) => api.post<Listing>(`${L}/${id}/reopen`),
  remove: (id: string) => api.delete<void>(`${L}/${id}`),
  addImage: (id: string, file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return api.post<ListingImage>(`${L}/${id}/images`, fd, { timeoutMs: 90_000 })
  },
  removeImage: (id: string, imageId: string) => api.delete<void>(`${L}/${id}/images/${imageId}`),
}
