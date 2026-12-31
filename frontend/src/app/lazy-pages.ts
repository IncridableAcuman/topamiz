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
