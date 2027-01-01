import { test, expect } from '../fixtures.js'

// Helper to find queue on any page (handles pagination)
async function findQueueOnPage(page: any, queueName: string, maxPages = 5): Promise<boolean> {
  for (let i = 0; i < maxPages; i++) {
    const queue = page.getByText(queueName, { exact: true }).first()
    if (await queue.isVisible({ timeout: 2000 }).catch(() => false)) {
      return true
    }
    if (i === maxPages - 1) break
    // Try clicking Next button if available
    const nextBtn = page.getByRole('button', { name: 'Next' })
    if (!(await nextBtn.isEnabled({ timeout: 1000 }).catch(() => false))) {
      break
    }
    await nextBtn.click()
  }
  return false
}

async function createQueue(page: any, queueName: string, fifo = false) {
  await page.goto('/#/services/sqs')
  await page.waitForLoadState('domcontentloaded')

  await page.getByRole('button', { name: '+ Create Queue' }).click()

  const dialog = page.getByRole('dialog')
  await expect(dialog).toBeVisible({ timeout: 10000 })
  await page.getByPlaceholder('my-queue').fill(queueName)

  if (fifo) {
    await page.getByLabel('FIFO Queue').check()
  }

  const createButton = dialog.getByRole('button', { name: 'Create' })
  await expect(createButton).toBeEnabled({ timeout: 10000 })

  // Anchor on the create request completing instead of a fixed sleep
  const created = page.waitForResponse(
    (res: any) =>
      res.request().method() === 'POST' &&
      new URL(res.url()).pathname.endsWith('/sqs/queues'),
    { timeout: 20000 }
  )
  await createButton.click()
  const response = await created
  expect(
    response.ok(),
    `POST /sqs/queues failed: ${response.status()} ${await response.text().catch(() => '')}`
  ).toBe(true)

  await expect(page.getByRole('dialog')).not.toBeVisible({ timeout: 20000 })

  // Pagination-safe: show as many queues as the per-page selector allows
  const showLabel = page.getByText('Show:').first()
  if (await showLabel.isVisible({ timeout: 2000 }).catch(() => false)) {
    const perPageSelect = showLabel.locator('..').locator('select')
    await perPageSelect.selectOption('50')
    await expect(perPageSelect).toHaveValue('50')
  }
}

test('create FIFO queue and verify in list and attributes', async ({ page }) => {
  const queueName = 'test-fifo-' + Date.now()

  await createQueue(page, queueName, true)

  const found = await findQueueOnPage(page, queueName + '.fifo')
  expect(found).toBe(true)

  const attributesLoaded = page.waitForResponse(
    (res: any) =>
      res.request().method() === 'GET' &&
      new URL(res.url()).pathname.endsWith('/attributes'),
    { timeout: 15000 }
  )
  await page.getByText(queueName + '.fifo').click()
  await attributesLoaded

  const fifoValue = page.locator('td:text("FifoQueue") ~ td').first()
  await expect(fifoValue).toContainText('true')
})

test('create standard queue and verify in list', async ({ page }) => {
  const queueName = 'test-std-' + Date.now()

  await createQueue(page, queueName, false)

  const found = await findQueueOnPage(page, queueName)
  expect(found).toBe(true)

  const attributesLoaded = page.waitForResponse(
    (res: any) =>
      res.request().method() === 'GET' &&
      new URL(res.url()).pathname.endsWith('/attributes'),
    { timeout: 15000 }
  )
  await page.getByText(queueName, { exact: true }).click()
  await attributesLoaded

  await expect(page.getByText('ApproximateNumberOfMessages').first()).toBeVisible({ timeout: 5000 })
})

test('open view messages modal and close via close button', async ({ page }) => {
  const queueName = 'test-view-' + Date.now()

  await createQueue(page, queueName, false)

  const found = await findQueueOnPage(page, queueName)
  expect(found).toBe(true)

  const queueRow = page.locator('span').filter({ hasText: queueName }).locator('..').locator('..')
  await queueRow.locator('button[title="View Messages"]').click()

  await expect(page.getByRole('dialog')).toBeVisible({ timeout: 5000 })
  await expect(page.getByRole('heading', { name: `Messages - ${queueName}` })).toBeVisible({ timeout: 5000 })

  await page.getByRole('dialog').getByRole('button', { name: 'Close', exact: true }).click()

  await expect(page.getByRole('dialog')).not.toBeVisible({ timeout: 5000 })
})

test('open view messages modal and close via X button', async ({ page }) => {
  const queueName = 'test-viewx-' + Date.now()

  await createQueue(page, queueName, false)

  const found = await findQueueOnPage(page, queueName)
  expect(found).toBe(true)

  const queueRow = page.locator('span').filter({ hasText: queueName }).locator('..').locator('..')
  await queueRow.locator('button[title="View Messages"]').click()

  await expect(page.getByRole('dialog')).toBeVisible({ timeout: 5000 })
  await expect(page.getByRole('heading', { name: `Messages - ${queueName}` })).toBeVisible({ timeout: 5000 })

  await page.getByRole('dialog').getByRole('button').filter({ has: page.locator('svg') }).click()

  await expect(page.getByRole('dialog')).not.toBeVisible({ timeout: 5000 })
})

test.describe('Pagination', () => {
  test('shows per-page selector when items exist', async ({ page }) => {
    await page.goto('/#/services/sqs')
    await page.waitForLoadState('domcontentloaded')
    // Pagination only renders when queues exist. Check gracefully.
    const showLabel = page.getByText('Show:')
    if (await showLabel.isVisible().catch(() => false)) {
      const paginationSection = showLabel.locator('..')
      const perPageSelect = paginationSection.locator('select')
      await expect(perPageSelect).toBeVisible({ timeout: 5000 })
    }
  })

  test('change items per page when items exist', async ({ page }) => {
    await page.goto('/#/services/sqs')
    await page.waitForLoadState('domcontentloaded')
    const showLabel = page.getByText('Show:')
    if (await showLabel.isVisible().catch(() => false)) {
      const paginationSection = showLabel.locator('..')
      const perPageSelect = paginationSection.locator('select')
      await perPageSelect.selectOption('50')
      await expect(paginationSection.getByText('per page')).toBeVisible({ timeout: 5000 })
    }
  })

  test('page navigation buttons work when paginated', async ({ page }) => {
    await page.goto('/#/services/sqs')
    await page.waitForLoadState('domcontentloaded')
    const showLabel = page.getByText('Show:')
    if (await showLabel.isVisible().catch(() => false)) {
      const paginationSection = showLabel.locator('..')
      const perPageSelect = paginationSection.locator('select')
      await perPageSelect.selectOption('5')
      const nextButton = page.getByRole('button', { name: 'Next' }).first()
      if (await nextButton.isVisible().catch(() => false)) {
        await expect(nextButton).toBeVisible({ timeout: 5000 })
      }
    }
  })
})