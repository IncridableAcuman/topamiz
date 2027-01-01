import { type APIRequestContext, type Page, expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack (API + worker, PostgreSQL, Redis, S3, Mailpit): see README.
test.describe.configure({ mode: 'serial' })

// Letters keep it from forming a card or phone number with nearby digits (contactguard, D7).
const run = `r${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`
const password = 'parol2026x'
const lostTitle = `Qora Samsung Galaxy S23 ${run}`
const foundTitle = `Samsung S23 telefon topildi ${run}`
const ownerSecret = `IMEI oxiri 4821 ${run}`
const finderSecret = `Ekranida chiziq bor ${run}`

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

async function post(page: Page, kind: 'lost' | 'found', o: { title: string; color: string; secret: string; description: string }) {
  await page.goto(`/post?kind=${kind}`)
  await page.getByLabel('Sarlavha').fill(o.title)
  await page.getByLabel('Toifa').selectOption('phones')
  await page.getByLabel('Viloyat').selectOption('tashkent-city')
  await page.getByLabel('Aniq joy').fill('Chilonzor metro bekati')
  await page.getByLabel('Rangi').fill(o.color)
  await page.getByLabel('Brend').fill('Samsung')
  await page.getByLabel('Tavsif').fill(o.description)
  await page.getByRole('button', { name: /Davom etish/ }).click()
  await page.getByLabel('Faqat sizga ko‘rinadi').fill(o.secret)
  await page.getByRole('button', { name: /Davom etish/ }).click()
  await page.getByRole('button', { name: 'E’lonni joylash' }).click()
  await expect(page).toHaveURL(/\/listings\/[0-9a-f-]{36}$/)
  return page.url()
}

test('lost + found → automatic match → notification → explanation → report', async ({ browser, request }) => {
  const owner = await browser.newPage({ locale: 'uz-UZ' })
  const finder = await browser.newPage({ locale: 'uz-UZ' })
  await registerVerified(owner, request, `e2e-mo-${run}@topamiz.uz`, 'Egasi Test')
  await registerVerified(finder, request, `e2e-mf-${run}@topamiz.uz`, 'Topuvchi Test')

  const lostUrl = await post(owner, 'lost', { title: lostTitle, color: 'qora', secret: ownerSecret, description: 'Ko‘k silikon g‘ilofda, metroda tushib qoldi.' })
  // The shared dev database may hold other runs' items; this run's found item does not exist yet.
  await expect(owner.getByRole('region', { name: /Mos kelishi mumkin/ })).toBeVisible()
  await expect(owner.getByText(foundTitle)).toHaveCount(0)

  const foundUrl = await post(finder, 'found', { title: foundTitle, color: 'чёрный', secret: finderSecret, description: 'Ko‘k g‘ilofli telefon, metro bekatida topdim.' })

  // The worker matches in the background; the owner sees it after a reload.
  await expect(async () => {
    await owner.reload()
    await expect(owner.getByRole('button', { name: /Bildirishnomalar: \d+ ta yangi/ }).first()).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 20_000 })
  const section = owner.getByRole('region', { name: /Mos kelishi mumkin/ })
  await expect(section.getByText(foundTitle)).toBeVisible()
  await expect(section.getByText('Algoritm taklifi').first()).toBeVisible()

  await owner.getByRole('button', { name: /Bildirishnomalar/ }).first().click()
  await owner.getByText(`«${lostTitle}» uchun mos topilma: «${foundTitle}»`).click()
  await expect(owner).toHaveURL(/\/matches\/[0-9a-f-]{36}$/)
  const matchUrl = owner.url()
  await expect(owner.getByText(/Bu egalikning isboti emas/)).toBeVisible()
  await expect(owner.getByText('Bir xil toifa: Telefonlar')).toBeVisible()
  await expect(owner.getByText(/^Rang bir xil:/)).toBeVisible()
  await expect(owner.getByText(/^Brend bir xil:/)).toBeVisible()
  await expect(owner.getByText('Ikkalasi ham Toshkent shahri', { exact: false })).toBeVisible()
  // Each side sees only its own private details — never the other side's.
  await expect(owner.getByText(finderSecret)).toHaveCount(0)
  expect(await owner.content()).not.toContain(finderSecret)

  // The finder got the same suggestion from the other side.
  await finder.goto(matchUrl)
  await expect(finder.getByText('Algoritm taklifi')).toBeVisible()
  await expect(finder.getByText(lostTitle).first()).toBeVisible()
  expect(await finder.content()).not.toContain(ownerSecret)

  // A stranger cannot open it.
  const stranger = await browser.newPage({ locale: 'uz-UZ' })
  await registerVerified(stranger, request, `e2e-ms-${run}@topamiz.uz`, 'Begona Test')
  await stranger.goto(matchUrl)
  await expect(stranger.getByText('U o‘chirilgan yoki sizga tegishli emas.')).toBeVisible()

  // The owner reports it as wrong; it moves to the hidden tab.
  await owner.getByRole('button', { name: 'Noto‘g‘ri moslik' }).click()
  await owner.getByRole('radio', { name: 'Bu boshqa buyum' }).check()
  await owner.getByRole('alertdialog').getByRole('button', { name: 'Yuborish' }).click()
  await expect(owner.getByText('Siz bu moslikni noto‘g‘ri deb belgilagansiz.')).toBeVisible()
  await owner.goto('/account/matches')
  await expect(owner.getByText(foundTitle)).toHaveCount(0)
  await owner.getByRole('tab', { name: 'Yashirilganlar' }).click()
  await expect(owner.getByText(foundTitle)).toBeVisible()

  // Search: a Cyrillic query and the colour filter find the found item.
  await stranger.goto(`/found?q=${encodeURIComponent('самсунг ' + run)}&color=black`)
  await expect(stranger.getByRole('link', { name: new RegExp(foundTitle) })).toBeVisible()
  await stranger.getByRole('button', { name: 'Xarita' }).click()
  await expect(stranger.getByRole('button', { name: 'Toshkent shahri: 1 ta e’lon' })).toBeVisible()

  // Close both listings so later runs start from a clean feed.
  for (const [page, url] of [[owner, lostUrl], [finder, foundUrl]] as const) {
    await page.goto(url)
    await page.getByRole('button', { name: 'Yopish' }).click()
    await page.getByRole('radio', { name: 'Buyum egasiga qaytdi' }).check()
    await page.getByRole('alertdialog').getByRole('button', { name: 'E’lonni yopish' }).click()
    await expect(page.getByText('Bu e’lon yopilgan.')).toBeVisible()
  }

  await Promise.all([owner.close(), finder.close(), stranger.close()])
})
