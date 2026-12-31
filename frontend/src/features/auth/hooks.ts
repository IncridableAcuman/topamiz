import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { atLeast } from '@/lib/timing'
import { authApi, usersApi } from './api'
import { broadcastLogout } from './session'
import { useAuthStore } from './store'
import { useAuthTransition } from './transition'

export const sessionsKey = ['auth', 'sessions'] as const

export function useLogin() {
  const setSession = useAuthStore((s) => s.setSession)
  const finish = useAuthTransition((s) => s.finish)
  return useMutation({
    mutationFn: (b: Parameters<typeof authApi.login>[0]) => atLeast(authApi.login(b), 550),
    onSuccess: (r) => {
      // Overlay first, so the redirect happens underneath the welcome card.
      finish('login', r.user)
      setSession(r)
    },
  })
}

/** New accounts are signed in at once; an already registered email gets a message instead. */
export function useRegister() {
  const setSession = useAuthStore((s) => s.setSession)
  const finish = useAuthTransition((s) => s.finish)
  return useMutation({
    mutationFn: (b: Parameters<typeof authApi.register>[0]) => atLeast(authApi.register(b), 650),
    onSuccess: (r) => {
      if ('access_token' in r) {
        finish('register', r.user)
        setSession(r)
      }
    },
  })
}
export const useVerifyEmail = () => useMutation({ mutationFn: authApi.verifyEmail })
export const useResendVerification = () => useMutation({ mutationFn: authApi.resendVerification })
export const useForgotPassword = () => useMutation({ mutationFn: authApi.forgotPassword })
export const useResetPassword = () =>
  useMutation({ mutationFn: ({ token, password }: { token: string; password: string }) => authApi.resetPassword(token, password) })

/** Deletes (anonymizes) the account, then signs out locally everywhere. */
export function useDeleteAccount() {
  const qc = useQueryClient()
  const signOut = useAuthStore((s) => s.signOut)
  const navigate = useNavigate()
  return useMutation({
    mutationFn: authApi.deleteAccount,
    onSuccess: () => {
      void navigate('/', { replace: true })
      signOut()
      broadcastLogout()
      qc.clear()
    },
  })
}

/** Signs out and lands on the home page (never on /login). */
export function useLogout() {
  const qc = useQueryClient()
  const signOut = useAuthStore((s) => s.signOut)
  const { begin, finish } = useAuthTransition()
  const navigate = useNavigate()
  return useMutation({
    mutationFn: () => atLeast(authApi.logout(), 700),
    onMutate: () => begin('logout'),
    // Sign out locally even if the request fails (e.g. offline).
    onSettled: () => {
      void navigate('/', { replace: true })
      signOut()
      broadcastLogout()
      qc.clear()
      finish('logout')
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
