import { test, expect } from './fixtures.js'

test.describe.configure({ timeout: 10000 })

const API_DOCS_URL = 'http://localhost:3000/#/api-docs'

test.describe('API Docs service selector and RapiDoc links stay in API Docs view', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto(API_DOCS_URL)
    await page.waitForLoadState('domcontentloaded')
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'API Docs', exact: true }).first()).toBeVisible()
  })

  test('defaults to Management and lists service options', async ({ page }) => {
    await expect(page.getByLabel('Service')).toHaveValue('management')

    const serviceSelect = page.locator('select[data-testid="api-docs-service-select"]')
    await expect(serviceSelect).toHaveValue('management')

    const options = serviceSelect.locator('option')
    await expect(options.filter({ hasText: /^S3$/ })).toHaveCount(1)
    await expect(options.filter({ hasText: /^Lambda$/ })).toHaveCount(1)

    const rapidoc = page.locator('[data-testid="openapi-viewer-rapidoc"]')
    await expect(rapidoc).toBeVisible()
    await expect(rapidoc.locator('#link-tag--management')).toHaveText('Management')
    await expect(rapidoc.locator('#link-get-health')).toHaveText('GET Health check')
  })

  test('clicking GET Health check nav link renders operation and stays on API Docs', async ({ page }) => {
    const rapidoc = page.locator('[data-testid="openapi-viewer-rapidoc"]')
    await rapidoc.locator('#link-get-health').click()

    await expect(page).toHaveURL(API_DOCS_URL)

    const operation = rapidoc.locator('#get-health')
    await expect(operation).toBeVisible()
    await expect(operation).toContainText('Health check')
    await expect(operation).toContainText('get /health')
  })

  test('selecting S3 loads S3 nav and clicking GET List buckets stays on API Docs', async ({ page }) => {
    const serviceSelect = page.locator('select[data-testid="api-docs-service-select"]')
    await serviceSelect.selectOption('s3')
    await expect(serviceSelect).toHaveValue('s3')
    await expect(page.locator('[data-testid="openapi-viewer"][data-state="ready"]')).toBeVisible()

    const rapidoc = page.locator('[data-testid="openapi-viewer-rapidoc"]')
    await expect(rapidoc.locator('#link-tag--s3')).toHaveText('S3')

    await rapidoc.locator('#link-list-buckets').click()
    await expect(page).toHaveURL(API_DOCS_URL)

    const operation = rapidoc.locator('#list-buckets')
    await expect(operation).toBeVisible()
    await expect(operation).toContainText('Simple Storage Service')
    await expect(operation).toContainText('List buckets')
    await expect(operation).toContainText('get /s3/buckets')

    await serviceSelect.selectOption('management')
    await expect(serviceSelect).toHaveValue('management')
    await expect(rapidoc.locator('#link-get-health')).toBeVisible()
  })
})
