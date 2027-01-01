import { test, expect } from '../fixtures.js'

const PROXY = process.env.PROXY_URL || 'http://localhost:8081'

async function apiPost(page: any, path: string, data: any) {
  const res = await page.request.post(`${PROXY}/apigateway${path}`, { data })
  if (!res.ok()) {
    throw new Error(`POST ${path} failed (${res.status()}): ${await res.text()}`)
  }
  return res.json()
}

async function apiDelete(page: any, path: string) {
  await page.request.delete(`${PROXY}/apigateway${path}`).catch(() => {})
}

// The API lists are not paginated, so no per-page handling is needed here.

// Expands an API row and waits for the stages request that the expansion fires
// (V2: GET /apigateway/apis/{id}/stages, V1: GET /apigateway/rest-apis/{id}/stages)
async function expandRow(page: any, row: any) {
  const stagesLoaded = page.waitForResponse(
    (res: any) =>
      res.request().method() === 'GET' &&
      new URL(res.url()).pathname.endsWith('/stages'),
    { timeout: 8000 }
  )
  await row.locator('.grid.grid-cols-12').first().click()
  await stagesLoaded
}

async function openTabAndExpand(page: any, tabName: string, name: string) {
  // Anchor on the API list request that populates the tab's rows
  // (V1: GET /apigateway/rest-apis at mount, V2: GET /apigateway/apis on tab switch)
  const listLoaded = page.waitForResponse(
    (res: any) =>
      res.request().method() === 'GET' &&
      /\/apigateway\/(apis|rest-apis)$/.test(new URL(res.url()).pathname),
    { timeout: 8000 }
  )
  await page.goto('/#/services/api-gateway')
  await page.waitForLoadState('domcontentloaded')
  await page.getByRole('tab', { name: tabName, exact: true }).click()
  await page.waitForLoadState('domcontentloaded')
  await listLoaded
  const row = page.locator('.border.rounded-lg').filter({ hasText: name }).first()
  await expect(row).toBeVisible({ timeout: 10000 })
  await expandRow(page, row)
}

async function seedV2Api(page: any, name: string): Promise<string> {
  const api = await apiPost(page, '/apis', { Name: name, ProtocolType: 'HTTP', Description: 'e2e' })
  const apiId = api.ApiId || api.apiId
  const integration = await apiPost(page, `/apis/${apiId}/integrations`, {
    IntegrationType: 'HTTP_PROXY',
    IntegrationUri: 'https://example.com',
    IntegrationMethod: 'GET',
    PayloadFormatVersion: '1.0',
  })
  const integrationId = integration.IntegrationId || integration.integrationId
  await apiPost(page, `/apis/${apiId}/routes`, {
    RouteKey: 'GET /test',
    Target: `integrations/${integrationId}`,
  })
  await apiPost(page, `/apis/${apiId}/stages`, {
    StageName: 'prod',
    AutoDeploy: true,
    Description: 'e2e stage',
  })
  return apiId
}

async function seedV1Api(page: any, name: string): Promise<string> {
  const api = await apiPost(page, '/rest-apis', { name, Description: 'e2e' })
  const apiId = api.Id || api.id
  const deployment = await apiPost(page, `/rest-apis/${apiId}/deployments`, {
    stageName: 'prod',
    description: 'e2e deployment',
  })
  const deploymentId = deployment.Id || deployment.id
  await apiPost(page, `/rest-apis/${apiId}/stages`, {
    deploymentId,
    stageName: 'prod',
    description: 'e2e stage',
  })
  return apiId
}

