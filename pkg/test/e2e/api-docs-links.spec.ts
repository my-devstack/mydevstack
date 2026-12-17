import { test, expect } from './fixtures.js'

test.describe.configure({ timeout: 10000 })

const API_DOCS_URL = 'http://localhost:3000/#/api-docs'

test.describe('API Docs Redoc links stay in API Docs view', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto(API_DOCS_URL)
    await page.waitForLoadState('domcontentloaded')
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.locator('.openapi-viewer__redoc')).toBeVisible()
    await expect(page.getByRole('heading', { name: /MyDevStack AWS Proxy API/ })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Management', exact: true })).toBeVisible()
  })

  test('clicking Management service link stays on API Docs', async ({ page }) => {
    const managementLink = page.getByRole('link', { name: 'Management', exact: true })
    await expect(managementLink).toHaveAttribute('href', '/management')
    await managementLink.click()

    await expect(page).toHaveURL(API_DOCS_URL)
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.locator('.openapi-viewer__redoc')).toBeVisible()
    await expect(page.locator('#management')).toBeInViewport()
    await expect(page.locator('[id="management"] h2')).toBeVisible()
  })

  test('clicking S3 service link stays on API Docs', async ({ page }) => {
    const s3Link = page.getByRole('link', { name: 'S3', exact: true })
    await expect(s3Link).toHaveAttribute('href', '/s3')
    await s3Link.click()

    await expect(page).toHaveURL(API_DOCS_URL)
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.locator('.openapi-viewer__redoc')).toBeVisible()
    await expect(page.locator('#s3')).toBeInViewport()
    await expect(page.locator('[id="s3"] h2')).toBeVisible()
  })

  test('clicking GET /health operation link stays on API Docs', async ({ page }) => {
    const healthOp = page.locator('a[href="/management/gethealth"]').first()
    await expect(healthOp).toBeVisible()
    await healthOp.click()

    await expect(page).toHaveURL(API_DOCS_URL)
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.locator('.openapi-viewer__redoc')).toBeVisible()
    await expect(page.locator('[id="management/gethealth"]')).toBeInViewport()
    await expect(page.locator('[id="management/gethealth"] h3')).toBeVisible()
  })
})
