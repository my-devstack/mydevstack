import { expect, type Locator, type Page, type Response } from '@playwright/test'

export const PROXY_URL = process.env.PROXY_URL || 'http://localhost:8081'
export const FLOCI_URL = process.env.FLOCI_URL || 'http://localhost:4566'

const MAX_BUCKET_PAGES = 10

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function exactText(value: string): RegExp {
  return new RegExp(`^${escapeRegExp(value)}$`)
}

function requestPath(res: Response): string {
  return decodeURIComponent(new URL(res.url()).pathname)
}

export function isGetBucketsResponse(res: Response): boolean {
  return requestPath(res) === '/s3/buckets' && res.request().method() === 'GET'
}

export function isObjectsListResponse(res: Response, bucket: string): boolean {
  return requestPath(res) === `/s3/buckets/${bucket}/objects` && res.request().method() === 'GET'
}

export function isPutObjectResponse(res: Response, bucket: string, key: string): boolean {
  if (requestPath(res) !== `/s3/buckets/${bucket}/objects`) return false
  if (res.request().method() !== 'POST') return false
  try {
    const body = res.request().postDataJSON()
    return body?.Key === key
  } catch {
    return false
  }
}

export function bucketRow(page: Page, bucket: string): Locator {
  return page.locator('.border.rounded-lg').filter({
    has: page.locator('span.font-medium', { hasText: exactText(bucket) }),
  })
}

/**
 * Navigate to the S3 page and wait for the buckets list response + initial render.
 */
export async function gotoBucketList(page: Page): Promise<Response> {
  const listResponse = page.waitForResponse(isGetBucketsResponse)
  await page.goto('/#/services/s3')
  const response = await listResponse
  expect(response.ok()).toBe(true)
  await expect(page.getByRole('heading', { name: 'S3 Buckets' })).toBeVisible({ timeout: 10000 })
  await expect(page.getByText(/bucket\(s\)/)).toBeVisible()
  await expect(page.getByText('Loading...')).not.toBeVisible()
  return response
}

export async function setBucketsPerPage(page: Page, size = '50'): Promise<void> {
  const show = page.getByText('Show:', { exact: true })
  await expect(show).toBeVisible({ timeout: 5000 })
  const select = show.locator('..').locator('select')
  await select.selectOption(size)
  await expect(select).toHaveValue(size)
}

/**
 * Find the exact bucket row, handling bucket list pagination (50 per page, then paging).
 */
export async function findBucketRow(page: Page, bucket: string): Promise<Locator> {
  await setBucketsPerPage(page, '50')
  const row = bucketRow(page, bucket)
  for (let attempt = 0; attempt < MAX_BUCKET_PAGES; attempt++) {
    if ((await row.count()) > 0) {
      await expect(row).toBeVisible()
      return row
    }
    const next = page.getByRole('button', { name: 'Next', exact: true })
    const canPage = (await next.isVisible().catch(() => false)) && (await next.isEnabled().catch(() => false))
    if (!canPage) break
    const indicator = page.getByText(/Page \d+ of \d+/)
    const before = (await indicator.textContent()) || ''
    await next.click()
    await expect(indicator).not.toHaveText(before)
  }
  await expect(row).toBeVisible({ timeout: 5000 })
  return row
}

/**
 * Open a bucket's objects view from the buckets list, anchored on the list + objects responses.
 */
export async function openBucketFromList(page: Page, bucket: string): Promise<void> {
  await gotoBucketList(page)
  const row = await findBucketRow(page, bucket)
  const objectsResponse = page.waitForResponse(res => isObjectsListResponse(res, bucket))
  await row.locator('button[title="View Objects"]').click()
  const response = await objectsResponse
  expect(response.ok()).toBe(true)
  await expect(page.getByRole('heading', { name: bucket, exact: true })).toBeVisible()
  await expect(page.locator('input[type=file][webkitdirectory]')).toBeAttached({ timeout: 5000 })
}

export function viewModeSelect(page: Page): Locator {
  return page.locator('main label', { hasText: 'View:' }).locator('..').locator('select')
}

/**
 * Switch the object view mode and wait for the resulting objects list response.
 */
export async function switchViewMode(page: Page, bucket: string, option: 'Folders' | 'All files'): Promise<void> {
  const select = viewModeSelect(page)
  const objectsResponse = page.waitForResponse(res => isObjectsListResponse(res, bucket))
  await select.selectOption({ label: option })
  const response = await objectsResponse
  expect(response.ok()).toBe(true)
  await expect(select).toHaveValue(option === 'All files' ? 'all' : 'folders')
}

export async function waitForObjectsListAfter(page: Page, bucket: string, action: () => Promise<void>): Promise<void> {
  const responsePromise = page.waitForResponse(res => isObjectsListResponse(res, bucket))
  await action()
  const response = await responsePromise
  expect(response.ok()).toBe(true)
}

export function folderRow(page: Page, folderName: string): Locator {
  return page.locator('main table tbody tr').filter({
    has: page.locator('span.font-semibold', { hasText: exactText(folderName) }),
  })
}

export function folderDeleteButton(page: Page, folderName: string): Locator {
  return folderRow(page, folderName).getByRole('button', { name: 'Delete Folder', exact: true })
}

export async function deleteBucketViaFloci(page: Page, bucket: string, keys: string[] = []): Promise<void> {
  for (const key of keys) {
    await page.request.delete(`${FLOCI_URL}/${bucket}/${key}`).catch(() => {})
  }
  await page.request.delete(`${FLOCI_URL}/${bucket}`).catch(() => {})
}
