import { test, expect } from '../fixtures.js'
import type { APIRequestContext, Page } from '@playwright/test'

const PROXY = process.env.PROXY_URL || 'http://localhost:8081'
const suffix = Date.now()
const BUCKET_ARN = 'arn:aws:s3:::test-bucket'
const ROLE_ARN = 'arn:aws:iam::000000000000:role/firehose-delivery-role'

test.describe.configure({ timeout: 10000 })

/** Streams created by the current test; deleted in afterEach via the proxy API. */
const created: string[] = []

async function seedStream(request: APIRequestContext, name: string, prefix = 'logs/') {
  created.push(name)
  const res = await request.post(`${PROXY}/firehose/streams`, {
    data: {
      DeliveryStreamName: name,
      DeliveryStreamType: 'DirectPut',
      ExtendedS3DestinationConfiguration: {
        BucketARN: BUCKET_ARN,
        RoleARN: ROLE_ARN,
        Prefix: prefix,
      },
    },
  })
  expect(res.ok(), `seed ${name} failed: ${res.status()}`).toBe(true)
}

function streamName(label: string): string {
  return `test-firehose-${suffix}-${label}`
}

/** Row lookup by exact stream name (pagination-safe, unique-name based). */
function rowFor(page: Page, name: string) {
  return page.locator('[data-testid="firehose-stream-row"]').filter({
    has: page.locator('[data-testid="firehose-stream-name"]').getByText(name, { exact: true }),
  })
}

async function openFirehose(page: Page) {
  await page.goto('/#/services/firehose')
  await page.waitForLoadState('domcontentloaded')
  await expect(
    page.getByRole('main').getByRole('heading', { name: 'Firehose', exact: true }),
  ).toBeVisible()
}

async function setShow50(page: Page) {
  const showLabel = page.getByText('Show:')
  await expect(showLabel).toBeVisible()
  await showLabel.locator('..').locator('select').selectOption('50')
}

async function openStreamDetail(page: Page, name: string) {
  const row = rowFor(page, name)
  await expect(row).toBeVisible()
  await row.getByTitle('View Delivery Stream').click()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toBeVisible()
  await expect(dialog.getByRole('heading', { name: `Delivery stream: ${name}` })).toBeVisible()
  return dialog
}

