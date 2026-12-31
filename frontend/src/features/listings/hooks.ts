import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listingsApi } from './api'
import type { CloseReason, Listing, ListingFilter, ListingInput } from './types'

export const listingKeys = {
  all: ['listings'] as const,
  search: (f: ListingFilter) => ['listings', 'search', f] as const,
  detail: (id: string) => ['listings', 'detail', id] as const,
  mine: ['listings', 'mine'] as const,
}

export function useListingSearch(f: ListingFilter, limit = 24) {
  return useInfiniteQuery({
    queryKey: [...listingKeys.search(f), limit],
    queryFn: ({ pageParam }) => listingsApi.search(f, pageParam, limit),
    initialPageParam: 1,
    getNextPageParam: (last) => (last.has_more ? last.page + 1 : undefined),
    staleTime: 30_000,
  })
}

export const useRegionStats = (f: ListingFilter, enabled = true) =>
  useQuery({ queryKey: ['listings', 'stats', f], queryFn: () => listingsApi.regionStats(f), select: (d) => d.items, enabled, staleTime: 30_000 })

export const useListing = (id: string | undefined) =>
  useQuery({ queryKey: listingKeys.detail(id ?? ''), queryFn: () => listingsApi.get(id!), enabled: !!id })

export const useMyListings = () =>
  useInfiniteQuery({
    queryKey: listingKeys.mine,
    queryFn: ({ pageParam }) => listingsApi.mine(pageParam),
    initialPageParam: 1,
    getNextPageParam: (last) => (last.has_more ? last.page + 1 : undefined),
  })

/** After any change: refresh the detail cache directly and refetch lists. */
function useSync() {
  const qc = useQueryClient()
  return (l?: Listing) => {
    if (l) qc.setQueryData(listingKeys.detail(l.id), l)
    void qc.invalidateQueries({ queryKey: ['listings', 'search'] })
    void qc.invalidateQueries({ queryKey: listingKeys.mine })
  }
}

export function useCreateListing() {
  const sync = useSync()
  return useMutation({ mutationFn: (b: ListingInput) => listingsApi.create(b), onSuccess: sync })
}

export function useUpdateListing(id: string) {
  const sync = useSync()
  return useMutation({ mutationFn: (b: ListingInput) => listingsApi.update(id, b), onSuccess: sync })
}

export function useCloseListing(id: string) {
  const sync = useSync()
  return useMutation({ mutationFn: (reason: CloseReason) => listingsApi.close(id, reason), onSuccess: sync })
}

export function useReopenListing(id: string) {
  const sync = useSync()
  return useMutation({ mutationFn: () => listingsApi.reopen(id), onSuccess: sync })
}

export function useDeleteListing(id: string) {
  const qc = useQueryClient()
  const sync = useSync()
  return useMutation({
    mutationFn: () => listingsApi.remove(id),
    onSuccess: () => {
      qc.removeQueries({ queryKey: listingKeys.detail(id) })
      sync()
    },
  })
}

export function useRemoveImage(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (imageId: string) => listingsApi.removeImage(id, imageId),
    onSuccess: (_, imageId) => {
      qc.setQueryData<Listing>(listingKeys.detail(id), (l) => (l ? { ...l, images: l.images.filter((i) => i.id !== imageId) } : l))
      void qc.invalidateQueries({ queryKey: ['listings', 'search'] })
    },
  })
}
