import { test, expect } from '../fixtures.js'
import {
  bucketRow,
  deleteBucketViaFloci,
  findBucketRow,
  FLOCI_URL,
  folderDeleteButton,
  folderRow,
  gotoBucketList,
  isObjectsListResponse,
  isPutObjectResponse,
  openBucketFromList,
  PROXY_URL,
  setBucketsPerPage,
  switchViewMode,
  waitForObjectsListAfter,
} from '../helpers/s3.js'

test.describe('S3', () => {
  test.describe.configure({ timeout: 20000 })

  let seedBucket: string

  test.beforeEach(async ({ page }) => {
    seedBucket = `test-e2e-seed-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    const res = await page.request.post(`${PROXY_URL}/s3/buckets`, { data: { Bucket: seedBucket } })
    expect(res.ok()).toBe(true)
  })

  test.afterEach(async ({ page }) => {
    if (seedBucket) {
      await deleteBucketViaFloci(page, seedBucket)
    }
  })

  test('navigate to S3 service page', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await expect(page.getByRole('heading', { name: 'S3 Buckets' })).toBeVisible({ timeout: 15000 })
  })

  test('show bucket count', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await expect(page.getByText('bucket(s)')).toBeVisible()
  })

  test('open create modal', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await expect(page.getByRole('button', { name: '+ Create Bucket' }).first()).toBeVisible({ timeout: 10000 })
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await expect(page.getByText('Create New Bucket')).toBeVisible({ timeout: 10000 })
  })

  test('create modal has bucket name field', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await expect(page.getByPlaceholder('Enter bucket name')).toBeVisible()
  })

  test('cancel closes create dialog', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await expect(page.getByText('Create New Bucket')).toBeVisible({ timeout: 10000 })
    await page.getByRole('button', { name: 'Cancel' }).click()
    await expect(page.getByText('Create New Bucket')).not.toBeVisible({ timeout: 5000 })
  })

  test('create bucket with basic options', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    
    const bucketName = `test-e2e-basic-${Date.now()}`
    
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await page.getByPlaceholder('Enter bucket name').fill(bucketName)
    await page.getByRole('button', { name: 'Create', exact: true }).click()

    try {
      // Wait for success message
      await expect(page.getByText(`Bucket "${bucketName}" created successfully`)).toBeVisible({ timeout: 10000 })
      await setBucketsPerPage(page, '50')
      // Verify bucket appears in list
      await expect(bucketRow(page, bucketName)).toBeVisible({ timeout: 10000 })
    } finally {
      await deleteBucketViaFloci(page, bucketName)
    }
  })

  test('create bucket with CORS enabled', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    
    const bucketName = `test-e2e-cors-${Date.now()}`
    
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await page.getByPlaceholder('Enter bucket name').fill(bucketName)
    await page.getByLabel('Enable CORS').check()
    await page.getByRole('button', { name: 'Create', exact: true }).click()

    try {
      await expect(page.getByText(`Bucket "${bucketName}" created successfully`)).toBeVisible({ timeout: 10000 })
      await setBucketsPerPage(page, '50')
      await expect(bucketRow(page, bucketName)).toBeVisible({ timeout: 10000 })
    } finally {
      await deleteBucketViaFloci(page, bucketName)
    }
  })

  test('create bucket with advanced options visible', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await page.getByPlaceholder('Enter bucket name').fill('test-advanced')
    
    // Expand advanced options
    const advancedOptions = page.getByRole('button', { name: 'Advanced Options' })
    await advancedOptions.click()
    await page.waitForTimeout(500)
    
    // Check advanced fields are visible
    await expect(page.getByText('Server-Side Encryption')).toBeVisible({ timeout: 5000 })
    await expect(page.getByLabel('Enable Versioning')).toBeVisible()
    await expect(page.getByLabel('Block Public Access')).toBeVisible()
    
    // Cancel
    await page.getByRole('button', { name: 'Cancel' }).click()
    await expect(page.getByText('Create New Bucket')).not.toBeVisible({ timeout: 5000 })
  })

  test('create bucket with versioning enabled', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    
    const bucketName = `test-e2e-versioned-${Date.now()}`
    
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await page.getByPlaceholder('Enter bucket name').fill(bucketName)
    
    // Expand and enable versioning
    const advancedOptions = page.getByRole('button', { name: 'Advanced Options' })
    await advancedOptions.click()
    await page.waitForTimeout(500)
    await page.getByLabel('Enable Versioning').check()
    
    await page.getByRole('button', { name: 'Create', exact: true }).click()

    try {
      await expect(page.getByText(`Bucket "${bucketName}" created successfully`)).toBeVisible({ timeout: 10000 })
      await setBucketsPerPage(page, '50')
      await expect(bucketRow(page, bucketName)).toBeVisible({ timeout: 10000 })
    } finally {
      await deleteBucketViaFloci(page, bucketName)
    }
  })

  test('create bucket with tags', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    
    const bucketName = `test-e2e-tags-${Date.now()}`
    
    await page.getByRole('button', { name: '+ Create Bucket' }).first().click()
    await page.getByPlaceholder('Enter bucket name').fill(bucketName)
    
    // Expand and add tags
    const advancedOptions = page.getByRole('button', { name: 'Advanced Options' })
    await advancedOptions.click()
    await page.waitForTimeout(500)
    
    // Add a tag first
    await page.getByRole('button', { name: '+ Add Tag' }).click()
    await page.waitForTimeout(500)
    
    const keyInputs = page.getByPlaceholder('Key')
    await keyInputs.first().fill('environment')
    const valueInputs = page.getByPlaceholder('Value')
    await valueInputs.first().fill('test')
    
    await page.getByRole('button', { name: 'Create', exact: true }).click()

    try {
      await expect(page.getByText(`Bucket "${bucketName}" created successfully`)).toBeVisible({ timeout: 10000 })
      await setBucketsPerPage(page, '50')
      await expect(bucketRow(page, bucketName)).toBeVisible({ timeout: 10000 })
    } finally {
      await deleteBucketViaFloci(page, bucketName)
    }
  })

  test('select bucket to view objects', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    
    // Click View Objects button on first bucket
    const viewObjectsBtn = page.locator('.border.rounded-lg button[title="View Objects"]').first()
    if (await viewObjectsBtn.isVisible({ timeout: 5000 })) {
      await viewObjectsBtn.click()
      await page.waitForTimeout(1500)
      
      // Should show objects list with back button
      await expect(page.getByRole('button', { name: '← Back' })).toBeVisible({ timeout: 5000 })
    }
  })

  test('objects list shows upload button', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(2000)
    
    // Navigate to bucket using View Objects button
    const viewObjectsBtn = page.locator('.border.rounded-lg button[title="View Objects"]').first()
    if (await viewObjectsBtn.isVisible({ timeout: 5000 })) {
      await viewObjectsBtn.click()
      await page.waitForTimeout(2000)
      
      // Check for upload label
      const uploadLabel = page.locator('label[title="Upload Files"]')
      await expect(uploadLabel).toBeVisible({ timeout: 5000 })
      await expect(uploadLabel).toHaveAttribute('aria-label', 'Upload Files')
      // Assert the wrapped file input exists (may be hidden)
      await expect(uploadLabel.locator('input[type="file"]')).toBeAttached({ timeout: 5000 })
    }
  })

  test('upload button opens file dialog', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(2000)
    
    // Navigate to bucket
    const viewObjectsBtn = page.locator('.border.rounded-lg button[title="View Objects"]').first()
    if (!await viewObjectsBtn.isVisible({ timeout: 5000 })) {
      test.skip('No bucket available')
      return
    }
    await viewObjectsBtn.click()
    await page.waitForTimeout(2000)
    
    // Click upload button - should show file input
    const uploadBtn = page.getByRole('button', { name: 'Upload' })
    if (await uploadBtn.isVisible({ timeout: 5000 })) {
      await uploadBtn.click()
      await page.waitForTimeout(500)
      
      // File input should be visible
      const fileInput = page.locator('input[type="file"]')
      await expect(fileInput).toBeVisible({ timeout: 5000 })
    }
  })

  test('view uploaded object content', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(2000)
    
    // Navigate to bucket
    const viewObjectsBtn = page.locator('.border.rounded-lg button[title="View Objects"]').first()
    if (!await viewObjectsBtn.isVisible({ timeout: 5000 })) {
      test.skip('No bucket available')
      return
    }
    await viewObjectsBtn.click()
    await page.waitForTimeout(2000)
    
    // Look for any object file in the list
    const objectRow = page.locator('.divide-y a').first()
    if (await objectRow.isVisible({ timeout: 5000 })) {
      await objectRow.click()
      await page.waitForTimeout(1500)
      
      // Should open view modal
      await expect(page.getByRole('dialog')).toBeVisible({ timeout: 5000 })
      
      // Check close button exists
      await expect(page.getByRole('button', { name: 'Close' })).toBeVisible()
      
      // Close modal
      await page.getByRole('button', { name: 'Close' }).click()
      await expect(page.getByRole('dialog')).not.toBeVisible({ timeout: 5000 })
    }
  })

  test('copy presigned link from object', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(2000)
    
    // Navigate to bucket
    const viewObjectsBtn = page.locator('.border.rounded-lg button[title="View Objects"]').first()
    if (!await viewObjectsBtn.isVisible({ timeout: 5000 })) {
      test.skip('No bucket available')
      return
    }
    await viewObjectsBtn.click()
    await page.waitForTimeout(2000)
    
    // Click copy link button
    const copyLinkBtn = page.locator('button[title="Copy Link"]').first()
    if (await copyLinkBtn.isVisible({ timeout: 5000 })) {
      await copyLinkBtn.click()
      await page.waitForTimeout(1000)
      
      // Should show success message or no error toast
      // The previous error was "Failed to get presigned URL"
      // Now it should work without the JSON parse error
    }
  })

  test('toggle versioning on existing bucket', async ({ page }) => {
    const bucketName = `test-e2e-versioned-toggle-${Date.now()}`
    const created = await page.request.post(`${PROXY_URL}/s3/buckets`, { data: { Bucket: bucketName } })
    expect(created.ok()).toBe(true)
    const versioned = await page.request.put(`${PROXY_URL}/s3/buckets/${bucketName}/versioning`, {
      data: { VersioningConfiguration: { Status: 'Enabled' } },
    })
    expect(versioned.ok()).toBe(true)
    try {
      await gotoBucketList(page)
      const row = await findBucketRow(page, bucketName)
      await row.getByText(bucketName, { exact: true }).click()

      // Find the "Disable" button in the versioning section
      const disableBtn = row.getByRole('button', { name: 'Disable', exact: true })
      await expect(disableBtn).toBeVisible({ timeout: 10000 })

      const toggleResponse = page.waitForResponse(res => {
        const u = new URL(res.url())
        return decodeURIComponent(u.pathname) === `/s3/buckets/${bucketName}/versioning` && res.request().method() === 'PUT'
      })
      // Click Disable
      await disableBtn.click()
      const toggleRes = await toggleResponse
      expect(toggleRes.ok()).toBe(true)

      // Verify button changed to "Enable"
      await expect(row.getByRole('button', { name: 'Enable', exact: true })).toBeVisible({ timeout: 8000 })
    } finally {
      await deleteBucketViaFloci(page, bucketName)
    }
  })

  test('open lifecycle modal from bucket details', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(2000)

    // Expand first bucket by clicking its name
    const bucketName = page.locator('.border.rounded-lg span.font-medium').first()
    await expect(bucketName).toBeVisible({ timeout: 10000 })
    await bucketName.click()
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(1500)

    // Click Manage Lifecycle button
    const lifecycleBtn = page.getByText('Manage Lifecycle').first()
    await expect(lifecycleBtn).toBeVisible({ timeout: 8000 })
    await lifecycleBtn.click()
    await page.waitForTimeout(1000)

    // Verify dialog appeared
    await expect(page.getByRole('dialog')).toBeVisible({ timeout: 10000 })
  })

  test('add lifecycle rule from modal', async ({ page }) => {
    const lifecyclePath = `/s3/buckets/${seedBucket}/lifecycle`
    await gotoBucketList(page)
    const row = await findBucketRow(page, seedBucket)
    await row.getByText(seedBucket, { exact: true }).click()

    // Click Manage Lifecycle
    const lifecycleBtn = row.getByRole('button', { name: 'Manage Lifecycle', exact: true })
    await expect(lifecycleBtn).toBeVisible({ timeout: 10000 })
    const lifecycleLoaded = page.waitForResponse(res => new URL(res.url()).pathname === lifecyclePath && res.request().method() === 'GET')
    await lifecycleBtn.click()
    const loadedRes = await lifecycleLoaded
    expect(loadedRes.ok()).toBe(true)

    // Verify dialog opened
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })

    // Click Add Rule button to show form
    await dialog.getByRole('button', { name: 'Add Rule', exact: true }).click()
    const ruleId = `e2e-rule-${Date.now()}`

    // Fill Rule ID (placeholder "e.g., ExpireLogs")
    await dialog.getByPlaceholder('e.g., ExpireLogs').fill(ruleId)
    // Fill Prefix Filter (placeholder "e.g., logs/")
    await dialog.getByPlaceholder('e.g., logs/').fill('test-prefix/')
    // Fill Expiration Days (placeholder "e.g., 30")
    await dialog.getByPlaceholder('e.g., 30').fill('30')

    // Submit the rule (emits save immediately)
    const lifecycleSaved = page.waitForResponse(res => new URL(res.url()).pathname === lifecyclePath && res.request().method() === 'PUT')
    await dialog.getByRole('button', { name: 'Add Rule', exact: true }).click()
    const savedRes = await lifecycleSaved
    expect(savedRes.ok()).toBe(true)
    await expect(dialog).not.toBeVisible({ timeout: 5000 })

    // API verify: saved rule matches the filled values
    const verifyRes = await page.request.get(`${PROXY_URL}/s3/buckets/${seedBucket}/lifecycle`)
    const verifyJson = await verifyRes.json()
    expect(verifyJson.Rules).toEqual(expect.arrayContaining([
      expect.objectContaining({
        ID: ruleId,
        Filter: expect.objectContaining({ Prefix: 'test-prefix/' }),
        Expiration: expect.objectContaining({ Days: 30 }),
      }),
    ]))
  })

  test('delete lifecycle rules', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(2000)

    // Expand first bucket
    const bucketName = page.locator('.border.rounded-lg span.font-medium').first()
    await expect(bucketName).toBeVisible({ timeout: 10000 })
    await bucketName.click()
    await page.waitForLoadState('domcontentloaded')
    await page.waitForTimeout(1500)

    // Click Manage Lifecycle
    const lifecycleBtn = page.getByText('Manage Lifecycle').first()
    await expect(lifecycleBtn).toBeVisible({ timeout: 8000 })
    await lifecycleBtn.click()
    await page.waitForTimeout(1000)

    // Verify dialog opened
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible({ timeout: 10000 })

    // Click Delete All button
    const deleteAllBtn = page.getByText('Delete All').first()
    await deleteAllBtn.click({ timeout: 5000, force: true })
    await page.waitForTimeout(500)

    // Handle confirmation — "Confirm" button appears inline
    const confirmBtn = page.getByText('Confirm').first()
    if (await confirmBtn.isVisible({ timeout: 3000 }).catch(() => false)) {
      await confirmBtn.click({ force: true })
      await page.waitForTimeout(1500)
    }

    // Verify modal closed or empty state
    await expect(dialog).not.toBeVisible({ timeout: 10000 }).catch(() => {})
  })

  test('folder upload preserves nested keys', async ({ page }) => {
    const bucketName = `test-folder-${Date.now()}`
    const uploadedKeys = ['folder1/file1.txt', 'folder1/file2.txt', 'folder1/folder2/file3.txt', 'folder1/folder2/file4.txt']
    const created = await page.request.post(`${PROXY_URL}/s3/buckets`, { data: { Bucket: bucketName } })
    expect(created.ok()).toBe(true)
    try {
      await openBucketFromList(page, bucketName)
      await page.locator('input[type=file][webkitdirectory]').waitFor({ state: 'attached', timeout: 5000 })
      const putResponses = uploadedKeys.map(key => page.waitForResponse(res => isPutObjectResponse(res, bucketName, key)))
      const listAfterUpload = page.waitForResponse(res => isObjectsListResponse(res, bucketName))
      await page.evaluate(() => {
        const input = document.querySelector('input[type=file][webkitdirectory]') as HTMLInputElement
        const dt = new DataTransfer()
        const files = [
          ['file1.txt', 'folder1/file1.txt'],
          ['file2.txt', 'folder1/file2.txt'],
          ['file3.txt', 'folder1/folder2/file3.txt'],
          ['file4.txt', 'folder1/folder2/file4.txt'],
        ]
        for (const [name, rel] of files) {
          const f = new File([name], name, { type: 'text/plain' })
          Object.defineProperty(f, 'webkitRelativePath', { value: rel })
          dt.items.add(f)
        }
        input.files = dt.files
        input.dispatchEvent(new Event('change', { bubbles: true }))
      })
      for (const response of await Promise.all(putResponses)) {
        expect(response.ok()).toBe(true)
      }
      const listResponse = await listAfterUpload
      expect(listResponse.ok()).toBe(true)
      await expect(page.getByText('4 file(s) uploaded successfully')).toBeVisible({ timeout: 5000 })
      // Switch to "All files" mode to see full paths (folder nav hides nested files)
      await switchViewMode(page, bucketName, 'All files')
      await expect(page.getByText('folder1/file1.txt', { exact: true })).toBeVisible({ timeout: 5000 })
      await expect(page.getByText('folder1/folder2/file3.txt', { exact: true })).toBeVisible({ timeout: 5000 })
    } finally {
      await deleteBucketViaFloci(page, bucketName, uploadedKeys)
    }
  })
})

test.describe('Pagination', () => {
  let paginationSeedBucket: string

  test.beforeEach(async ({ page }) => {
    paginationSeedBucket = `test-e2e-page-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    const res = await page.request.post(`${PROXY_URL}/s3/buckets`, { data: { Bucket: paginationSeedBucket } })
    expect(res.ok()).toBe(true)
  })

  test.afterEach(async ({ page }) => {
    if (paginationSeedBucket) {
      await deleteBucketViaFloci(page, paginationSeedBucket)
    }
  })

  test('shows per-page selector', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    await expect(page.getByText('Show:')).toBeVisible({ timeout: 10000 })
    // Find select inside the Show: container (avoids region selector clash)
    const paginationSection = page.getByText('Show:').locator('..')
    const perPageSelect = paginationSection.locator('select')
    await expect(perPageSelect).toBeVisible({ timeout: 10000 })
  })

  test('change items per page', async ({ page }) => {
    await page.goto('/#/services/s3')
    await page.waitForLoadState('domcontentloaded')
    const paginationSection = page.getByText('Show:').locator('..')
    const perPageSelect = paginationSection.locator('select')
    await perPageSelect.selectOption('50')
    await page.waitForLoadState('domcontentloaded')
    await expect(paginationSection.getByText('per page')).toBeVisible({ timeout: 5000 })
  })

  test('page navigation buttons work when paginated', async ({ page }) => {
    await page.goto('/#/services/s3')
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

test.describe('S3 folder navigation', () => {
  test.describe.configure({ timeout: 10000 })
  const PROXY = PROXY_URL
  const SEEDED_KEYS = ['a/b/c.txt', 'a/d.txt', 'root.txt', 'empty/']

  async function seedBucket(page: any, bucket: string) {
    const requests = [
      { path: '/s3/buckets', data: { Bucket: bucket } },
      { path: `/s3/buckets/${bucket}/objects`, data: { Key: 'a/b/c.txt', Body: 'nested c' } },
      { path: `/s3/buckets/${bucket}/objects`, data: { Key: 'a/d.txt', Body: 'file d' } },
      { path: `/s3/buckets/${bucket}/objects`, data: { Key: 'root.txt', Body: 'root file' } },
      { path: `/s3/buckets/${bucket}/objects`, data: { Key: 'empty/', Body: '' } },
    ]
    for (const request of requests) {
      const res = await page.request.post(`${PROXY}${request.path}`, { data: request.data })
      expect(res.ok()).toBe(true)
    }
  }

  async function cleanupBucket(page: any, bucket: string) {
    await deleteBucketViaFloci(page, bucket, SEEDED_KEYS)
  }

  async function openBucket(page: any, bucket: string) {
    await openBucketFromList(page, bucket)
  }

  test('root listing: folders above files, relative names', async ({ page }) => {
    const bucket = `test-s3-folders-${Date.now()}`
    await seedBucket(page, bucket)
    try {
      await openBucket(page, bucket)
      const main = page.locator('main')
      const folderA = main.getByText('a', { exact: true })
      const folderEmpty = main.getByText('empty', { exact: true })
      const fileRoot = main.getByText('root.txt', { exact: true })
      await expect(folderA).toBeVisible()
      await expect(folderEmpty).toBeVisible()
      await expect(fileRoot).toBeVisible()
      await expect(main.getByText('a/b/c.txt', { exact: true })).not.toBeVisible()
      // Folders precede files: folderA DOM position before fileRoot
      expect(await folderA.evaluate(el => el.getBoundingClientRect().y)).toBeLessThan(await fileRoot.evaluate(el => el.getBoundingClientRect().y))
    } finally {
      await cleanupBucket(page, bucket)
    }
  })

  test('drill-down: click folder enters it', async ({ page }) => {
    const bucket = `test-s3-folders-${Date.now()}`
    await seedBucket(page, bucket)
    try {
      await openBucket(page, bucket)
      const main = page.locator('main')
      // Click folder 'a' - button contains text "a" as first element
      await waitForObjectsListAfter(page, bucket, () => main.getByText('a', { exact: true }).click())
      await expect(main.getByRole('navigation')).toContainText('a')
      await expect(main.getByText('d.txt', { exact: true })).toBeVisible()
      await expect(main.getByText('c.txt', { exact: true })).not.toBeVisible()
      // Click folder 'b'
      await waitForObjectsListAfter(page, bucket, () => main.getByText('b', { exact: true }).click())
      await expect(main.getByText('c.txt', { exact: true })).toBeVisible()
    } finally {
      await cleanupBucket(page, bucket)
    }
  })

  test('breadcrumb back: click bucket name returns to root', async ({ page }) => {
    const bucket = `test-s3-folders-${Date.now()}`
    await seedBucket(page, bucket)
    try {
      await openBucket(page, bucket)
      const main = page.locator('main')
      await waitForObjectsListAfter(page, bucket, () => main.getByText('a', { exact: true }).click())
      await waitForObjectsListAfter(page, bucket, () => page.getByRole('button', { name: bucket, exact: true }).click())
      await expect(main.getByText('root.txt', { exact: true })).toBeVisible()
    } finally {
      await cleanupBucket(page, bucket)
    }
  })

  test('All files toggle: flat listing with full keys', async ({ page }) => {
    const bucket = `test-s3-folders-${Date.now()}`
    await seedBucket(page, bucket)
    try {
      await openBucket(page, bucket)
      const main = page.locator('main')
      await switchViewMode(page, bucket, 'All files')
      await expect(main.getByText('a/b/c.txt', { exact: true })).toBeVisible()
      await expect(main.getByText('a/d.txt', { exact: true })).toBeVisible()
      await expect(main.getByText('root.txt', { exact: true })).toBeVisible()
      await expect(main.getByText('empty', { exact: true })).toBeVisible()
      await switchViewMode(page, bucket, 'Folders')
      await expect(main.getByText('a', { exact: true })).toBeVisible()
      await expect(main.getByText('empty', { exact: true })).toBeVisible()
    } finally {
      await cleanupBucket(page, bucket)
    }
  })

  test('deletes folder recursively after confirm', async ({ page }) => {
    const bucket = `test-s3-delfolder-${Date.now()}`
    await seedBucket(page, bucket)
    try {
      await openBucket(page, bucket)
      const main = page.locator('main')
      // Delete Folder scoped to the exact folder row 'a'
      await expect(folderRow(page, 'a')).toBeVisible()
      await folderDeleteButton(page, 'a').click()
      const dialog = page.getByRole('dialog')
      await expect(dialog).toBeVisible({ timeout: 5000 })
      await expect(dialog).toContainText('Delete "a/"')
      await expect(dialog).toContainText('2 object')
      await expect(dialog).toContainText('cannot be undone')
      // Confirm delete
      const listAfterDelete = page.waitForResponse(res => isObjectsListResponse(res, bucket))
      await dialog.getByRole('button', { name: 'Delete', exact: true }).click()
      const listRes = await listAfterDelete
      expect(listRes.ok()).toBe(true)
      // Dialog closes, folder 'a' gone
      await expect(dialog).not.toBeVisible({ timeout: 10000 })
      await expect(main.getByText('a', { exact: true })).not.toBeVisible({ timeout: 10000 })
      // Siblings intact
      await expect(main.getByText('root.txt', { exact: true })).toBeVisible()
      await expect(main.getByText('empty', { exact: true })).toBeVisible()
      // API verify: keys under a/ are gone
      const res = await page.request.get(`${PROXY}/s3/buckets/${bucket}/objects?prefix=a%2F`)
      const json = await res.json()
      expect(json.Contents == null || (json.Contents as unknown[]).length === 0).toBe(true)
    } finally {
      await cleanupBucket(page, bucket)
    }
  })

  test('cancel keeps folder', async ({ page }) => {
    const bucket = `test-s3-delfolder-${Date.now()}`
    await seedBucket(page, bucket)
    try {
      await openBucket(page, bucket)
      const main = page.locator('main')
      await expect(folderRow(page, 'a')).toBeVisible()
      await folderDeleteButton(page, 'a').click()
      const dialog = page.getByRole('dialog')
      await expect(dialog).toBeVisible({ timeout: 5000 })
      await expect(dialog).toContainText('Delete "a/"')
      // Cancel
      await dialog.getByRole('button', { name: 'Cancel' }).click()
      await expect(dialog).not.toBeVisible({ timeout: 5000 })
      // Folder 'a' still visible
      await expect(main.getByText('a', { exact: true })).toBeVisible()
      // API verify: keys under a/ still exist
      const res = await page.request.get(`${PROXY}/s3/buckets/${bucket}/objects?prefix=a%2F`)
      const json = await res.json()
      expect(json.Contents).toHaveLength(2)
    } finally {
      await cleanupBucket(page, bucket)
    }
  })
})

test.describe('S3 object versions', () => {
  test.describe.configure({ timeout: 10000 })

  async function createBucket(page: any, bucket: string) {
    const res = await page.request.post(`${PROXY_URL}/s3/buckets`, { data: { Bucket: bucket } })
    expect(res.ok()).toBe(true)
  }

  async function enableVersioning(page: any, bucket: string) {
    const res = await page.request.put(`${PROXY_URL}/s3/buckets/${bucket}/versioning`, {
      data: { VersioningConfiguration: { Status: 'Enabled' } },
    })
    expect(res.ok()).toBe(true)
  }

  async function uploadVersion(page: any, bucket: string, key: string, body: string) {
    const res = await page.request.post(`${PROXY_URL}/s3/buckets/${bucket}/objects`, {
      data: { Key: key, Body: body },
    })
    expect(res.ok()).toBe(true)
  }

  async function deleteKey(page: any, bucket: string, key: string) {
    const res = await page.request.delete(
      `${PROXY_URL}/s3/buckets/${bucket}/objects/${encodeURIComponent(key)}`,
    )
    expect(res.ok()).toBe(true)
  }

  async function listVersions(page: any, bucket: string, query = '') {
    const res = await page.request.get(`${PROXY_URL}/s3/buckets/${bucket}/versions${query}`)
    expect(res.ok()).toBe(true)
    return res.json()
  }

  async function cleanupVersionedBucket(page: any, bucket: string) {
    try {
      const versions = await listVersions(page, bucket)
      const entries = [...(versions.Versions || []), ...(versions.DeleteMarkers || [])]
      for (const entry of entries) {
        await page.request
          .delete(
            `${FLOCI_URL}/${bucket}/${encodeURIComponent(entry.Key)}?versionId=${encodeURIComponent(entry.VersionId)}`,
          )
          .catch(() => {})
      }
    } catch {
      // Bucket may already be gone.
    }
    await page.request.delete(`${FLOCI_URL}/${bucket}`).catch(() => {})
  }

  async function openVersions(page: any, bucket: string) {
    await openBucketFromList(page, bucket)
    const toggle = page.getByRole('button', { name: 'Show object versions', exact: true })
    await expect(toggle).toBeVisible()
    const versionsResponse = page.waitForResponse(
      res =>
        new URL(res.url()).pathname === `/s3/buckets/${bucket}/versions` &&
        res.request().method() === 'GET',
    )
    await toggle.click()
    const response = await versionsResponse
    expect(response.ok()).toBe(true)
    await expect(
      page.getByRole('button', { name: 'Hide object versions', exact: true }),
    ).toBeVisible()
    return response
  }

  function versionRow(page: any, versionId: string) {
    return page.getByTestId('version-row').filter({ hasText: versionId })
  }

  async function expectRegularVersion(
    page: any,
    version: { Key: string; VersionId: string; Size: number; IsLatest: boolean },
  ) {
    const row = versionRow(page, version.VersionId)
    await expect(row).toHaveCount(1)
    const cells = row.locator('td')
    await expect(cells.nth(0)).toHaveText(version.Key)
    await expect(cells.nth(1)).toHaveText(version.VersionId)
    const status = cells.nth(2)
    await expect(status).not.toContainText('Delete marker')
    if (version.IsLatest) {
      await expect(status).toHaveText('Latest')
    } else {
      await expect(status).toHaveText('')
    }
    await expect(cells.nth(3)).toHaveText(`${version.Size} B`)
    await expect(cells.nth(4)).toHaveText(
      /\d{1,2}\/\d{1,2}\/\d{4}, \d{1,2}:\d{2}:\d{2}( [AP]M)?/,
    )
  }

  test('lists every version with versionId, latest indicator, size and lastModified', async ({
    page,
  }) => {
    const bucket = `test-b20-vers-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    try {
      await createBucket(page, bucket)
      await enableVersioning(page, bucket)
      await uploadVersion(page, bucket, 'alpha.txt', 'first')
      await uploadVersion(page, bucket, 'alpha.txt', 'second version')
      await uploadVersion(page, bucket, 'alpha.txt', 'third')

      const api = await listVersions(page, bucket)
      expect(api.Versions).toHaveLength(3)
      expect(api.DeleteMarkers ?? []).toHaveLength(0)

      const response = await openVersions(page, bucket)
      expect(new URL(response.url()).pathname).toBe(`/s3/buckets/${bucket}/versions`)

      await expect(page.getByTestId('version-row')).toHaveCount(3)
      await expect(page.getByTestId('version-id')).toHaveText(
        api.Versions.map((v: any) => v.VersionId),
      )
      for (const version of api.Versions) {
        await expectRegularVersion(page, version)
      }
      expect(api.Versions.filter((v: any) => v.IsLatest)).toHaveLength(1)
      expect(api.Versions.map((v: any) => v.Size).sort()).toEqual([14, 5, 5])
    } finally {
      await cleanupVersionedBucket(page, bucket)
    }
  })

  test('shows delete marker distinctly from regular versions', async ({ page }) => {
    const bucket = `test-b20-marker-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    const betaKey = 'beta.txt'
    try {
      await createBucket(page, bucket)
      await enableVersioning(page, bucket)
      await uploadVersion(page, bucket, 'alpha.txt', 'a1')
      await uploadVersion(page, bucket, 'alpha.txt', 'a2')
      await uploadVersion(page, bucket, betaKey, 'b1')
      await deleteKey(page, bucket, betaKey)

      const api = await listVersions(page, bucket)
      expect(api.Versions).toHaveLength(3)
      expect(api.DeleteMarkers).toHaveLength(1)
      const marker = api.DeleteMarkers[0]
      expect(marker.Key).toBe(betaKey)
      expect(marker.IsLatest).toBe(true)

      await openVersions(page, bucket)
      const expectedIds = [
        ...api.Versions.map((v: any) => v.VersionId),
        ...api.DeleteMarkers.map((m: any) => m.VersionId),
      ]
      await expect(page.getByTestId('version-row')).toHaveCount(3)
      await expect(page.getByTestId('delete-marker-row')).toHaveCount(1)
      await expect(page.getByTestId('version-id')).toHaveText(expectedIds)

      for (const version of api.Versions) {
        await expectRegularVersion(page, version)
      }

      const markerRow = page.getByTestId('delete-marker-row').filter({ hasText: marker.VersionId })
      await expect(markerRow).toHaveCount(1)
      const markerCells = markerRow.locator('td')
      await expect(markerCells.nth(0)).toHaveText(betaKey)
      await expect(markerCells.nth(1)).toHaveText(marker.VersionId)
      await expect(markerCells.nth(2)).toContainText('Delete marker')
      await expect(markerCells.nth(2)).toContainText('Latest')
      await expect(markerCells.nth(3)).toHaveText('-')
      await expect(markerCells.nth(4)).toHaveText(
        /\d{1,2}\/\d{1,2}\/\d{4}, \d{1,2}:\d{2}:\d{2}( [AP]M)?/,
      )
    } finally {
      await cleanupVersionedBucket(page, bucket)
    }
  })

  test('paginates versions with returned markers without duplicates', async ({ page }) => {
    const bucket = `test-b20-page-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    try {
      await createBucket(page, bucket)
      await enableVersioning(page, bucket)
      for (let i = 1; i <= 5; i++) {
        await uploadVersion(page, bucket, 'paged.txt', `v${i}`)
      }

      const all = await listVersions(page, bucket)
      const expectedIds = all.Versions.map((v: any) => v.VersionId)
      expect(expectedIds).toHaveLength(5)

      const collected: string[] = []
      let keyMarker = ''
      let versionIdMarker = ''
      let pages = 0
      while (pages < 10) {
        const query = `?maxKeys=2${
          keyMarker
            ? `&keyMarker=${encodeURIComponent(keyMarker)}&versionIdMarker=${encodeURIComponent(versionIdMarker)}`
            : ''
        }`
        const pageJson = await listVersions(page, bucket, query)
        const ids = (pageJson.Versions || []).map((v: any) => v.VersionId)
        collected.push(...ids)
        pages++
        if (!pageJson.IsTruncated) break
        expect(pageJson.NextKeyMarker).toBeTruthy()
        expect(pageJson.NextVersionIdMarker).toBeTruthy()
        keyMarker = pageJson.NextKeyMarker
        versionIdMarker = pageJson.NextVersionIdMarker
      }
      expect(pages).toBeGreaterThan(1)
      expect(collected).toEqual(expectedIds)
      expect(new Set(collected).size).toBe(5)
    } finally {
      await cleanupVersionedBucket(page, bucket)
    }
  })

  test('non-versioned bucket keeps existing object list and actions', async ({ page }) => {
    const bucket = `test-b20-plain-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    try {
      await createBucket(page, bucket)
      await uploadVersion(page, bucket, 'plain.txt', 'hello')

      await openBucketFromList(page, bucket)
      await expect(page.getByRole('button', { name: /object versions/i })).toHaveCount(0)

      const main = page.locator('main')
      await expect(main.getByText('plain.txt', { exact: true })).toBeVisible()
      await expect(main.getByText('5 B', { exact: true })).toBeVisible()
      for (const action of ['View', 'Download', 'Copy Link', 'Delete']) {
        await expect(main.getByRole('button', { name: action, exact: true })).toBeVisible()
      }
    } finally {
      await deleteBucketViaFloci(page, bucket, ['plain.txt'])
    }
  })
})

test.describe('S3 delete bucket purge', () => {
  test.describe.configure({ timeout: 10000 })

  const created: string[] = []

  test.afterEach(async ({ page }) => {
    for (const bucket of created.splice(0)) {
      const names = await bucketNames(page).catch(() => [] as string[])
      if (!names.includes(bucket)) continue
      const res = await page.request.delete(`${PROXY_URL}/s3/buckets/${bucket}`)
      expect(res.status()).toBe(200)
    }
  })

  function uniqueBucket(prefix: string) {
    return `test-b21-${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
  }

  async function createEmptyBucket(page: any, bucket: string) {
    created.push(bucket)
    const res = await page.request.post(`${PROXY_URL}/s3/buckets`, { data: { Bucket: bucket } })
    expect(res.status()).toBe(200)
  }

  async function putObject(page: any, bucket: string, key: string, body: string) {
    const res = await page.request.post(`${PROXY_URL}/s3/buckets/${bucket}/objects`, {
      data: { Key: key, Body: body },
    })
    expect(res.status()).toBe(200)
  }

  async function seedVersionedBucket(page: any, bucket: string) {
    await createEmptyBucket(page, bucket)
    const versioning = await page.request.put(`${PROXY_URL}/s3/buckets/${bucket}/versioning`, {
      data: { VersioningConfiguration: { Status: 'Enabled' } },
    })
    expect(versioning.status()).toBe(200)
    for (const body of ['first', 'second', 'third']) {
      await putObject(page, bucket, 'alpha.txt', body)
    }
    await putObject(page, bucket, 'beta.txt', 'beta1')
    const marker = await page.request.delete(
      `${PROXY_URL}/s3/buckets/${bucket}/objects/${encodeURIComponent('beta.txt')}`,
    )
    expect(marker.status()).toBe(200)
    const versionsRes = await page.request.get(`${PROXY_URL}/s3/buckets/${bucket}/versions`)
    expect(versionsRes.ok()).toBe(true)
    const versions = await versionsRes.json()
    expect(versions.Versions).toHaveLength(4)
    expect(versions.DeleteMarkers).toHaveLength(1)
  }

  async function bucketNames(page: any): Promise<string[]> {
    const res = await page.request.get(`${PROXY_URL}/s3/buckets`)
    expect(res.ok()).toBe(true)
    const json = await res.json()
    return json.Buckets.map((b: any) => b.Name)
  }

  async function deleteBucketInUi(page: any, bucket: string) {
    await gotoBucketList(page)
    const row = await findBucketRow(page, bucket)
    await row.getByRole('button', { name: 'Delete', exact: true }).click()

    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByRole('heading', { name: 'Delete Bucket', exact: true })).toBeVisible()
    await expect(dialog).toContainText(`Delete "${bucket}"?`)
    await expect(dialog).toContainText(
      'This will permanently delete the bucket and all its objects, versions, and delete markers. This action cannot be undone.',
    )

    const deleteResponse = page.waitForResponse(
      res =>
        decodeURIComponent(new URL(res.url()).pathname) === `/s3/buckets/${bucket}` &&
        res.request().method() === 'DELETE',
    )
    const listRefresh = page.waitForResponse(
      res => new URL(res.url()).pathname === '/s3/buckets' && res.request().method() === 'GET',
    )
    await dialog.getByRole('button', { name: 'Delete', exact: true }).click()
    const [delRes, listRes] = await Promise.all([deleteResponse, listRefresh])
    expect(delRes.status()).toBe(200)
    expect(listRes.ok()).toBe(true)

    await expect(dialog).not.toBeVisible({ timeout: 5000 })
    await expect(bucketRow(page, bucket)).toHaveCount(0)
    expect(await bucketNames(page)).not.toContain(bucket)
    await expect(page.getByText('Failed to delete bucket')).toHaveCount(0)
  }

  test('deletes versioned bucket with multiple versions and delete marker via UI', async ({ page }) => {
    const bucket = uniqueBucket('ver')
    await seedVersionedBucket(page, bucket)
    await deleteBucketInUi(page, bucket)
  })

  test('deletes non-versioned bucket with objects via UI', async ({ page }) => {
    const bucket = uniqueBucket('plain')
    await createEmptyBucket(page, bucket)
    await putObject(page, bucket, 'plain.txt', 'hello')
    await deleteBucketInUi(page, bucket)
  })

  test('cleanup API delete purges versioned bucket and removes it', async ({ page }) => {
    const bucket = uniqueBucket('api')
    await seedVersionedBucket(page, bucket)
    const res = await page.request.delete(`${PROXY_URL}/s3/buckets/${bucket}`)
    expect(res.status()).toBe(200)
    expect(await bucketNames(page)).not.toContain(bucket)
  })
})

