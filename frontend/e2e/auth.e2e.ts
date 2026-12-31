import { expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack: needs the API, PostgreSQL, Redis, S3 and Mailpit (see README).
test.describe.configure({ mode: 'serial' })

const email = `e2e-${Date.now()}-${Math.floor(Math.random() * 1e6)}@topamiz.uz`
const password = 'parol2026x'
const newPassword = 'yangiParol99'
// Phones are unique per account, so every run uses a fresh number.
const phoneDigits = String(Math.floor(Math.random() * 1e7)).padStart(7, '0')

test('register (auto sign-in) → verify email → profile → password → logout', async ({ page, request }) => {
  await page.goto('/register')
  await page.getByLabel('Ism va familiya').fill('Test Foydalanuvchi')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Parol', { exact: true }).fill(password)
  await page.getByLabel('Parolni takrorlang').fill(password)
  await page.getByRole('checkbox').check()
  await page.getByRole('button', { name: 'Hisob yaratish' }).click()

  // Registration signs in at once: welcome overlay, then the profile (never /login).
  await expect(page.getByText('Hisobingiz yaratildi!')).toBeVisible()
  await expect(page).toHaveURL(/\/account$/)
  await expect(page.getByRole('heading', { name: 'Test Foydalanuvchi' })).toBeVisible()
  await expect(page.getByText(/Emailingiz tasdiqlanmagan/)).toBeVisible()
  await page.goto('/login')
  await expect(page).toHaveURL(/\/account$/)

  const token = await tokenFromMail(request, email, /tasdiqlang/)
  await page.goto(`/verify-email?token=${token}`)
  await expect(page.getByRole('heading', { name: 'Email tasdiqlandi' })).toBeVisible()
  await expect(page).not.toHaveURL(/token=/)
  await page.getByRole('link', { name: 'Profilga o‘tish' }).click()
  await expect(page).toHaveURL(/\/account$/)
  await expect(page.getByText(/Emailingiz tasdiqlanmagan/)).toHaveCount(0)

  await page.getByLabel(/Telefon raqami/).fill(`+998 90 ${phoneDigits}`)
  await page.getByRole('button', { name: 'Saqlash' }).click()
  await expect(page.getByText('Ma’lumotlar saqlandi')).toBeVisible()

  // A reload keeps the session (HttpOnly refresh cookie) and the saved phone.
  await page.reload()
  await expect(page.getByLabel(/Telefon raqami/)).toHaveValue(`+99890${phoneDigits}`)

  await page.getByRole('link', { name: 'Xavfsizlik', exact: true }).click()
  await expect(page.getByText('Shu qurilma')).toBeVisible()
  await page.getByLabel('Joriy parol').fill(password)
  await page.getByLabel('Yangi parol', { exact: true }).fill(newPassword)
  await page.getByLabel('Yangi parolni takrorlang').fill(newPassword)
  await page.getByRole('button', { name: 'Parolni yangilash' }).click()
  await expect(page.getByText('Parol o‘zgartirildi')).toBeVisible()

  await page.getByRole('button', { name: 'Hisob menyusi' }).click()
  await page.getByRole('menuitem', { name: /Chiqish/ }).click()
  // Farewell overlay, then the home page — not the login page.
  await expect(page.getByText('Tizimdan chiqdingiz')).toBeVisible()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole('link', { name: 'Kirish' }).first()).toBeVisible()
  await page.goto('/account')
  await expect(page).toHaveURL(/\/login\?next=%2Faccount/)
})

test('forgot password → reset → login with the new password', async ({ page, request }) => {
  await page.goto('/forgot-password')
  await page.getByLabel('Email').fill(email)
  await page.getByRole('button', { name: 'Havola yuborish' }).click()
  await expect(page.getByRole('heading', { name: 'Emailingizni tekshiring' })).toBeVisible()

  const token = await tokenFromMail(request, email, /Parolni tiklash/)
  await page.goto(`/reset-password?token=${token}`)
  await page.getByLabel('Yangi parol').fill('tiklanganParol7')
  await page.getByLabel('Parolni takrorlang').fill('tiklanganParol7')
  await page.getByRole('button', { name: 'Parolni saqlash' }).click()
  await expect(page.getByRole('heading', { name: 'Parol yangilandi' })).toBeVisible()

  // The link is single-use.
  await page.goto(`/reset-password?token=${token}`)
  await page.getByLabel('Yangi parol').fill('boshqaParol77')
  await page.getByLabel('Parolni takrorlang').fill('boshqaParol77')
  await page.getByRole('button', { name: 'Parolni saqlash' }).click()
  await expect(page.getByRole('heading', { name: 'Havola yaroqsiz' })).toBeVisible()

  await page.goto('/login')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Parol', { exact: true }).fill('tiklanganParol7')
  await page.getByRole('button', { name: 'Kirish' }).click()
  await expect(page).toHaveURL(/\/account$/)
})

test('wrong password shows an error and no session is created', async ({ page }) => {
  await page.goto('/login')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Parol', { exact: true }).fill('notMyPassword1')
  await page.getByRole('button', { name: 'Kirish' }).click()
  await expect(page.getByRole('alert')).toContainText("noto'g'ri")
  const cookies = await page.context().cookies()
  expect(cookies.find((c) => c.name === 'topamiz_rt')).toBeUndefined()
})
