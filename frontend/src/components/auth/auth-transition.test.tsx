import { act, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { useAuthTransition } from '@/features/auth/transition'
import { AuthTransitionOverlay } from './auth-transition'

afterEach(() => useAuthTransition.setState({ kind: null }))

describe('AuthTransitionOverlay', () => {
  it('greets by first name after login, then disappears', async () => {
    render(<AuthTransitionOverlay />)
    act(() => useAuthTransition.getState().finish('login', { full_name: 'Ali Valiyev', email: 'ali@topamiz.uz' }))
    expect(screen.getByRole('status')).toHaveTextContent('Xush kelibsiz, Ali!')
    await act(() => new Promise((r) => setTimeout(r, 60)))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('explains registration and where the link went', () => {
    render(<AuthTransitionOverlay />)
    act(() => useAuthTransition.getState().finish('register', { full_name: 'Ali Valiyev', email: 'ali@topamiz.uz' }))
    expect(screen.getByRole('status')).toHaveTextContent('Hisobingiz yaratildi!')
    expect(screen.getByRole('status')).toHaveTextContent('ali@topamiz.uz')
  })

  it('shows progress while signing out, then a farewell', () => {
    render(<AuthTransitionOverlay />)
    act(() => useAuthTransition.getState().begin('logout'))
    expect(screen.getByRole('status')).toHaveTextContent('Chiqilmoqda…')
    act(() => useAuthTransition.getState().finish('logout'))
    expect(screen.getByRole('status')).toHaveTextContent('Tizimdan chiqdingiz')
  })
})
