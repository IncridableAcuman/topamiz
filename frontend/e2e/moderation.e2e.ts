import { execFileSync } from 'node:child_process'
import { type APIRequestContext, type Page, expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack (make up; E2E_FULL_STACK=1). A visitor reports a listing, a
// moderator removes it from the admin panel, the owner sees why.
test.describe.configure({ mode: 'serial' })

// Letters keep it from forming a card or phone number with nearby digits (contactguard, D7).
const run = `r${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`
const password = 'parol2026x'
const title = `Arzon iPhone sotiladi ${run}`

async function registerVerified(page: Page, request: APIRequestContext, email: string, name: string) {
  await page.goto('/register')
  await page.getByLabel('Ism va familiya').fill(name)
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Parol', { exact: true }).fill(password)
  await page.getByLabel('Parolni takrorlang').fill(password)
  await page.getByRole('checkbox').check()
  await page.getByRole('button', { name: 'Hisob yaratish' }).click()
  await expect(page).toHaveURL(/\/account$/)
  const token = await tokenFromMail(request, email, /tasdiqlang/)
  await page.goto(`/verify-email?token=${token}`)
  await expect(page.getByRole('heading', { name: 'Email tasdiqlandi' })).toBeVisible()
}

test('report → moderator removes with a reason → owner sees it → appeal → another moderator restores', async ({ browser, request }) => {
  test.setTimeout(150_000)
  const owner = await browser.newPage({ locale: 'uz-UZ' })
  const visitor = await browser.newPage({ locale: 'uz-UZ' })
  const mod = await browser.newPage({ locale: 'uz-UZ' })
  const modEmail = `e2e-mod-${run}@topamiz.uz`
  await registerVerified(owner, request, `e2e-mo-${run}@topamiz.uz`, 'Egasi Moderatsiya')
  await registerVerified(visitor, request, `e2e-mv-${run}@topamiz.uz`, 'Mehmon Shikoyat')
  await registerVerified(mod, request, modEmail, 'Moderator Bek')
  execFileSync('make', ['-C', '..', 'admin', `EMAIL=${modEmail}`, 'ROLE=moderator'], { stdio: 'ignore' })

  await owner.goto('/post?kind=lost')
  await owner.getByLabel('Sarlavha').fill(title)
  await owner.getByLabel('Toifa').selectOption('phones')
  await owner.getByLabel('Viloyat').selectOption('tashkent-city')
  await owner.getByLabel('Tavsif').fill('Juda arzon, faqat bugun. Pulni oldindan o‘tkazing.')
  await owner.getByRole('button', { name: /Davom etish/ }).click()
  await owner.getByRole('button', { name: /Davom etish/ }).click()
  await owner.getByRole('button', { name: 'E’lonni joylash' }).click()
  await expect(owner).toHaveURL(/\/listings\/[0-9a-f-]{36}$/)
  const listingUrl = owner.url()
  const listingId = listingUrl.split('/').pop()!

  await visitor.goto(listingUrl)
  await visitor.getByRole('button', { name: 'Shikoyat qilish' }).click()
  await visitor.getByRole('radio', { name: /Firibgarlik/ }).check()
  await visitor.getByLabel('Izoh (ixtiyoriy)').fill('Oldindan pul so‘rayapti')
  await visitor.getByRole('button', { name: 'Yuborish' }).click()
  await expect(visitor.getByText('Rahmat! Moderatorlar tekshiradi.')).toBeVisible()

  // The moderator finds it from the panel's queue.
  // Already signed in since registration; a reload picks up the new role.
  await mod.goto('/')
  await mod.getByRole('button', { name: 'Hisob menyusi' }).click()
  await mod.getByRole('menuitem', { name: 'Boshqaruv paneli' }).click()
  await expect(mod.getByRole('heading', { name: 'Boshqaruv paneli' })).toBeVisible()
  await mod.getByRole('link', { name: /E’lon shikoyatlari/ }).click()
  await mod.locator(`a[href="/admin/listings/${listingId}"]`).click()
  await expect(mod.getByText('Oldindan pul so‘rayapti')).toBeVisible()
  await mod.getByRole('button', { name: 'Olib tashlash' }).click()
  const dialog = mod.getByRole('alertdialog')
  await dialog.getByRole('radio', { name: /Firibgarlik/ }).check()
  await dialog.getByLabel('Egasi uchun izoh').fill('Oldindan to‘lov so‘rash taqiqlangan')
  await dialog.getByRole('button', { name: 'Olib tashlash' }).click()
  await expect(mod.getByRole('button', { name: 'Qayta tiklash' })).toBeVisible()

  // Gone for the public; the owner sees the reason and a notification.
  await visitor.goto(listingUrl)
  await expect(visitor.getByText('E’lon topilmadi', { exact: true })).toBeVisible()
  await owner.reload()
  await expect(owner.getByText(/moderatorlar tomonidan olib tashlandi\. Sabab: Firibgarlik/)).toBeVisible()
  await expect(owner.getByText('Oldindan to‘lov so‘rash taqiqlangan')).toBeVisible()

  // The owner appeals; the moderator who removed it cannot decide, a second one accepts.
  await owner.getByRole('button', { name: 'E’tiroz bildirish' }).click()
  const appeal = owner.getByRole('alertdialog')
  await expect(appeal.getByRole('button', { name: 'Yuborish' })).toBeDisabled()
  await appeal.getByLabel('Sabab').fill('Bu mening haqiqiy e’lonim, matnni noto‘g‘ri yozib qo‘yganman.')
  await appeal.getByLabel('Dalil (ixtiyoriy)').fill(`Telefon qutisi va cheki bor ${run}`)
  await appeal.getByRole('button', { name: 'Yuborish' }).click()
  await expect(owner.getByText('E’tirozingiz ko‘rib chiqilmoqda')).toBeVisible()

  await mod.goto('/admin/appeals')
  const card = mod.getByRole('listitem').filter({ hasText: `Telefon qutisi va cheki bor ${run}` })
  await expect(card).toBeVisible()
  await card.getByRole('button', { name: 'Qabul qilish' }).click()
  await mod.getByRole('alertdialog').getByRole('button', { name: 'Qabul qilish' }).click()
  await expect(mod.getByText(/olib tashlagan moderator emas, boshqasi ko.rib chiqadi/)).toBeVisible()
  await mod.getByRole('alertdialog').getByRole('button', { name: 'Bekor qilish' }).click()

  const mod2 = await browser.newPage({ locale: 'uz-UZ' })
  const mod2Email = `e2e-mod2-${run}@topamiz.uz`
  await registerVerified(mod2, request, mod2Email, 'Moderator Ikki')
  execFileSync('make', ['-C', '..', 'admin', `EMAIL=${mod2Email}`, 'ROLE=moderator'], { stdio: 'ignore' })
  await mod2.goto('/admin/appeals')
  await mod2.getByRole('listitem').filter({ hasText: `Telefon qutisi va cheki bor ${run}` }).getByRole('button', { name: 'Qabul qilish' }).click()
  await mod2.getByRole('alertdialog').getByLabel('Egasi uchun izoh').fill('Tekshirildi, e’lon qaytarildi')
  await mod2.getByRole('alertdialog').getByRole('button', { name: 'Qabul qilish' }).click()
  await expect(mod2.getByText('Qaror saqlandi')).toBeVisible()
  await visitor.goto(listingUrl)
  await expect(visitor.getByRole('heading', { name: title })).toBeVisible()

  // Mobile width: the admin tabs scroll instead of overflowing the page.
  await mod.setViewportSize({ width: 375, height: 800 })
  await mod.goto('/admin')
  await expect(mod.getByRole('heading', { name: 'Boshqaruv paneli' })).toBeVisible()
  const overflow = await mod.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)
})
