import { expect, test } from '@playwright/test'

test('anonymous user can browse, search, filter, paginate, and open details', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Heritage Tracker' })).toBeVisible()
  await expect(page.getByText('Fixture Site 04')).toBeVisible()
  await expect(page.getByText('Page 1 of 2')).toBeVisible()

  await page.getByRole('textbox', { name: 'Keyword' }).fill('fuji')
  await expect(page.getByText('Fixture Site 04')).toBeVisible()
  await page.getByRole('button', { name: 'Search' }).click()
  await expect(page).toHaveURL(/keyword=fuji/)
  await expect(page.getByText('Fujisan, sacred place and source of artistic inspiration')).toBeVisible()
  await expect(page.getByText('Historic Centre of Rome')).toHaveCount(0)

  await page.getByRole('textbox', { name: 'Keyword' }).fill('')
  await page.getByRole('button', { name: 'Search' }).click()
  await expect(page.getByText('Fixture Site 04')).toBeVisible()

  await page.getByRole('combobox', { name: 'Country' }).click()
  await page.getByRole('option', { name: 'Japan' }).click()
  await page.getByRole('button', { name: 'Search' }).click()
  await expect(page).toHaveURL(/country=JP/)
  await expect(page.getByText('Fujisan, sacred place and source of artistic inspiration')).toBeVisible()

  await page.getByRole('combobox', { name: 'Country' }).click()
  await page.getByRole('option', { name: 'All countries' }).click()
  await page.getByRole('button', { name: 'Search' }).click()
  await expect(page.getByText('Page 1 of 2')).toBeVisible()

  await page.getByRole('button', { name: 'Next' }).click()
  await expect(page).toHaveURL(/page=2/)
  await page.reload()
  await expect(page).toHaveURL(/page=2/)
  await page.goBack()
  await expect(page).toHaveURL(/page=1/)

  await page.getByRole('textbox', { name: 'Keyword' }).fill('fuji')
  await page.getByRole('button', { name: 'Search' }).click()
  await page.getByRole('button', { name: 'Fujisan, sacred place and source of artistic inspiration' }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Fujisan, sacred place and source of artistic inspiration' })).toBeVisible()
  await expect(page).toHaveURL(/keyword=fuji/)
  await expect(page.getByText('Mark visited')).toHaveCount(0)
  await page.getByRole('button', { name: 'Close' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)

  const apiBaseUrl = process.env.E2E_API_URL ?? 'http://localhost:8080'
  const sitesResponse = await page.request.get(`${apiBaseUrl}/api/v1/sites?keyword=Fujisan&limit=1`)
  const sitesPayload = (await sitesResponse.json()) as { data: Array<{ id: number }> }
  await page.goto(`/sites/${sitesPayload.data[0].id}`)
  await expect(page).toHaveURL('/')
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Fujisan, sacred place and source of artistic inspiration' })).toBeVisible()
})

test('authenticated users can mark visits and stay isolated', async ({ page }) => {
  await page.goto('/visited')
  await expect(page.getByText('Sign in to view your visited list.')).toBeVisible()

  await page.goto('/?keyword=fuji&country=JP&page=1')
  await page.getByRole('button', { name: 'Test sign in A' }).click()
  await expect(page).toHaveURL(/keyword=fuji/)
  await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible()

  await page.getByRole('button', { name: 'Mark visited' }).click()
  await expect(page.getByRole('button', { name: 'Remove visited' })).toBeVisible()

  await page.getByRole('link', { name: 'Visited' }).click()
  await expect(page.getByText('Fujisan, sacred place and source of artistic inspiration')).toBeVisible()
  await page.getByRole('button', { name: 'Fujisan, sacred place and source of artistic inspiration' }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page).toHaveURL(/\/visited/)
  await page.getByRole('button', { name: 'Close' }).click()

  await page.getByRole('button', { name: 'Sign out' }).click()
  await page.getByRole('button', { name: 'Test sign in B' }).click()
  await page.getByRole('link', { name: 'Visited' }).click()
  await expect(page.getByText('You have not marked any properties as visited.')).toBeVisible()

  await page.goto('/')
  await page.getByRole('button', { name: 'Sign out' }).click()
  await page.goto('/visited')
  await expect(page.getByText('Sign in to view your visited list.')).toBeVisible()
})
