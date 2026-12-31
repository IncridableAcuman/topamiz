import { useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { useAuthStore } from '@/features/auth/store'
import { API_URL, api } from '@/lib/api'
import { type RealtimeEvent, applyEvent } from './events'
import { useRealtimeStore } from './store'

const MAX_DELAY = 30_000

/** ws(s):// URL of the API's realtime endpoint. */
/** Same-origin builds (empty VITE_API_URL) connect to the page's own host. */
export const realtimeURL = (ticket: string, base = API_URL) =>
  `${(base || window.location.origin).replace(/^http/, 'ws')}/api/v1/realtime?ticket=${encodeURIComponent(ticket)}`

/**
 * Keeps one WebSocket open while signed in. A short-lived ticket is fetched
 * for every connection (the access token never goes into a URL). Reconnects
 * with backoff; after a reconnect everything is refetched, because events
 * sent while disconnected are lost.
 */
export function useRealtime() {
  const qc = useQueryClient()
  const userId = useAuthStore((s) => s.user?.id)
  const setConnected = useRealtimeStore((s) => s.setConnected)

  useEffect(() => {
    if (!userId || typeof WebSocket === 'undefined') return
    let ws: WebSocket | null = null
    let timer: ReturnType<typeof setTimeout> | undefined
    let attempt = 0
    let stopped = false
    let everConnected = false

    const schedule = () => {
      if (stopped) return
      const delay = Math.min(MAX_DELAY, 1000 * 2 ** attempt) * (0.5 + Math.random() / 2)
      attempt++
      timer = setTimeout(connect, delay)
    }

    async function connect() {
      if (stopped) return
      if (document.visibilityState === 'hidden' && attempt > 0) {
        // Wait for the tab to come back instead of reconnecting in the background.
        document.addEventListener('visibilitychange', connect, { once: true })
        return
      }
      let ticket: string
      try {
        ticket = (await api.post<{ ticket: string }>('/api/v1/realtime/ticket')).ticket
      } catch {
        schedule()
        return
      }
      if (stopped) return
      const sock = new WebSocket(realtimeURL(ticket))
      ws = sock
      sock.onmessage = (e) => {
        let ev: RealtimeEvent
        try {
          ev = JSON.parse(String(e.data)) as RealtimeEvent
        } catch {
          return
        }
        if (ev.type === 'hello') {
          attempt = 0
          setConnected(true)
          if (everConnected) applyEvent(qc, { type: 'resync' })
          everConnected = true
          return
        }
        applyEvent(qc, ev)
      }
      sock.onclose = () => {
        if (ws === sock) ws = null
        setConnected(false)
        schedule()
      }
    }

    void connect()
    return () => {
      stopped = true
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', connect)
      ws?.close(1000)
      setConnected(false)
    }
  }, [userId, qc, setConnected])
}
