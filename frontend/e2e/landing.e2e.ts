import { expect, test } from '@playwright/test'

test('landing page renders and search navigates', async ({ page, isMobile }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Topamiz')

  if (isMobile) {
    await page.getByRole('button', { name: 'Menyuni ochish' }).click()
    await expect(page.getByRole('navigation', { name: 'Mobil menyu' })).toBeVisible()
    await page.keyboard.press('Escape')
  } else {
    await expect(page.getByRole('navigation', { name: 'Asosiy menyu' })).toBeVisible()
  }

  const search = page.getByRole('search')
  await search.getByPlaceholder(/qora iPhone/).fill('pasport')
  await search.getByRole('button', { name: /Qidirish/ }).click()
  await expect(page).toHaveURL(/\/lost\?q=pasport/)
})

test('no horizontal overflow', async ({ page }) => {
  await page.goto('/')
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)
})

test('unknown route shows 404', async ({ page }) => {
  await page.goto('/does-not-exist')
  await expect(page.getByRole('heading', { name: /yo‘qolib qolibdi/ })).toBeVisible()
})
