import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createRouter, createWebHashHistory } from 'vue-router'
import OpenApiViewer from './OpenApiViewer.vue'
import type { OpenApiDocument } from './openapiSpec'
import type { RapidocLoader } from './rapidocLoader'

const sampleSpec: OpenApiDocument = {
  openapi: '3.0.0',
  info: { title: 'Sample API', version: '1.0.0' },
  paths: {
    '/ping': {
      get: {
        summary: 'Ping',
        responses: { '200': { description: 'ok' } },
      },
    },
  },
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

const resolvedLoader = (): RapidocLoader => vi.fn(async () => undefined)

let createObjectUrlSpy: ReturnType<typeof vi.spyOn>
let revokeObjectUrlSpy: ReturnType<typeof vi.spyOn>
let createdBlobs: Blob[]
let objectUrlCounter: number

beforeEach(() => {
  createdBlobs = []
  objectUrlCounter = 0
  createObjectUrlSpy = vi.spyOn(URL, 'createObjectURL').mockImplementation((object: Blob | MediaSource) => {
    createdBlobs.push(object as Blob)
    objectUrlCounter += 1
    return `blob:http://localhost:3000/spec-${objectUrlCounter}`
  })
  revokeObjectUrlSpy = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined)
})

afterEach(() => {
  vi.restoreAllMocks()
  window.history.replaceState(null, '', '/')
  document.body.innerHTML = ''
})

function rapidocElement(wrapper: ReturnType<typeof mount>): HTMLElement | null {
  return wrapper.find('[data-testid="openapi-viewer-rapidoc"]').element as HTMLElement | null
}

function appendAnchor(
  wrapper: ReturnType<typeof mount>,
  attributes: Record<string, string>,
): HTMLAnchorElement {
  const anchor = document.createElement('a')
  for (const [name, value] of Object.entries(attributes)) {
    anchor.setAttribute(name, value)
  }
  anchor.textContent = 'link'
  const host = wrapper.find('[data-testid="openapi-viewer-rapidoc"]').element
  host.appendChild(anchor)
  return anchor
}

