import type { RouteObject } from 'react-router'
import { RootLayout } from '@/components/layout/root-layout'
import { GuestOnly, RequireAuth, RequireStaff } from '@/features/auth/guards'
import { HomePage } from '@/pages/home/home-page'
import { NotFoundPage } from '@/pages/not-found-page'
import {
  AccountLayout,
  AdminAuditPage,
  AdminSystemPage,
  AdminDashboardPage,
  AdminLayout,
  AdminListingReportPage,
  AdminMessageReportPage,
  AdminPaymentsPage,
  AdminReportsPage,
  AdminAppealsPage,
  InfoPage,
  AdminUsersPage,
  BrowsePage,
  PaymentPage,
  PaymentsPage,
  ClaimDetailPage,
  ClaimFormPage,
  ConversationPage,
  MessagesPage,
  DisputeDetailPage,
  DisputesPage,
  MyClaimsPage,
  EditListingPage,
  ListingDetailPage,
  MatchDetailPage,
  MyListingsPage,
  MyMatchesPage,
  PostListingPage,
  ForgotPasswordPage, LoginPage, ProfilePage, RegisterPage, ResetPasswordPage, SecurityPage, VerifyEmailPage } from './lazy-pages'

export const routes: RouteObject[] = [
  {
    element: <RootLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: 'lost', element: <BrowsePage key="lost" kind="lost" /> },
      { path: 'found', element: <BrowsePage key="found" kind="found" /> },
      { path: 'post', element: <RequireAuth><PostListingPage /></RequireAuth> },
      { path: 'listings/:id', element: <ListingDetailPage /> },
      { path: 'listings/:id/edit', element: <RequireAuth><EditListingPage /></RequireAuth> },
      { path: 'matches/:id', element: <RequireAuth><MatchDetailPage /></RequireAuth> },
      { path: 'listings/:id/claim', element: <RequireAuth><ClaimFormPage /></RequireAuth> },
      { path: 'claims/:id', element: <RequireAuth><ClaimDetailPage /></RequireAuth> },
      {
        path: 'admin',
        element: <RequireStaff><AdminLayout /></RequireStaff>,
        children: [
          { index: true, element: <AdminDashboardPage /> },
          { path: 'reports', element: <AdminReportsPage /> },
          { path: 'appeals', element: <AdminAppealsPage /> },
          { path: 'listings/:id', element: <AdminListingReportPage /> },
          { path: 'message-reports/:id', element: <AdminMessageReportPage /> },
          { path: 'disputes', element: <DisputesPage /> },
          { path: 'disputes/:id', element: <DisputeDetailPage /> },
          { path: 'payments', element: <AdminPaymentsPage /> },
          { path: 'users', element: <AdminUsersPage /> },
          { path: 'audit', element: <AdminAuditPage /> },
          { path: 'system', element: <AdminSystemPage /> },
        ],
      },
      { path: 'payments/:id', element: <RequireAuth><PaymentPage /></RequireAuth> },
      { path: 'messages', element: <RequireAuth><MessagesPage /></RequireAuth> },
      { path: 'messages/:id', element: <RequireAuth><ConversationPage /></RequireAuth> },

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
          { path: 'listings', element: <MyListingsPage /> },
          { path: 'matches', element: <MyMatchesPage /> },
          { path: 'claims', element: <MyClaimsPage /> },
          { path: 'payments', element: <PaymentsPage /> },
          { path: 'security', element: <SecurityPage /> },
        ],
      },
      // Rules, privacy, safety and contact: static pages linked from the footer.
      { path: 'terms', element: <InfoPage page="terms" /> },
      { path: 'privacy', element: <InfoPage page="privacy" /> },
      { path: 'safety', element: <InfoPage page="safety" /> },
      { path: 'contact', element: <InfoPage page="contact" /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]
