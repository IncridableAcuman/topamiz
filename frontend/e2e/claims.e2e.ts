import { type APIRequestContext, type Page, expect, test } from '@playwright/test'
import { tokenFromMail } from './mailpit'

// Full stack (API + worker, PostgreSQL, Redis, S3, Mailpit): see README.
test.describe.configure({ mode: 'serial' })

// Letters keep it from forming a card or phone number with nearby digits (contactguard, D7).
const run = `r${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`
const password = 'parol2026x'
const foundTitle = `Kumush soat topildi ${run}`
const finderSecret = `Orqa qopqoqda "A.K. 2019" yozuvi ${run}`
const answer = `Orqasida A.K. 2019 deb o‘yilgan ${run}`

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

test('found listing with questions → claim → follow-up → approval → dispute', async ({ browser, request }) => {
  const finder = await browser.newPage({ locale: 'uz-UZ' })
  const owner = await browser.newPage({ locale: 'uz-UZ' })
  const stranger = await browser.newPage({ locale: 'uz-UZ' })
  await registerVerified(finder, request, `e2e-cf-${run}@topamiz.uz`, 'Topuvchi Claim')
  await registerVerified(owner, request, `e2e-co-${run}@topamiz.uz`, 'Egasi Claim')
  await registerVerified(stranger, request, `e2e-cs-${run}@topamiz.uz`, 'Begona Claim')

  // The finder posts a found item with a private verification question.
  await finder.goto('/post?kind=found')
  await finder.getByLabel('Sarlavha').fill(foundTitle)
  await finder.getByLabel('Toifa').selectOption('jewelry')
  await finder.getByLabel('Viloyat').selectOption('tashkent-city')
  await finder.getByLabel('Aniq joy').fill('Amir Temur xiyoboni')
  await finder.getByLabel('Rangi').fill('kumush')
  await finder.getByLabel('Tavsif').fill('Skameyka yonida kumush rangli qo‘l soati topdim.')
  await finder.getByRole('button', { name: /Davom etish/ }).click()
  await finder.getByLabel('Faqat sizga ko‘rinadi').fill(finderSecret)
  await finder.getByRole('button', { name: 'Savol qo‘shish' }).click()
  await finder.getByPlaceholder(/ekran fonida nima/i).fill('Soatning orqa qopqog‘ida nima yozilgan?')
  await finder.getByRole('button', { name: /Davom etish/ }).click()
  await finder.getByRole('button', { name: 'E’lonni joylash' }).click()
  await expect(finder).toHaveURL(/\/listings\/[0-9a-f-]{36}$/)
  const listingUrl = finder.url()
  await expect(finder.getByRole('heading', { name: /Egalik arizalari/ })).toBeVisible()
  await expect(finder.getByLabel('1')).toHaveValue('Soatning orqa qopqog‘ida nima yozilgan?')

  // The owner claims it, answering privately.
  await owner.goto(listingUrl)
  await owner.getByRole('link', { name: 'Bu meniki' }).click()
  await expect(owner.getByRole('heading', { name: 'Egalik arizasi' })).toBeVisible()
  await owner.getByLabel(/orqa qopqog/).fill(answer)
  await owner.getByLabel('Buyum tavsifi va dalil').fill('Kumush Casio soat, qora charm tasmali, bilakuzuk teshigi kengaytirilgan.')
  await owner.getByRole('checkbox').check()
  await owner.getByRole('button', { name: 'Arizani yuborish' }).click()
  await expect(owner).toHaveURL(/\/claims\/[0-9a-f-]{36}$/)
  const claimUrl = owner.url()
  await expect(owner.getByText('Ko‘rib chiqilmoqda').first()).toBeVisible()
  // The claimant never sees the finder's secret or risk warnings.
  expect(await owner.content()).not.toContain(finderSecret)

  // A stranger cannot open the claim, nor see the answer via the listing.
  await stranger.goto(claimUrl)
  await expect(stranger.getByText('Ariza topilmadi')).toBeVisible()
  await stranger.goto(listingUrl)
  expect(await stranger.content()).not.toContain(answer)

  // The finder reviews: answer next to the secret, asks a follow-up.
  await finder.goto('/account/claims')
  await finder.getByRole('link', { name: new RegExp(foundTitle) }).click()
  await expect(finder).toHaveURL(claimUrl)
  await expect(finder.getByText(answer)).toBeVisible()
  await expect(finder.getByText(finderSecret)).toBeVisible()
  await finder.getByRole('button', { name: 'Qo‘shimcha savol' }).click()
  await finder.getByRole('alertdialog').getByPlaceholder(/stiker bor/).fill('Tasmaning rangi qanday?')
  await finder.getByRole('alertdialog').getByRole('button', { name: 'Yuborish' }).click()
  await expect(finder.getByText(/Ariza beruvchi qo‘shimcha savollarga javob berishi kerak/)).toBeVisible()

  // The owner answers the follow-up.
  await owner.reload()
  await owner.getByLabel('Tasmaning rangi qanday?').fill('Qora charm')
  await owner.getByRole('button', { name: 'Javoblarni yuborish' }).click()
  await expect(owner.getByText(/Topgan inson javoblarni tekshirmoqda/)).toBeVisible()

  // The finder approves.
  await finder.reload()
  await expect(finder.getByText('Qora charm', { exact: true })).toBeVisible()
  await finder.getByRole('button', { name: 'Tasdiqlash' }).click()
  await finder.getByRole('alertdialog').getByRole('button', { name: 'Tasdiqlash' }).click()
  await expect(finder.getByText(/Siz bu arizani tasdiqladingiz/)).toBeVisible()

  // The owner sees the approval and the notification.
  await owner.reload()
  await expect(owner.getByText(/buyum sizniki ekanini tasdiqladi/)).toBeVisible()
  await expect(owner.getByRole('button', { name: /Bildirishnomalar: \d+ ta yangi/ }).first()).toBeVisible()

  // The finder opens a dispute; the owner sees it without the description.
  const description = `Ariza beruvchi boshqa odam ekanini bildim ${run}`
  await finder.getByRole('button', { name: /Nizo ochish/ }).click()
  await finder.getByRole('alertdialog').getByLabel('Batafsil').fill(description)
  await finder.getByRole('alertdialog').getByRole('button', { name: 'Nizoni yuborish' }).click()
  await expect(finder.getByText('Nizo holati')).toBeVisible()
  await expect(finder.getByRole('region', { name: 'Nizo holati' }).getByText(description)).toBeVisible()
  await owner.reload()
  await expect(owner.getByText('Nizo holati')).toBeVisible()
  expect(await owner.content()).not.toContain(description)
})