test.describe('Firehose', () => {
  test.afterEach(async ({ request }) => {
    const names = created.splice(0)
    for (const name of names) {
      const res = await request.delete(`${PROXY}/firehose/streams/${encodeURIComponent(name)}`)
      if (![200, 204, 404].includes(res.status())) {
        console.warn(`cleanup: DELETE ${name} -> ${res.status()}`)
      }
    }
  })

  test('seeded stream appears in list', async ({ page, request }) => {
    const name = streamName('list')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)

    const row = rowFor(page, name)
    await expect(row).toBeVisible()
    await expect(row.locator('[data-testid="firehose-stream-name"]')).toHaveText(name)
    await expect(row.getByText('DirectPut', { exact: true })).toBeVisible()
    await expect(row.getByText('ACTIVE', { exact: true })).toBeVisible()
    await expect(row.locator('[data-testid="firehose-stream-destination"]')).toHaveText(
      's3://test-bucket/logs/',
    )
  })

  test('create delivery stream via modal', async ({ page }) => {
    const name = streamName('ui')
    created.push(name)

    await openFirehose(page)
    await page.getByRole('button', { name: 'Create Delivery Stream' }).first().click()

    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    const createButton = dialog.getByRole('button', { name: 'Create', exact: true })
    await expect(createButton).toBeDisabled()

    // FormInput puts its id on both the wrapper div and the input, so the
    // <label for> resolves to the wrapper: select the input by id directly.
    const nameInput = dialog.locator('input#firehose-name')
    const bucketInput = dialog.locator('input#firehose-bucket')
    const prefixInput = dialog.locator('input#firehose-prefix')

    await nameInput.fill(name)
    await bucketInput.fill('test-bucket')
    await prefixInput.fill('logs/')

    await expect(nameInput).toHaveValue(name)
    await expect(bucketInput).toHaveValue('test-bucket')
    await expect(prefixInput).toHaveValue('logs/')
    await expect(createButton).toBeEnabled()

    await createButton.click()

    await expect(page.getByText(`Delivery stream ${name} is being created`)).toBeVisible()
    await expect(dialog).toBeHidden()

    await setShow50(page)
    const row = rowFor(page, name)
    await expect(row).toBeVisible()
    await expect(row.locator('[data-testid="firehose-stream-name"]')).toHaveText(name)
    await expect(row.locator('[data-testid="firehose-stream-destination"]')).toHaveText(
      's3://test-bucket/logs/',
    )
  })

  test('detail modal shows stream values', async ({ page, request }) => {
    const name = streamName('detail')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)
    const dialog = await openStreamDetail(page, name)

    await expect(dialog.locator('[data-testid="firehose-detail-type"]')).toHaveText('DirectPut')
    await expect(dialog.locator('[data-testid="firehose-detail-status"]')).toHaveText('ACTIVE')
    await expect(dialog.locator('[data-testid="firehose-dest-bucket"]')).toHaveText(
      's3://test-bucket',
    )
    await expect(dialog.locator('[data-testid="firehose-dest-prefix"]')).toHaveText('logs/')
    await expect(dialog.locator('[data-testid="firehose-dest-compression"]')).toHaveText(
      'UNCOMPRESSED',
    )
    await expect(dialog.locator('[data-testid="firehose-dest-buffering"]')).toHaveText(
      '5 MiB / 300s',
    )

    await dialog.getByRole('button', { name: 'Close', exact: true }).click()
    await expect(dialog).toBeHidden()
  })

  test('tags add and remove', async ({ page, request }) => {
    const name = streamName('tags')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)
    const dialog = await openStreamDetail(page, name)

    await expect(dialog.getByText('No tags', { exact: true })).toBeVisible()

    await dialog.getByLabel('New tag key').fill('env')
    await dialog.getByLabel('New tag value').fill('test')
    await expect(dialog.getByLabel('New tag key')).toHaveValue('env')
    await dialog.getByRole('button', { name: 'Add tag', exact: true }).click()

    await expect(dialog.locator('[data-testid="firehose-tag-chip"]')).toHaveText(/env=test/)
    await expect(dialog.getByText('No tags', { exact: true })).toHaveCount(0)

    await dialog.getByTitle('Remove tag env').click()

    await expect(dialog.getByText('No tags', { exact: true })).toBeVisible()
    await expect(dialog.locator('[data-testid="firehose-tag-chip"]')).toHaveCount(0)
  })

  test('send test record returns a RecordId', async ({ page, request }) => {
    const name = streamName('record')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)
    const dialog = await openStreamDetail(page, name)

    const recordInput = dialog.getByLabel('Record data (JSON)')
    await recordInput.fill('{"message":"qa-firehose"}')
    await expect(recordInput).toHaveValue('{"message":"qa-firehose"}')

    await dialog.getByRole('button', { name: 'Send record', exact: true }).click()

    await expect(dialog.locator('[data-testid="firehose-record-id"]')).toContainText('RecordId:')
  })

  test('encryption toggles on and off', async ({ page, request }) => {
    const name = streamName('enc')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)
    const dialog = await openStreamDetail(page, name)

    await expect(dialog.getByText('DISABLED', { exact: true })).toBeVisible()

    await dialog.getByRole('button', { name: 'Start encryption', exact: true }).click()

    await expect(dialog.getByRole('button', { name: 'Stop encryption', exact: true })).toBeVisible()
    await expect(dialog.getByText('ENABLED', { exact: true })).toBeVisible()

    await dialog.getByRole('button', { name: 'Stop encryption', exact: true }).click()

    await expect(dialog.getByRole('button', { name: 'Start encryption', exact: true })).toBeVisible()
    await expect(dialog.getByText('DISABLED', { exact: true })).toBeVisible()
  })

  test('edit destination prefix updates modal and list row', async ({ page, request }) => {
    const name = streamName('dest')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)
    const dialog = await openStreamDetail(page, name)

    await dialog.getByRole('button', { name: 'Edit destination', exact: true }).click()

    const prefixInput = dialog.locator('input#firehose-dest-prefix-input')
    await expect(prefixInput).toHaveValue('logs/')
    await prefixInput.fill('logs/v2/')
    await expect(prefixInput).toHaveValue('logs/v2/')

    await dialog.getByRole('button', { name: 'Save destination', exact: true }).click()

    await expect(dialog.getByText('Prefix', { exact: true })).toBeVisible()
    await expect(dialog.locator('[data-testid="firehose-dest-prefix"]')).toHaveText('logs/v2/')

    await dialog.getByRole('button', { name: 'Close', exact: true }).click()
    await expect(dialog).toBeHidden()

    await expect(
      rowFor(page, name).locator('[data-testid="firehose-stream-destination"]'),
    ).toHaveText('s3://test-bucket/logs/v2/')
  })

  test('delete delivery stream from row', async ({ page, request }) => {
    const name = streamName('del')
    await seedStream(request, name)

    await openFirehose(page)
    await setShow50(page)

    const row = rowFor(page, name)
    await expect(row).toBeVisible()
    await row.getByTitle('Delete Delivery Stream').click()

    await expect(page.getByRole('heading', { name: 'Delete Delivery Stream' })).toBeVisible()
    await expect(
      page.getByText(
        `Are you sure you want to delete stream ${name}? This action cannot be undone.`,
      ),
    ).toBeVisible()

    await page.getByRole('button', { name: 'Delete', exact: true }).click()

    await expect(page.getByText(`Delivery stream ${name} is being deleted`)).toBeVisible()
    await expect(row).toHaveCount(0)

    const described = await request.get(`${PROXY}/firehose/streams/${encodeURIComponent(name)}`)
    expect(described.status()).toBe(404)
  })
})
