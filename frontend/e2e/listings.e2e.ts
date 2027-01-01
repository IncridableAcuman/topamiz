import { type Page, expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack: needs the API, PostgreSQL, Redis, S3 and Mailpit (see README).
test.describe.configure({ mode: 'serial' })

// Letters keep it from forming a card or phone number with nearby digits (contactguard, D7).
const run = `r${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`
const email = `e2e-l-${run}@topamiz.uz`
const password = 'parol2026x'
const title = `Kalitlar to‘plami ${run}`
const secret = `Brelokda qizil yulduz ${run}`

/** A 640×480 JPEG drawn in the browser (no binary fixtures in the repo). */
async function photo(page: Page) {
  const b64 = await page.evaluate(() => {
    const c = document.createElement('canvas')
    c.width = 640
    c.height = 480
    const g = c.getContext('2d')!
    g.fillStyle = '#0f766e'
    g.fillRect(0, 0, 640, 480)
    g.fillStyle = '#fbbf24'
    g.beginPath()
    g.arc(320, 240, 120, 0, Math.PI * 2)
    g.fill()
    return c.toDataURL('image/jpeg', 0.9).split(',')[1]
  })
  return { name: 'kalit.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(b64, 'base64') }
}

test('post a found item with a photo → public view hides secrets → search → close', async ({ page, request, browser }) => {
  await page.goto('/register')
  await page.getByLabel('Ism va familiya').fill('Topuvchi Test')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Parol', { exact: true }).fill(password)
  await page.getByLabel('Parolni takrorlang').fill(password)
  await page.getByRole('checkbox').check()
  await page.getByRole('button', { name: 'Hisob yaratish' }).click()
  await expect(page).toHaveURL(/\/account$/)

  // Posting needs a verified email.
  await page.goto('/post')
  await expect(page.getByRole('heading', { name: 'Avval emailingizni tasdiqlang' })).toBeVisible()
  const token = await tokenFromMail(request, email, /tasdiqlang/)
  await page.goto(`/verify-email?token=${token}`)
  await expect(page.getByRole('heading', { name: 'Email tasdiqlandi' })).toBeVisible()

  await page.goto('/found')
  await page.getByRole('main').getByRole('link', { name: /E.lon berish/ }).first().click()
  await expect(page).toHaveURL(/\/post\?kind=found/)
  await page.getByLabel('Sarlavha').fill(title)
  await page.getByLabel('Toifa').selectOption('keys')
  await page.getByLabel('Viloyat').selectOption('tashkent-city')
  await page.getByLabel('Aniq joy').fill('Chilonzor metro bekati')
  await page.getByLabel('Rangi').fill('kumushrang')
  await page.getByLabel('Tavsif').fill('Uchta kalit, metall halqada.')
  await page.getByRole('button', { name: /Davom etish/ }).click()
  await page.getByLabel('Faqat sizga ko‘rinadi').fill(secret)
  await page.getByRole('button', { name: /Davom etish/ }).click()
  await page.getByLabel('Rasmlar').setInputFiles(await photo(page))
  await expect(page.getByText('Muqova')).toBeVisible()
  await page.getByRole('button', { name: 'E’lonni joylash' }).click()

  await expect(page.getByText('E’lon joylandi!')).toBeVisible()
  await expect(page).toHaveURL(/\/listings\/[0-9a-f-]{36}$/)
  const url = page.url()
  await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible()
  await expect(page.getByText('Bu sizning e’loningiz.')).toBeVisible()
  await expect(page.getByText(secret)).toBeVisible()
  const img = page.getByRole('img', { name: '1-rasm' }).first()
  await expect(img).toBeVisible()
  expect(await img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0)

  // A visitor sees the listing and its photo, but never the private details.
  const guest = await browser.newPage({ locale: 'uz-UZ' })
  await guest.goto(url)
  await expect(guest.getByRole('heading', { level: 1, name: title })).toBeVisible()
  // Guests are sent to sign in before they can claim.
  await expect(guest.getByRole('link', { name: 'Bu meniki' })).toHaveAttribute('href', /\/login\?next=.*claim/)
  await expect(guest.getByText(secret)).toHaveCount(0)
  await expect(guest.getByRole('button', { name: 'Yopish' })).toHaveCount(0)
  // …and finds it through search.
  await guest.goto(`/found?q=${encodeURIComponent(run)}`)
  await expect(guest.getByRole('link', { name: new RegExp(title) })).toBeVisible()
  await expect(guest.getByText('1 ta e’lon')).toBeVisible()

  // The owner closes it; it leaves the public feed.
  await page.getByRole('button', { name: 'Yopish' }).click()
  await page.getByRole('radio', { name: 'Buyum egasiga qaytdi' }).check()
  await page.getByRole('alertdialog').getByRole('button', { name: 'E’lonni yopish' }).click()
  await expect(page.getByText('Bu e’lon yopilgan.')).toBeVisible()
  await guest.reload()
  await expect(guest.getByText('Hech narsa topilmadi')).toBeVisible()

  // It stays in "My listings" with its status.
  await page.goto('/account/listings')
  await expect(page.getByText(title)).toBeVisible()
  await expect(page.getByText('Yopilgan').first()).toBeVisible()
  await guest.close()
})
