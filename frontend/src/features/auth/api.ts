import { api } from '@/lib/api'
import type { AuthResponse, Me, MessageResponse, Session } from './types'

const A = '/api/v1/auth'

export const authApi = {
  register: (b: { email: string; password: string; full_name: string }) => api.post<AuthResponse | MessageResponse>(`${A}/register`, b, { skipAuth: true }),
  login: (b: { email: string; password: string }) => api.post<AuthResponse>(`${A}/login`, b, { skipAuth: true }),
  refresh: () => api.post<AuthResponse>(`${A}/refresh`, undefined, { skipAuth: true }),
  logout: () => api.post<void>(`${A}/logout`, undefined, { skipAuth: true }),
  verifyEmail: (token: string) => api.post<{ message: string; email: string }>(`${A}/verify-email`, { token }, { skipAuth: true }),
  resendVerification: () => api.post<MessageResponse>(`${A}/resend-verification`),
  forgotPassword: (email: string) => api.post<MessageResponse>(`${A}/forgot-password`, { email }, { skipAuth: true }),
  resetPassword: (token: string, password: string) => api.post<void>(`${A}/reset-password`, { token, password }, { skipAuth: true }),
  changePassword: (b: { current_password: string; new_password: string }) => api.post<void>(`${A}/change-password`, b),
  deleteAccount: (password: string) => api.post<void>(`${A}/delete-account`, { password }),
  sessions: () => api.get<{ items: Session[] }>(`${A}/sessions`),
  revokeSession: (id: string) => api.delete<void>(`${A}/sessions/${id}`),
  revokeOthers: () => api.post<{ revoked: number }>(`${A}/sessions/revoke-others`),
}

export const usersApi = {
  me: () => api.get<Me>('/api/v1/me'),
  updateMe: (b: { full_name: string; phone: string | null }) => api.patch<Me>('/api/v1/me', b),
  uploadAvatar: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return api.put<Me>('/api/v1/me/avatar', fd, { timeoutMs: 60_000 })
  },
  deleteAvatar: () => api.delete<Me>('/api/v1/me/avatar'),
}
