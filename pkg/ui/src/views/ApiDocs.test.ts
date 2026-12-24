import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { OpenApiDocument } from '@/components/api/openapiSpec'
import type { OpenApiServiceManifestEntry } from '@/components/api/openapiSplit'

const settingsState = vi.hoisted(() => ({ darkMode: false }))
const serviceApi = vi.hoisted(() => ({
  getOpenApiServiceManifest: vi.fn(),
  loadOpenApiService: vi.fn(),
}))

vi.mock('@/stores/settings', () => ({
  useSettingsStore: () => settingsState,
}))

vi.mock('@/components/api/openapiServices', () => serviceApi)

import ApiDocs from './ApiDocs.vue'

const manifest: OpenApiServiceManifestEntry[] = [
  { id: 'management', name: 'Management', operationCount: 2 },
  { id: 's3', name: 'S3', description: 'Storage', operationCount: 27 },
  { id: 'lambda', name: 'Lambda', operationCount: 12 },
]

function makeSpec(title: string, path: string): OpenApiDocument {
  return {
    openapi: '3.0.0',
    info: { title, version: '1.0.0' },
    tags: [{ name: title }],
    paths: {
      [path]: {
        get: {
          tags: [title],
          responses: { '200': { description: 'ok' } },
        },
      },
    },
  }
}

