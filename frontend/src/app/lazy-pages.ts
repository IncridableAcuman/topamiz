import { lazy } from 'react'

// Code-split: auth and account pages (forms, zod) load on demand so the
// landing page stays light.
export const LoginPage = lazy(() => import('@/pages/auth/login-page').then((m) => ({ default: m.LoginPage })))
export const RegisterPage = lazy(() => import('@/pages/auth/register-page').then((m) => ({ default: m.RegisterPage })))
export const ForgotPasswordPage = lazy(() => import('@/pages/auth/forgot-password-page').then((m) => ({ default: m.ForgotPasswordPage })))
export const ResetPasswordPage = lazy(() => import('@/pages/auth/reset-password-page').then((m) => ({ default: m.ResetPasswordPage })))
export const VerifyEmailPage = lazy(() => import('@/pages/auth/verify-email-page').then((m) => ({ default: m.VerifyEmailPage })))
export const AccountLayout = lazy(() => import('@/pages/account/account-layout').then((m) => ({ default: m.AccountLayout })))
export const ProfilePage = lazy(() => import('@/pages/account/profile-page').then((m) => ({ default: m.ProfilePage })))
export const SecurityPage = lazy(() => import('@/pages/account/security-page').then((m) => ({ default: m.SecurityPage })))
export const BrowsePage = lazy(() => import('@/pages/listings/browse-page').then((m) => ({ default: m.BrowsePage })))
export const ListingDetailPage = lazy(() => import('@/pages/listings/listing-detail-page').then((m) => ({ default: m.ListingDetailPage })))
export const PostListingPage = lazy(() => import('@/pages/listings/post-listing-page').then((m) => ({ default: m.PostListingPage })))
export const EditListingPage = lazy(() => import('@/pages/listings/edit-listing-page').then((m) => ({ default: m.EditListingPage })))
export const MyMatchesPage = lazy(() => import('@/pages/account/my-matches-page').then((m) => ({ default: m.MyMatchesPage })))
export const MatchDetailPage = lazy(() => import('@/pages/matches/match-detail-page').then((m) => ({ default: m.MatchDetailPage })))
export const ClaimFormPage = lazy(() => import('@/pages/claims/claim-form-page').then((m) => ({ default: m.ClaimFormPage })))
export const ClaimDetailPage = lazy(() => import('@/pages/claims/claim-detail-page').then((m) => ({ default: m.ClaimDetailPage })))
export const MyClaimsPage = lazy(() => import('@/pages/account/my-claims-page').then((m) => ({ default: m.MyClaimsPage })))
export const DisputesPage = lazy(() => import('@/pages/admin/disputes-page').then((m) => ({ default: m.DisputesPage })))
export const DisputeDetailPage = lazy(() => import('@/pages/admin/dispute-detail-page').then((m) => ({ default: m.DisputeDetailPage })))
export const MyListingsPage = lazy(() => import('@/pages/account/my-listings-page').then((m) => ({ default: m.MyListingsPage })))
