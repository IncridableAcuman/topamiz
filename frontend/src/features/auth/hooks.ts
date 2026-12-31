import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { authApi, usersApi } from './api'
import { broadcastLogout } from './session'
import { useAuthStore } from './store'

export const sessionsKey = ['auth', 'sessions'] as const

export function useLogin() {
  const setSession = useAuthStore((s) => s.setSession)
  return useMutation({ mutationFn: authApi.login, onSuccess: setSession })
}

export const useRegister = () => useMutation({ mutationFn: authApi.register })
export const useVerifyEmail = () => useMutation({ mutationFn: authApi.verifyEmail })
export const useResendVerification = () => useMutation({ mutationFn: authApi.resendVerification })
export const useForgotPassword = () => useMutation({ mutationFn: authApi.forgotPassword })
export const useResetPassword = () =>
  useMutation({ mutationFn: ({ token, password }: { token: string; password: string }) => authApi.resetPassword(token, password) })

export function useLogout() {
  const qc = useQueryClient()
  const clear = useAuthStore((s) => s.clear)
  return useMutation({
    mutationFn: authApi.logout,
    // Sign out locally even if the request fails (e.g. offline).
    onSettled: () => {
      clear()
      broadcastLogout()
      qc.clear()
    },
  })
}

export function useChangePassword() {
  const qc = useQueryClient()
  return useMutation({ mutationFn: authApi.changePassword, onSuccess: () => qc.invalidateQueries({ queryKey: sessionsKey }) })
}

export function useSessions() {
  return useQuery({ queryKey: sessionsKey, queryFn: authApi.sessions, select: (d) => d.items })
}

export function useRevokeSession() {
  const qc = useQueryClient()
  return useMutation({ mutationFn: authApi.revokeSession, onSuccess: () => qc.invalidateQueries({ queryKey: sessionsKey }) })
}

export function useRevokeOtherSessions() {
  const qc = useQueryClient()
  return useMutation({ mutationFn: authApi.revokeOthers, onSuccess: () => qc.invalidateQueries({ queryKey: sessionsKey }) })
}

function useMeMutation<A>(fn: (a: A) => ReturnType<typeof usersApi.me>) {
  const setUser = useAuthStore((s) => s.setUser)
  return useMutation({ mutationFn: fn, onSuccess: setUser })
}

export const useUpdateProfile = () => useMeMutation(usersApi.updateMe)
export const useUploadAvatar = () => useMeMutation(usersApi.uploadAvatar)
export const useDeleteAvatar = () => useMeMutation(() => usersApi.deleteAvatar())