const specs: Record<string, OpenApiDocument> = {
  management: makeSpec('Management', '/health'),
  s3: makeSpec('S3', '/s3/buckets'),
  lambda: makeSpec('Lambda', '/lambda/functions'),
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

const viewerStub = {
  name: 'OpenApiViewer',
  props: ['spec', 'parseError', 'dark'],
  template: '<div data-testid="openapi-viewer-stub">{{ spec?.info?.title }}</div>',
}

function mountDocs() {
  return mount(ApiDocs, {
    global: { stubs: { OpenApiViewer: viewerStub } },
  })
}

describe('ApiDocs view', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    settingsState.darkMode = false
    serviceApi.getOpenApiServiceManifest.mockReset()
    serviceApi.loadOpenApiService.mockReset()
    serviceApi.getOpenApiServiceManifest.mockReturnValue(manifest)
    serviceApi.loadOpenApiService.mockImplementation(async (id: string) => specs[id])
  })

  it('renders the heading and an accessible service selector with all manifest entries', async () => {
    const wrapper = mountDocs()
    await flushPromises()

    expect(wrapper.find('[data-testid="api-docs-view"]').exists()).toBe(true)
    expect(wrapper.find('h1').text()).toBe('API Docs')
    expect(wrapper.find('header p').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('OpenAPI reference rendered')
    expect(wrapper.text()).not.toContain('pkg/api/openapi.yaml')

    const label = wrapper.find('label[for="api-docs-service-select"]')
    expect(label.exists()).toBe(true)
    expect(label.text()).toBe('Service')
    const select = wrapper.find('[data-testid="api-docs-service-select"]')
    expect(select.exists()).toBe(true)
    expect(select.element.tagName).toBe('SELECT')
    expect((select.element as HTMLSelectElement).value).toBe('management')

    const options = select.findAll('option')
    expect(options.map((option) => option.text())).toEqual(['Management', 'S3', 'Lambda'])
    expect(options.map((option) => option.attributes('value'))).toEqual([
      'management',
      's3',
      'lambda',
    ])
    wrapper.unmount()
  })

  it('loads the first manifest service by default and passes it to OpenApiViewer', async () => {
    const wrapper = mountDocs()
    await flushPromises()

    expect(serviceApi.getOpenApiServiceManifest).toHaveBeenCalledTimes(1)
    expect(serviceApi.loadOpenApiService).toHaveBeenCalledTimes(1)
    expect(serviceApi.loadOpenApiService).toHaveBeenCalledWith('management')

    const viewer = wrapper.findComponent({ name: 'OpenApiViewer' })
    expect(viewer.props('parseError')).toBeNull()
    expect(viewer.props('spec')).toEqual(specs.management)
    expect(viewer.props('dark')).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-stub"]').text()).toBe('Management')
    expect(wrapper.find('[data-testid="api-docs-loading"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('lazy-loads only the selected service when the selector changes', async () => {
    const wrapper = mountDocs()
    await flushPromises()

    await wrapper.find('[data-testid="api-docs-service-select"]').setValue('lambda')
    await flushPromises()

    expect(serviceApi.loadOpenApiService).toHaveBeenLastCalledWith('lambda')
    expect(serviceApi.loadOpenApiService).toHaveBeenCalledTimes(2)
    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).props('spec')).toEqual(specs.lambda)
    expect(wrapper.find('[data-testid="openapi-viewer-stub"]').text()).toBe('Lambda')
    expect((wrapper.find('[data-testid="api-docs-service-select"]').element as HTMLSelectElement).value)
      .toBe('lambda')
    wrapper.unmount()
  })

  it('shows a loading state while the service chunk loads', async () => {
    const pending = deferred<OpenApiDocument>()
    serviceApi.loadOpenApiService.mockImplementationOnce(() => pending.promise)

    const wrapper = mountDocs()
    await flushPromises()

    expect(wrapper.find('[data-testid="api-docs-view"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-loading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-loading"]').text()).toContain('Loading API reference')
    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).exists()).toBe(false)

    pending.resolve(specs.management)
    await flushPromises()

    expect(wrapper.find('[data-testid="api-docs-loading"]').exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).props('spec')).toEqual(specs.management)
    wrapper.unmount()
  })

  it('ignores a stale service response when a newer selection was made', async () => {
    const first = deferred<OpenApiDocument>()
    const second = deferred<OpenApiDocument>()
    serviceApi.loadOpenApiService
      .mockImplementationOnce(() => first.promise)
      .mockImplementationOnce(() => second.promise)

    const wrapper = mountDocs()
    await flushPromises()
    expect(wrapper.find('[data-testid="api-docs-loading"]').exists()).toBe(true)

    await wrapper.find('[data-testid="api-docs-service-select"]').setValue('s3')
    await flushPromises()
    second.resolve(specs.s3)
    await flushPromises()

    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).props('spec')).toEqual(specs.s3)

    first.resolve(specs.management)
    await flushPromises()

    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).props('spec')).toEqual(specs.s3)
    expect(wrapper.find('[data-testid="openapi-viewer-stub"]').text()).toBe('S3')
    expect(wrapper.find('[data-testid="api-docs-error"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows an error state when the selected chunk fails to load', async () => {
    serviceApi.loadOpenApiService.mockRejectedValueOnce(new Error('Chunk load failed'))

    const wrapper = mountDocs()
    await flushPromises()

    expect(wrapper.find('[data-testid="api-docs-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-error"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-error"]').text()).toContain('Unable to load API reference')
    expect(wrapper.find('[data-testid="api-docs-error-message"]').text()).toBe('Chunk load failed')
    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows an error state when the manifest is empty or fails', async () => {
    serviceApi.getOpenApiServiceManifest.mockReturnValueOnce([])
    let wrapper = mountDocs()
    await flushPromises()

    expect(wrapper.find('[data-testid="api-docs-error-message"]').text()).toBe(
      'No API services are available.'
    )
    expect(wrapper.find('[data-testid="api-docs-service-select"]').exists()).toBe(false)
    expect(serviceApi.loadOpenApiService).not.toHaveBeenCalled()
    wrapper.unmount()

    serviceApi.getOpenApiServiceManifest.mockImplementationOnce(() => {
      throw new Error('Manifest unavailable')
    })
    wrapper = mountDocs()
    await flushPromises()

    expect(wrapper.find('[data-testid="api-docs-error-message"]').text()).toBe('Manifest unavailable')
    wrapper.unmount()
  })

  it('passes dark theme from settings store', async () => {
    settingsState.darkMode = true
    const wrapper = mountDocs()
    await flushPromises()

    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).props('dark')).toBe(true)
    expect(wrapper.find('h1').classes()).toContain('text-dark-text')
    wrapper.unmount()
  })

  it('does not apply a chunk that resolves after unmount', async () => {
    const pending = deferred<OpenApiDocument>()
    serviceApi.loadOpenApiService.mockImplementationOnce(() => pending.promise)

    const wrapper = mountDocs()
    await flushPromises()
    wrapper.unmount()

    pending.resolve(specs.management)
    await flushPromises()
    expect(serviceApi.loadOpenApiService).toHaveBeenCalledTimes(1)
  })
})
