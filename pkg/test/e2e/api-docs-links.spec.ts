import { test, expect } from './fixtures.js'

test.describe.configure({ timeout: 10000 })

const API_DOCS_URL = 'http://localhost:3000/#/api-docs'

test.describe('API Docs service selector and Redoc links stay in API Docs view', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto(API_DOCS_URL)
    await page.waitForLoadState('domcontentloaded')
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.locator('.openapi-viewer__redoc')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'API Docs', exact: true }).first()).toBeVisible()
  })

  test('defaults to Management and lists service options', async ({ page }) => {
    const serviceSelect = page.getByLabel('Service')
    await expect(serviceSelect).toHaveValue('management')
    await expect(page.locator('select[data-testid="api-docs-service-select"]')).toHaveValue('management')

    const options = page.locator('select[data-testid="api-docs-service-select"] option')
    await expect(options.filter({ hasText: /^S3$/ })).toHaveCount(1)
    await expect(options.filter({ hasText: /^Lambda$/ })).toHaveCount(1)

    const redoc = page.locator('.openapi-viewer__redoc')
    await expect(redoc.locator('h2', { hasText: /^Management$/ })).toBeVisible()
    await expect(redoc.locator('a[href="/management/gethealth"]')).toBeVisible()
  })

  test('selecting S3 loads S3 spec content', async ({ page }) => {
    const serviceSelect = page.locator('select[data-testid="api-docs-service-select"]')
    await serviceSelect.selectOption('s3')
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(serviceSelect).toHaveValue('s3')

    const redoc = page.locator('.openapi-viewer__redoc')
    await expect(redoc.locator('h2', { hasText: /^S3$/ })).toBeVisible()
    await expect(redoc).toContainText('Simple Storage Service')

    const listBuckets = redoc.locator('a[href="/s3/listbuckets"]')
    await expect(listBuckets).toBeVisible()
    await expect(listBuckets).toContainText(/get/i)
    await expect(listBuckets).toContainText('/s3/buckets')
  })

  test('clicking GET /s3/buckets Redoc link stays on API Docs', async ({ page }) => {
    const serviceSelect = page.locator('select[data-testid="api-docs-service-select"]')
    await serviceSelect.selectOption('s3')
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()

    const operationLink = page.locator('.openapi-viewer__redoc a[href="/s3/listbuckets"]')
    await expect(operationLink).toBeVisible()
    await operationLink.click()

    await expect(page).toHaveURL(API_DOCS_URL)
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.locator('.openapi-viewer__redoc')).toBeVisible()

    const target = page.locator('[id="s3/listbuckets"]')
    await expect(target).toBeInViewport()
    await expect(target.locator('h3')).toContainText('List buckets')
  })
})
