import { API_URL } from '@/lib/api'

export function initials(name: string) {
  const parts = name.trim().split(/\s+/)
  return ((parts[0]?.[0] ?? '') + (parts.length > 1 ? (parts[parts.length - 1][0] ?? '') : '')).toUpperCase()
}

/** avatar_url is relative to the API origin. */
export function avatarSrc(url: string | null) {
  return url ? `${API_URL}${url}` : undefined
}
