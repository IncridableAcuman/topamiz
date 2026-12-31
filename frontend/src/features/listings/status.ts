import type { Listing } from './types'

export type DisplayStatus = 'active' | 'closed' | 'expired' | 'removed'

/** "expired" is derived: an active listing past its expires_at. */
export const displayStatus = (l: Pick<Listing, 'status' | 'expired'>): DisplayStatus =>
  l.status === 'active' && l.expired ? 'expired' : l.status
