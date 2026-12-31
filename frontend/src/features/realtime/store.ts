import { create } from 'zustand'

type RealtimeState = {
  /** A WebSocket is open: polling can stop. */
  connected: boolean
  setConnected: (v: boolean) => void
}

export const useRealtimeStore = create<RealtimeState>((set) => ({
  connected: false,
  setConnected: (connected) => set({ connected }),
}))
