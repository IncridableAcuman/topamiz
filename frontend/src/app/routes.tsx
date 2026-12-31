import type { RouteObject } from 'react-router'
import { RootLayout } from '@/components/layout/root-layout'
import { GuestOnly, RequireAuth } from '@/features/auth/guards'
import { AccountLayout } from '@/pages/account/account-layout'
import { ProfilePage } from '@/pages/account/profile-page'
import { SecurityPage } from '@/pages/account/security-page'
import { ForgotPasswordPage } from '@/pages/auth/forgot-password-page'
import { LoginPage } from '@/pages/auth/login-page'
import { RegisterPage } from '@/pages/auth/register-page'
import { ResetPasswordPage } from '@/pages/auth/reset-password-page'
import { VerifyEmailPage } from '@/pages/auth/verify-email-page'
import { ComingSoonPage } from '@/pages/coming-soon-page'
import { HomePage } from '@/pages/home/home-page'
import { NotFoundPage } from '@/pages/not-found-page'

export const routes: RouteObject[] = [
  {
    element: <RootLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: 'lost', element: <ComingSoonPage title="Yo‘qolgan buyumlar" phase="Phase 2" /> },
      { path: 'found', element: <ComingSoonPage title="Topilgan buyumlar" phase="Phase 2" /> },
      { path: 'post', element: <RequireAuth><ComingSoonPage title="E’lon berish" phase="Phase 2" /></RequireAuth> },

      { path: 'login', element: <GuestOnly><LoginPage /></GuestOnly> },
      { path: 'register', element: <GuestOnly><RegisterPage /></GuestOnly> },
      { path: 'forgot-password', element: <GuestOnly><ForgotPasswordPage /></GuestOnly> },
      // Reachable whether signed in or not: links arrive by email.
      { path: 'reset-password', element: <ResetPasswordPage /> },
      { path: 'verify-email', element: <VerifyEmailPage /> },

      {
        path: 'account',
        element: <RequireAuth><AccountLayout /></RequireAuth>,
        children: [
          { index: true, element: <ProfilePage /> },
          { path: 'security', element: <SecurityPage /> },
        ],
      },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]
