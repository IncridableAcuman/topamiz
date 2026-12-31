import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import i18n, { detectLanguage, setLanguage, STORAGE_KEY } from '@/i18n'
import { mockApi } from '@/test/fetch-mock'
import { renderApp } from '@/test/render'

describe('i18n', () => {
  it('detects ru/en from the browser and falls back to Uzbek', () => {
    const langs = Object.getOwnPropertyDescriptor(window.navigator, 'languages')
    const set = (v: string[]) => Object.defineProperty(window.navigator, 'languages', { value: v, configurable: true })
    set(['ru-RU', 'en']); expect(detectLanguage()).toBe('ru')
    set(['en-US']); expect(detectLanguage()).toBe('en')
    set(['de-DE', 'tr']); expect(detectLanguage()).toBe('uz')
    localStorage.setItem(STORAGE_KEY, 'en'); set(['ru-RU']); expect(detectLanguage()).toBe('en')
    if (langs) Object.defineProperty(window.navigator, 'languages', langs)
    else delete (window.navigator as { languages?: unknown }).languages
  })

  it('switches the UI to Russian from the header and remembers it', async () => {
    mockApi()
    const user = userEvent.setup()
    renderApp('/login')
    expect(await screen.findByRole('heading', { name: 'Hisobingizga kiring' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Til' }))
    await user.click(await screen.findByRole('menuitem', { name: /Русский/ }))
    expect(await screen.findByRole('heading', { name: 'Вход в аккаунт' })).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: 'Потерянные' }).length).toBeGreaterThan(0)
    expect(screen.getByLabelText('Пароль')).toBeInTheDocument()
    expect(document.documentElement.lang).toBe('ru')
    expect(document.title).toBe('TOPAMIZ — Потеряли? Найдём.')
    expect(localStorage.getItem(STORAGE_KEY)).toBe('ru')
  })

  it('shows client validation messages in the current language', async () => {
    mockApi()
    await act(() => setLanguage('en'))
    const user = userEvent.setup()
    renderApp('/login')
    await user.click(await screen.findByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('Enter your email')).toBeInTheDocument()
    await act(() => i18n.changeLanguage('ru'))
    expect(await screen.findByText('Введите email')).toBeInTheDocument()
  })

  it('sends Accept-Language with every API request', async () => {
    const m = mockApi()
    await act(() => setLanguage('ru'))
    renderApp('/')
    await waitFor(() => expect(m.count('GET /api/v1/meta')).toBeGreaterThan(0))
    const headers = m.calls.find((c) => c.key === 'GET /api/v1/meta')!.init.headers as Record<string, string>
    expect(headers['Accept-Language']).toBe('ru')
  })
})

describe('word-order slots', () => {
  it('keeps intentionally empty strings instead of falling back to Uzbek', async () => {
    await act(() => i18n.changeLanguage('en'))
    expect(i18n.t('register.termsSuffix')).toBe('')
    await act(() => i18n.changeLanguage('uz'))
    expect(i18n.t('register.termsPrefix')).toBe('')
  })
})