test.describe('API Gateway V2', () => {
  test.describe.configure({ timeout: 10000 })
  let apiName: string
  let apiId: string

  test.beforeEach(async ({ page }) => {
    apiName = `test-v2-${Date.now()}`
    apiId = await seedV2Api(page, apiName)
    await openTabAndExpand(page, 'API Gateway V2', apiName)
  })

  test.afterEach(async ({ page }) => {
    if (apiId) await apiDelete(page, `/apis/${apiId}`)
  })

  test('edit route pre-populates', async ({ page }) => {
    await page.locator('button[title="Edit Route"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByLabel('Route Key')).toHaveValue('GET /test')
  })

  test('edit integration pre-populates', async ({ page }) => {
    await page.locator('button[title="Edit Integration"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByLabel('URI')).toHaveValue('https://example.com')
  })

  test('edit stage pre-populates', async ({ page }) => {
    await page.locator('button[title="Edit Stage"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByLabel('Description')).toHaveValue('e2e stage')
  })

  test('edit route updates target', async ({ page }) => {
    await page.locator('button[title="Edit Route"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await dialog.getByLabel('Target Type').selectOption('http')
    await dialog.getByLabel('HTTP Proxy URL').fill('https://updated.example.com')
    await dialog.getByRole('button', { name: 'Save' }).click()
    await expect(dialog).not.toBeVisible()

    const res = await page.request.get(`${PROXY}/apigateway/apis/${apiId}/routes`)
    const body = await res.json()
    const items = body.Items || body.items || []
    const route = items.find((r: any) => (r.RouteKey || r.routeKey) === 'GET /test')
    expect(route?.Target || route?.target).toBe('https://updated.example.com')
  })

  test('view route modal', async ({ page }) => {
    await page.locator('button[title="View Route"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog).toContainText('GET /test')
  })

  test('view integration modal', async ({ page }) => {
    await page.locator('button[title="View Integration"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog).toContainText('https://example.com')
  })

  test('view stage modal', async ({ page }) => {
    await page.locator('button[title="View Stage"]').first().click()
    await expect(page.getByRole('dialog')).toBeVisible()
  })

  test('edit route with JWT auth pre-populates', async ({ page }) => {
    // Seed JWT authorizer + route with JWT auth
    const auth = await apiPost(page, `/apis/${apiId}/authorizers`, {
      Name: 'test-jwt',
      AuthorizerType: 'JWT',
      JwtConfiguration: { Issuer: 'https://test-issuer', Audience: ['test-aud'] },
    })
    const authId = auth.AuthorizerId || auth.authorizerId
    
    const int = await apiPost(page, `/apis/${apiId}/integrations`, {
      IntegrationType: 'HTTP_PROXY',
      IntegrationUri: 'https://jwt.example.com',
      IntegrationMethod: 'GET',
      PayloadFormatVersion: '1.0',
    })
    const intId = int.IntegrationId || int.integrationId
    
    await apiPost(page, `/apis/${apiId}/routes`, {
      RouteKey: 'GET /jwt-test',
      Target: `integrations/${intId}`,
      AuthorizationType: 'JWT',
      AuthorizerId: authId,
    })

    // Refresh to see new route
    await page.reload()
    await page.waitForLoadState('domcontentloaded')
    const row = page.locator('.border.rounded-lg').filter({ hasText: apiName }).first()
    await expect(row).toBeVisible({ timeout: 10000 })
    await expandRow(page, row)

    // Click Edit Route on JWT-authenticated route
    const jwtRouteRow = row.locator('div').filter({ hasText: /^GET \/jwt-test/ }).first()
    await jwtRouteRow.locator('button[title="Edit Route"]').click()
    
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    
    // Verify Authorization dropdown shows JWT
    await expect(dialog.getByLabel('Authorization')).toHaveValue('JWT')
    
    // Verify Authorizer ID field visible + pre-filled
    await expect(dialog.getByLabel('Authorizer ID')).toBeVisible()
    await expect(dialog.getByLabel('Authorizer ID')).toHaveValue(authId)
  })
})

test.describe('API Gateway V1', () => {
  test.describe.configure({ timeout: 10000 })
  let apiName: string
  let apiId: string

  test.beforeEach(async ({ page }) => {
    apiName = `test-v1-${Date.now()}`
    apiId = await seedV1Api(page, apiName)
    await openTabAndExpand(page, 'API Gateway', apiName)
  })

  test.afterEach(async ({ page }) => {
    if (apiId) await apiDelete(page, `/rest-apis/${apiId}`)
  })

  test('view deployment modal', async ({ page }) => {
    await page.locator('button[title="View Deployment"]').first().click()
    await expect(page.getByRole('dialog')).toBeVisible()
  })

  test('edit deployment pre-populates', async ({ page }) => {
    await page.locator('button[title="Edit Deployment"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByLabel('Description')).toHaveValue('e2e deployment')
  })

  test('view stage modal', async ({ page }) => {
    await page.locator('button[title="View Stage"]').first().click()
    await expect(page.getByRole('dialog')).toBeVisible()
  })

  test('edit stage pre-populates', async ({ page }) => {
    await page.locator('button[title="Edit Stage"]').first().click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByLabel('Description')).toHaveValue('e2e stage')
  })
})
