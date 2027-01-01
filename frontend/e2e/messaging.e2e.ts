import { type APIRequestContext, type Page, expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack (make up; E2E_FULL_STACK=1). Two browsers: the finder and the
// owner talk in the private chat (live over WebSocket) and complete the
// handover with the owner's one-time code.
test.describe.configure({ mode: 'serial' })

// Letters keep it from forming a card or phone number with nearby digits (contactguard, D7).
const run = `r${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`
const password = 'parol2026x'
const title = `Kumush soat topildi ${run}`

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

test('approved claim → private chat (live) → handover code → owner confirms', async ({ browser, request }) => {
  const finder = await browser.newPage({ locale: 'uz-UZ' })
  const owner = await browser.newPage({ locale: 'uz-UZ' })
  await registerVerified(finder, request, `e2e-cf-${run}@topamiz.uz`, 'Topuvchi Chat')
  await registerVerified(owner, request, `e2e-co-${run}@topamiz.uz`, 'Egasi Chat')

  await finder.goto('/post?kind=found')
  await finder.getByLabel('Sarlavha').fill(title)
  await finder.getByLabel('Toifa').selectOption('wallets')
  await finder.getByLabel('Viloyat').selectOption('tashkent-city')
  await finder.getByLabel('Tavsif').fill('Metro bekatida kumush rangli soat topdim.')
  await finder.getByRole('button', { name: /Davom etish/ }).click()
  await finder.getByLabel('Faqat sizga ko‘rinadi').fill(`Orqasida yozuv bor ${run}`)
  await finder.getByRole('button', { name: /Davom etish/ }).click()
  await finder.getByRole('button', { name: 'E’lonni joylash' }).click()
  await expect(finder).toHaveURL(/\/listings\/[0-9a-f-]{36}$/)
  const listingUrl = finder.url()

  await owner.goto(listingUrl)
  await owner.getByRole('link', { name: 'Bu meniki' }).click()
  await owner.getByLabel('Buyum tavsifi va dalil').fill('Kumush soat, orqasida ismim yozilgan, tasmasi qora charm.')
  await owner.getByRole('checkbox').check()
  await owner.getByRole('button', { name: 'Arizani yuborish' }).click()
  await expect(owner).toHaveURL(/\/claims\/[0-9a-f-]{36}$/)
  const claimUrl = owner.url()

  await finder.goto(claimUrl)
  await finder.getByRole('button', { name: 'Tasdiqlash' }).click()
  await finder.getByRole('alertdialog').getByRole('button', { name: 'Tasdiqlash' }).click()
  await expect(finder.getByText(/Siz bu arizani tasdiqladingiz/)).toBeVisible()

  // The owner opens the chat from the claim page.
  await owner.reload()
  await owner.getByRole('link', { name: 'Chatni ochish' }).click()
  await expect(owner).toHaveURL(/\/messages\/[0-9a-f-]{36}$/)
  const chatUrl = owner.url()
  await expect(owner.getByText('Ariza tasdiqlandi — suhbat ochildi')).toBeVisible()

  // The finder waits on the same chat; messages arrive without a reload.
  await finder.goto(chatUrl)
  await expect(finder.getByRole('heading', { name: 'Egasi C.' })).toBeVisible()

  // A phone number is refused and the text is given back (D7).
  const ownerBox = owner.getByRole('textbox', { name: 'Xabar' })
  await ownerBox.fill('Menga +998 90 123 45 67 ga qo‘ng‘iroq qiling')
  await ownerBox.press('Enter')
  await expect(owner.getByRole('alert')).toContainText('platforma orqali')
  await expect(ownerBox).toHaveValue(/\+998/)

  await ownerBox.fill('Assalomu alaykum! Ertaga soat 18:00 da Chorsu metrosi oldida uchrashamizmi?')
  await ownerBox.press('Enter')
  await expect(finder.getByText('Ertaga soat 18:00 da Chorsu metrosi oldida uchrashamizmi?', { exact: false })).toBeVisible()

  const finderBox = finder.getByRole('textbox', { name: 'Xabar' })
  await finderBox.fill('Vaalaykum assalom, kelishdik!')
  await finder.getByRole('button', { name: 'Yuborish' }).click()
  await expect(owner.getByText('Vaalaykum assalom, kelishdik!')).toBeVisible()
  // The finder's message is marked read once the owner has it on screen.
  await expect(finder.getByText('O‘qildi')).toBeVisible()

  // The chat fits a 375px phone without horizontal scrolling.
  await finder.setViewportSize({ width: 375, height: 740 })
  expect(await finder.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  if (process.env.E2E_SHOTS) await finder.screenshot({ path: `${process.env.E2E_SHOTS}/chat-mobile.png` })
  await finder.setViewportSize({ width: 1280, height: 800 })
  if (process.env.E2E_SHOTS) await owner.screenshot({ path: `${process.env.E2E_SHOTS}/chat-desktop.png` })

  // The header shows unread chats; the list shows the conversation.
  await owner.goto('/messages')
  await expect(owner.getByRole('link', { name: /Topuvchi C\./ })).toBeVisible()

  // Handover: the owner gets the code; the finder enters it.
  await owner.goto(claimUrl)
  const ownerHandover = owner.getByRole('region', { name: 'Buyumni topshirish' })
  await ownerHandover.getByRole('button', { name: 'Topshirish kodini olish' }).click()
  const code = ((await ownerHandover.getByTestId('handover-code').textContent()) ?? '').replace(/\D/g, '')
  expect(code).toHaveLength(6)

  if (process.env.E2E_SHOTS) await ownerHandover.screenshot({ path: `${process.env.E2E_SHOTS}/handover-owner.png` })
  await finder.goto(claimUrl)
  const finderHandover = finder.getByRole('region', { name: 'Buyumni topshirish' })
  await expect(finderHandover.getByTestId('handover-code')).toHaveCount(0)
  const wrong = code === '000000' ? '111111' : '000000'
  await finderHandover.getByLabel('Topshirish kodi').fill(wrong)
  await finderHandover.getByRole('button', { name: 'Tasdiqlash va topshirish' }).click()
  await expect(finderHandover.getByRole('alert')).toContainText(/Kod noto.g.ri/)
  await expect(finderHandover.getByText('4 ta urinish qoldi')).toBeVisible()
  await finderHandover.getByLabel('Topshirish kodi').fill(code)
  await finderHandover.getByRole('button', { name: 'Tasdiqlash va topshirish' }).click()
  await expect(finderHandover.getByText(/Egasi buyumni olganini tasdiqlashini kutyapmiz/)).toBeVisible()

  // The owner's panel updates live; the owner confirms receipt.
  await expect(ownerHandover.getByRole('button', { name: 'Buyumni oldim' })).toBeVisible()
  await ownerHandover.getByRole('button', { name: 'Buyumni oldim' }).click()
  await owner.getByRole('alertdialog').getByRole('button', { name: 'Buyumni oldim' }).click()
  await expect(ownerHandover.getByText(/Buyum egasiga qaytdi/)).toBeVisible()
  await expect(finderHandover.getByText(/Buyum egasiga qaytdi/)).toBeVisible()

  // The chat records both steps; the listing is closed as returned.
  await owner.goto(chatUrl)
  await expect(owner.getByText('Topgan inson kodni kiritdi: buyum topshirildi')).toBeVisible()
  await expect(owner.getByText('Egasi buyumni olganini tasdiqladi')).toBeVisible()
  await finder.goto(listingUrl)
  await expect(finder.getByText(/Yopilgan|qaytarildi/i).first()).toBeVisible()
})
