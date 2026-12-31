import type { RouteObject } from 'react-router'
import { RootLayout } from '@/components/layout/root-layout'
import { GuestOnly, RequireAuth } from '@/features/auth/guards'
import { ComingSoonPage } from '@/pages/coming-soon-page'
import { HomePage } from '@/pages/home/home-page'
import { NotFoundPage } from '@/pages/not-found-page'
import { AccountLayout, ForgotPasswordPage, LoginPage, ProfilePage, RegisterPage, ResetPasswordPage, SecurityPage, VerifyEmailPage } from './lazy-pages'

export const routes: RouteObject[] = [
  {
    element: <RootLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: 'lost', element: <ComingSoonPage titleKey="comingSoon.lostTitle" phase="Phase 2" /> },
      { path: 'found', element: <ComingSoonPage titleKey="comingSoon.foundTitle" phase="Phase 2" /> },
      { path: 'post', element: <RequireAuth><ComingSoonPage titleKey="comingSoon.postTitle" phase="Phase 2" /></RequireAuth> },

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