async function mountApiDocsRoute(loader: RapidocLoader) {
  const DashboardView = {
    name: 'DashboardView',
    template: '<div data-testid="dashboard-view">Dashboard</div>',
  }
  const ApiDocsRoute = {
    name: 'ApiDocsRoute',
    components: { OpenApiViewer },
    setup: () => ({
      spec: sampleSpec,
      loadRapidoc: loader,
    }),
    template: `
      <section data-testid="api-docs-route">
        <h1>API Docs</h1>
        <OpenApiViewer :spec="spec" :load-rapidoc="loadRapidoc" />
      </section>
    `,
  }
  const router = createRouter({
    history: createWebHashHistory(),
    routes: [
      { path: '/', component: DashboardView },
      { path: '/api-docs', component: ApiDocsRoute },
      { path: '/:pathMatch(.*)*', redirect: '/' },
    ],
  })
  await router.push('/api-docs')
  await router.isReady()
  const wrapper = mount({ template: '<router-view />' }, {
    attachTo: document.body,
    global: { plugins: [router] },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('OpenApiViewer', () => {
  it('shows loading state while the RapiDoc loader is pending', async () => {
    const pending = deferred<void>()
    const loader = vi.fn(() => pending.promise)
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRapidoc: loader,
      },
    })

    await flushPromises()
    expect(loader).toHaveBeenCalledTimes(1)
    expect(wrapper.attributes('data-state')).toBe('loading')
    expect(wrapper.find('[data-testid="openapi-viewer-loading"]').text()).toContain('Loading API reference')
    expect(wrapper.find('[data-testid="openapi-viewer-error"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-content"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="openapi-viewer-rapidoc"]').exists()).toBe(false)

    wrapper.unmount()
  })

  it('renders rapi-doc with safe read-only configuration and a blob spec URL', async () => {
    const loader = resolvedLoader()
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRapidoc: loader,
      },
    })
    await flushPromises()

    expect(loader).toHaveBeenCalledTimes(1)
    expect(wrapper.attributes('data-state')).toBe('ready')
    expect(wrapper.find('[data-testid="openapi-viewer-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-error"]').exists()).toBe(false)

    const element = rapidocElement(wrapper)
    expect(element).not.toBeNull()
    expect(element!.tagName.toLowerCase()).toBe('rapi-doc')
    expect(element!.getAttribute('spec-url')).toBe('blob:http://localhost:3000/spec-1')
    expect(element!.getAttribute('show-header')).toBe('false')
    expect(element!.getAttribute('allow-spec-url-load')).toBe('false')
    expect(element!.getAttribute('allow-spec-file-load')).toBe('false')
    expect(element!.getAttribute('allow-spec-file-download')).toBe('false')
    expect(element!.getAttribute('allow-try')).toBe('false')
    expect(element!.getAttribute('mcp')).toBe('false')
    expect(element!.getAttribute('update-route')).toBe('false')
    expect(element!.getAttribute('render-style')).toBe('focused')
    expect(element!.getAttribute('show-components')).toBe('true')
    expect(element!.getAttribute('sort-tags')).toBe('false')
    expect(element!.getAttribute('color-scheme')).toBe('light')
    expect(element!.getAttribute('theme')).toBe('#2563eb')

    expect(createObjectUrlSpy).toHaveBeenCalledTimes(1)
    expect(createdBlobs).toHaveLength(1)
    expect(createdBlobs[0].type).toBe('application/json')
    const embedded = JSON.parse(await createdBlobs[0].text())
    expect(embedded).toEqual(sampleSpec)

    wrapper.unmount()
  })

  it('supports reactively switching dark theme attributes', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        dark: true,
        loadRapidoc: resolvedLoader(),
      },
    })
    await flushPromises()

    expect(wrapper.attributes('data-theme')).toBe('dark')
    expect(wrapper.classes()).toContain('openapi-viewer--dark')
    expect(rapidocElement(wrapper)!.getAttribute('color-scheme')).toBe('dark')
    expect(rapidocElement(wrapper)!.getAttribute('theme')).toBe('#93c5fd')

    await wrapper.setProps({ dark: false })
    await flushPromises()
    expect(wrapper.attributes('data-theme')).toBe('light')
    expect(rapidocElement(wrapper)!.getAttribute('color-scheme')).toBe('light')
    expect(rapidocElement(wrapper)!.getAttribute('theme')).toBe('#2563eb')
    expect(createObjectUrlSpy).toHaveBeenCalledTimes(1)

    wrapper.unmount()
  })

  it('shows error state when parseError prop is provided and skips the loader', async () => {
    const loader = vi.fn()
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: null,
        parseError: 'Failed to parse OpenAPI YAML: bad input',
        loadRapidoc: loader,
      },
    })
    await flushPromises()

    expect(loader).not.toHaveBeenCalled()
    expect(wrapper.attributes('data-state')).toBe('error')
    expect(wrapper.find('[data-testid="openapi-viewer-error"]').text()).toContain('Unable to load API reference')
    expect(wrapper.find('[data-testid="openapi-viewer-error-message"]').text()).toBe(
      'Failed to parse OpenAPI YAML: bad input'
    )
    expect(wrapper.find('[data-testid="openapi-viewer-loading"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows error state when spec is missing', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: { spec: null },
    })
    await flushPromises()

    expect(wrapper.attributes('data-state')).toBe('error')
    expect(wrapper.find('[data-testid="openapi-viewer-error-message"]').text()).toBe(
      'OpenAPI specification is missing or invalid.'
    )
    wrapper.unmount()
  })

  it('shows error state when the RapiDoc loader fails', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRapidoc: async () => {
          throw new Error('Failed to load the RapiDoc viewer asset.')
        },
      },
    })
    await flushPromises()

    expect(wrapper.attributes('data-state')).toBe('error')
    expect(wrapper.find('[data-testid="openapi-viewer-error-message"]').text()).toBe(
      'Failed to load the RapiDoc viewer asset.'
    )
    expect(wrapper.find('[data-testid="openapi-viewer-rapidoc"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('uses a fallback error message when the loader rejects with a non-error', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRapidoc: async () => {
          throw 'nope'
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="openapi-viewer-error-message"]').text()).toBe(
      'Failed to initialize the RapiDoc API viewer.'
    )
    wrapper.unmount()
  })

  it('cleans up the rapi-doc element and revokes the blob URL on unmount', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRapidoc: resolvedLoader(),
      },
    })
    await flushPromises()

    const content = wrapper.find('[data-testid="openapi-viewer-content"]').element
    expect(content.childNodes.length).toBe(1)
    wrapper.unmount()
    expect(content.childNodes.length).toBe(0)
    expect(revokeObjectUrlSpy).toHaveBeenCalledWith('blob:http://localhost:3000/spec-1')
  })

  it('revokes the previous blob URL and renders the new spec on spec change', async () => {
    const loader = resolvedLoader()
    const wrapper = mount(OpenApiViewer, {
      props: { spec: sampleSpec, loadRapidoc: loader },
    })
    await flushPromises()
    expect(loader).toHaveBeenCalledTimes(1)

    await wrapper.setProps({ spec: { ...sampleSpec, info: { title: 'New Title', version: '2.0.0' } } })
    await flushPromises()

    expect(loader).toHaveBeenCalledTimes(2)
    expect(revokeObjectUrlSpy).toHaveBeenCalledWith('blob:http://localhost:3000/spec-1')
    const element = rapidocElement(wrapper)
    expect(element!.getAttribute('spec-url')).toBe('blob:http://localhost:3000/spec-2')
    expect(wrapper.findAll('rapi-doc')).toHaveLength(1)
    const embedded = JSON.parse(await createdBlobs[1].text())
    expect(embedded.info.title).toBe('New Title')
    wrapper.unmount()
  })

  it('does not render when unmounted before the loader resolves', async () => {
    const pending = deferred<void>()
    const wrapper = mount(OpenApiViewer, {
      props: { spec: sampleSpec, loadRapidoc: () => pending.promise },
    })
    wrapper.unmount()

    pending.resolve()
    await flushPromises()
    expect(createObjectUrlSpy).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="openapi-viewer-rapidoc"]').exists()).toBe(false)
  })

  it('ignores a stale loader that resolves after a re-initialization', async () => {
    const first = deferred<void>()
    const second = vi.fn(async () => undefined)
    const loader = vi.fn()
      .mockImplementationOnce(() => first.promise)
      .mockImplementationOnce(second)

    const wrapper = mount(OpenApiViewer, {
      props: { spec: sampleSpec, loadRapidoc: loader },
    })

    await wrapper.setProps({ spec: { ...sampleSpec, info: { title: 'Updated API', version: '2.0.0' } } })
    await flushPromises()
    expect(second).toHaveBeenCalledTimes(1)

    first.resolve()
    await flushPromises()

    expect(second).toHaveBeenCalledTimes(1)
    expect(createObjectUrlSpy).toHaveBeenCalledTimes(1)
    const embedded = JSON.parse(await createdBlobs[0].text())
    expect(embedded.info.title).toBe('Updated API')
    expect(wrapper.findAll('rapi-doc')).toHaveLength(1)
    wrapper.unmount()
  })

  it('prevents default navigation for internal links without blocking RapiDoc click handlers', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const wrapper = mount(OpenApiViewer, {
      attachTo: document.body,
      props: { spec: sampleSpec, loadRapidoc: resolvedLoader() },
    })
    await flushPromises()

    const anchor = appendAnchor(wrapper, { href: 'http://localhost:3000/management' })
    const rapiDocClick = vi.fn()
    wrapper.find('rapi-doc').element.addEventListener('click', rapiDocClick)

    const clickEvent = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
    anchor.dispatchEvent(clickEvent)
    await flushPromises()

    expect(clickEvent.defaultPrevented).toBe(true)
    expect(rapiDocClick).toHaveBeenCalledTimes(1)
    expect(window.location.href).toBe('http://localhost:3000/#/api-docs')
    wrapper.unmount()
  })

  it('prevents internal hash links from clobbering the app route hash', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const wrapper = mount(OpenApiViewer, {
      attachTo: document.body,
      props: { spec: sampleSpec, loadRapidoc: resolvedLoader() },
    })
    await flushPromises()

    const anchor = appendAnchor(wrapper, { href: '#/s3' })
    const clickEvent = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
    anchor.dispatchEvent(clickEvent)
    await flushPromises()

    expect(clickEvent.defaultPrevented).toBe(true)
    expect(window.location.href).toBe('http://localhost:3000/#/api-docs')
    wrapper.unmount()
  })

  it('does not intercept external, new-tab, modified, or outside clicks', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const wrapper = mount(OpenApiViewer, {
      attachTo: document.body,
      props: { spec: sampleSpec, loadRapidoc: resolvedLoader() },
    })
    await flushPromises()

    const external = appendAnchor(wrapper, { href: 'https://example.com/docs', target: '_blank' })
    const externalEvent = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
    external.addEventListener('click', (event) => event.preventDefault())
    external.dispatchEvent(externalEvent)
    expect(externalEvent.defaultPrevented).toBe(true)

    const internal = appendAnchor(wrapper, { href: '/s3' })
    const modifiedEvent = new MouseEvent('click', {
      bubbles: true,
      cancelable: true,
      button: 0,
      metaKey: true,
    })
    internal.addEventListener('click', (event) => event.preventDefault())
    internal.dispatchEvent(modifiedEvent)

    const outside = document.createElement('a')
    outside.setAttribute('href', '/outside')
    outside.addEventListener('click', (event) => event.preventDefault())
    document.body.appendChild(outside)
    const outsideEvent = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
    outside.dispatchEvent(outsideEvent)
    await flushPromises()

    expect(revokeObjectUrlSpy).not.toHaveBeenCalled()
    expect(window.location.href).toBe('http://localhost:3000/#/api-docs')
    wrapper.unmount()
  })

  it('installs one document click guard and removes it on unmount', async () => {
    const addSpy = vi.spyOn(document, 'addEventListener')
    const removeSpy = vi.spyOn(document, 'removeEventListener')
    const wrapper = mount(OpenApiViewer, {
      attachTo: document.body,
      props: { spec: sampleSpec, loadRapidoc: resolvedLoader() },
    })
    await flushPromises()

    const clickRegistrations = addSpy.mock.calls.filter(([type, , capture]) => type === 'click' && capture === true)
    expect(clickRegistrations).toHaveLength(1)
    const handler = clickRegistrations[0][1]

    await wrapper.setProps({ spec: { ...sampleSpec, info: { title: 'Again', version: '1.1.0' } } })
    await flushPromises()
    const afterReinit = addSpy.mock.calls.filter(([type, , capture]) => type === 'click' && capture === true)
    expect(afterReinit).toHaveLength(1)

    wrapper.unmount()
    expect(removeSpy).toHaveBeenCalledWith('click', handler, true)
  })

  it('keeps the /#/api-docs hash route when internal links are clicked with a real hash router', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const loader = resolvedLoader()
    const { wrapper, router } = await mountApiDocsRoute(loader)
    expect(wrapper.find('[data-testid="openapi-viewer"]').attributes('data-state')).toBe('ready')

    for (const href of ['http://localhost:3000/management', '#/s3', '/lambda']) {
      const anchor = appendAnchor(wrapper, { href })
      const clickEvent = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
      anchor.dispatchEvent(clickEvent)
      await flushPromises()

      expect(clickEvent.defaultPrevented).toBe(true)
      expect(router.currentRoute.value.fullPath).toBe('/api-docs')
      expect(window.location.href).toBe('http://localhost:3000/#/api-docs')
      expect(window.location.pathname).toBe('/')
      expect(window.location.hash).toBe('#/api-docs')
      expect(wrapper.find('[data-testid="api-docs-route"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="dashboard-view"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="openapi-viewer"]').attributes('data-state')).toBe('ready')
    }

    wrapper.unmount()
    const routerHistory = router.options.history as { destroy?: () => void }
    routerHistory.destroy?.()
  })

  it('handles clicks originating inside the rapi-doc shadow root', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const wrapper = mount(OpenApiViewer, {
      attachTo: document.body,
      props: { spec: sampleSpec, loadRapidoc: resolvedLoader() },
    })
    await flushPromises()

    const host = wrapper.find('rapi-doc').element
    const shadow = host.attachShadow({ mode: 'open' })
    const anchor = document.createElement('a')
    anchor.setAttribute('href', '/s3')
    shadow.appendChild(anchor)

    const clickEvent = new MouseEvent('click', { bubbles: true, composed: true, cancelable: true, button: 0 })
    anchor.dispatchEvent(clickEvent)
    await flushPromises()

    expect(clickEvent.defaultPrevented).toBe(true)
    expect(window.location.href).toBe('http://localhost:3000/#/api-docs')
    wrapper.unmount()
  })
})
