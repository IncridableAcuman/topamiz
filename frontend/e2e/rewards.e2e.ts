import { type APIRequestContext, type Page, expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack with PAYMENTS_MODE=sandbox (make api-e2e). The test plays Payme:
// it calls the merchant endpoint with JSON-RPC exactly as Payme's sandbox does.
test.describe.configure({ mode: 'serial' })

// Letters keep it from forming a card or phone number with nearby digits (contactguard, D7).
const run = `r${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`
const password = 'parol2026x'
const api = `http://localhost:${process.env.E2E_API_PORT ?? '8080'}`
const paymeAuth = 'Basic ' + Buffer.from('Paycom:e2e-sandbox-key').toString('base64')
const title = `Qora hamyon topildi ${run}`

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

async function payme(request: APIRequestContext, method: string, params: Record<string, unknown>) {
  const res = await request.post(`${api}/api/v1/payments/payme`, { headers: { Authorization: paymeAuth }, data: { method, params, id: 1 } })
  expect(res.status()).toBe(200)
  return (await res.json()) as { result?: Record<string, unknown>; error?: { code: number } }
}

test('approved claim → reward offer → counter → accept → Payme sandbox payment → history', async ({ browser, request }) => {
  const finder = await browser.newPage({ locale: 'uz-UZ' })
  const owner = await browser.newPage({ locale: 'uz-UZ' })
  await registerVerified(finder, request, `e2e-rf-${run}@topamiz.uz`, 'Topuvchi Mukofot')
  await registerVerified(owner, request, `e2e-ro-${run}@topamiz.uz`, 'Egasi Mukofot')

  // A found item without questions; the owner claims, the finder approves.
  await finder.goto('/post?kind=found')
  await finder.getByLabel('Sarlavha').fill(title)
  await finder.getByLabel('Toifa').selectOption('wallets')
  await finder.getByLabel('Viloyat').selectOption('tashkent-city')
  await finder.getByLabel('Tavsif').fill('Bekatda qora charm hamyon topdim.')
  await finder.getByRole('button', { name: /Davom etish/ }).click()
  await finder.getByLabel('Faqat sizga ko‘rinadi').fill(`Ichida kutubxona kartasi ${run}`)
  await finder.getByRole('button', { name: /Davom etish/ }).click()
  await finder.getByRole('button', { name: 'E’lonni joylash' }).click()
  await expect(finder).toHaveURL(/\/listings\/[0-9a-f-]{36}$/)
  const listingUrl = finder.url()

  await owner.goto(listingUrl)
  await owner.getByRole('link', { name: 'Bu meniki' }).click()
  await owner.getByLabel('Buyum tavsifi va dalil').fill('Qora charm hamyon, ichida kutubxona kartasi va eski chipta bor.')
  await owner.getByRole('checkbox').check()
  await owner.getByRole('button', { name: 'Arizani yuborish' }).click()
  await expect(owner).toHaveURL(/\/claims\/[0-9a-f-]{36}$/)
  const claimUrl = owner.url()

  await finder.goto(claimUrl)
  await finder.getByRole('button', { name: 'Tasdiqlash' }).click()
  await finder.getByRole('alertdialog').getByRole('button', { name: 'Tasdiqlash' }).click()
  await expect(finder.getByText(/Siz bu arizani tasdiqladingiz/)).toBeVisible()

  // The owner offers; a card number in the note is refused (D7).
  await owner.reload()
  const ownerPanel = owner.getByRole('region', { name: /Mukofot/ })
  await ownerPanel.getByLabel('Mukofot summasi (so‘m)').fill('100000')
  await ownerPanel.getByLabel('Izoh (ixtiyoriy)').fill('Kartam 8600 1234 5678 9012')
  await ownerPanel.getByRole('button', { name: 'Taklif yuborish' }).click()
  await expect(ownerPanel.getByRole('alert')).toContainText('platforma orqali')
  await ownerPanel.getByLabel('Izoh (ixtiyoriy)').fill('Rahmat!')
  await ownerPanel.getByRole('button', { name: 'Taklif yuborish' }).click()
  await expect(ownerPanel.getByText('Sizning taklifingiz')).toBeVisible()

  // The finder counters; the owner accepts at 120 000 so'm (10% → finder gets 108 000).
  await finder.reload()
  const finderPanel = finder.getByRole('region', { name: /Mukofot/ })
  await expect(finderPanel.getByText('Platforma komissiyasi (10%)')).toBeVisible()
  await finderPanel.getByLabel('Mukofot summasi (so‘m)').fill('120000')
  await finderPanel.getByRole('button', { name: 'Qarshi taklif' }).click()
  await expect(finderPanel.getByText('Sizning taklifingiz')).toBeVisible()

  await owner.reload()
  await ownerPanel.getByRole('button', { name: "Qabul qilish — 120 000 so'm" }).click()
  await expect(ownerPanel.getByText("108 000 so'm")).toBeVisible()

  // Pay: the browser goes to Payme's sandbox checkout (stubbed here).
  let checkout = ''
  await owner.route('https://checkout.test.paycom.uz/**', (route) => {
    checkout = route.request().url()
    return route.fulfill({ contentType: 'text/html', body: '<h1>Payme sandbox</h1>' })
  })
  await ownerPanel.getByRole('button', { name: "Payme orqali to‘lash — 120 000 so'm" }).click()
  await expect(owner.getByRole('heading', { name: 'Payme sandbox' })).toBeVisible()
  const params = Buffer.from(checkout.split('/').pop()!, 'base64').toString()
  expect(params).toContain('m=e2e-merchant;')
  expect(params).toContain(';a=12000000;')
  const paymentId = /ac\.order_id=([0-9a-f-]{36})/.exec(params)![1]

  // Payme's calls; until PerformTransaction the payment stays pending.
  const account = { order_id: paymentId }
  expect((await payme(request, 'CheckPerformTransaction', { amount: 12_000_000, account })).result).toEqual({ allow: true })
  expect((await payme(request, 'CheckPerformTransaction', { amount: 100, account })).error?.code).toBe(-31001)
  const paymeId = `e2e-${run}`
  await payme(request, 'CreateTransaction', { id: paymeId, time: Date.now(), amount: 12_000_000, account })
  await owner.goto(`/payments/${paymentId}`)
  await expect(owner.getByText(/Payme natijasini kutyapmiz/)).toBeVisible()
  expect((await payme(request, 'PerformTransaction', { id: paymeId })).result?.state).toBe(2)
  await expect(owner.getByText("To‘lov muvaffaqiyatli! 120 000 so'm qabul qilindi.")).toBeVisible({ timeout: 10_000 })

  // The finder sees the payment and that the share waits for an approved payout model.
  await finder.reload()
  await expect(finderPanel.getByText("Mukofot to‘landi. Sizning ulushingiz: 108 000 so'm")).toBeVisible()
  await expect(finderPanel.getByText(/qonuniy model tasdiqlangach/)).toBeVisible()

  await owner.goto('/account/payments')
  await expect(owner.getByText(title)).toBeVisible()
  await expect(owner.getByText('Siz to‘lovchi')).toBeVisible()

  // Close the found listing so later runs start from a clean feed.
  await finder.goto(listingUrl)
  await finder.getByRole('button', { name: 'Yopish' }).click()
  await finder.getByRole('radio', { name: 'Buyum egasiga qaytdi' }).check()
  await finder.getByRole('alertdialog').getByRole('button', { name: 'E’lonni yopish' }).click()
  await expect(finder.getByText('Bu e’lon yopilgan.')).toBeVisible()
  await Promise.all([owner.close(), finder.close()])
})
