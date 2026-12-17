import { describe, it, expect, vi, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import OpenApiViewer from './OpenApiViewer.vue'
import type { OpenApiDocument } from './openapiSpec'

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

describe('OpenApiViewer', () => {
  afterEach(() => {
    window.history.replaceState(null, '', '/')
  })

  it('shows loading state while Redoc is loading', async () => {
    const pending = deferred<{ init: () => { unmount: () => void } }>()
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: () => pending.promise,
      },
    })

    await flushPromises()
    expect(wrapper.attributes('data-state')).toBe('loading')
    expect(wrapper.find('[data-testid="openapi-viewer-loading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="openapi-viewer-loading"]').text()).toContain('Loading API reference')
    expect(wrapper.find('[data-testid="openapi-viewer-error"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-content"]').exists()).toBe(true)

    wrapper.unmount()
  })

  it('initializes Redoc with the parsed spec and container element', async () => {
    const unmount = vi.fn()
    const init = vi.fn((_spec: unknown, _options: unknown, element?: HTMLElement) => {
      if (element) element.textContent = 'Redoc rendered reference'
      return { unmount }
    })
    const loadRedoc = vi.fn(async () => ({ init }))

    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc,
      },
    })
    await flushPromises()

    expect(loadRedoc).toHaveBeenCalledTimes(1)
    expect(init).toHaveBeenCalledTimes(1)
    const [specArg, optionsArg, elementArg] = init.mock.calls[0]
    expect(specArg).toEqual(sampleSpec)
    expect(optionsArg).toEqual(expect.objectContaining({
      hideDownloadButtons: true,
      disableTelemetry: true,
      router: 'history',
    }))
    expect(elementArg).toBe(wrapper.find('[data-testid="openapi-viewer-content"]').element)

    expect(wrapper.attributes('data-state')).toBe('ready')
    expect(wrapper.find('[data-testid="openapi-viewer-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-error"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-content"]').text()).toBe('Redoc rendered reference')

    wrapper.unmount()
    expect(unmount).toHaveBeenCalledTimes(1)
  })

  it('supports a module with a default init export', async () => {
    const init = vi.fn(() => ({ unmount: vi.fn() }))
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => ({ default: { init } }),
      },
    })
    await flushPromises()

    expect(init).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('shows error state when parseError prop is provided and skips loading Redoc', async () => {
    const loadRedoc = vi.fn()
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: null,
        parseError: 'Failed to parse OpenAPI YAML: bad input',
        loadRedoc,
      },
    })
    await flushPromises()

    expect(loadRedoc).not.toHaveBeenCalled()
    expect(wrapper.attributes('data-state')).toBe('error')
    expect(wrapper.find('[data-testid="openapi-viewer-error"]').exists()).toBe(true)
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

  it('shows error state when the Redoc module fails to load', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => {
          throw new Error('Failed to fetch dynamically imported module')
        },
      },
    })
    await flushPromises()

    expect(wrapper.attributes('data-state')).toBe('error')
    expect(wrapper.find('[data-testid="openapi-viewer-error-message"]').text()).toBe(
      'Failed to fetch dynamically imported module'
    )
    wrapper.unmount()
  })

  it('shows error state when the Redoc module has no init function', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => ({}),
      },
    })
    await flushPromises()

    expect(wrapper.attributes('data-state')).toBe('error')
    expect(wrapper.find('[data-testid="openapi-viewer-error-message"]').text()).toBe(
      'Redoc renderer is unavailable.'
    )
    wrapper.unmount()
  })

  it('cleans up the Redoc instance and container on unmount', async () => {
    const unmount = vi.fn()
    const init = vi.fn((_spec: unknown, _options: unknown, element?: HTMLElement) => {
      if (element) element.innerHTML = '<div>old content</div>'
      return { unmount }
    })
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => ({ init }),
      },
    })
    await flushPromises()

    const content = wrapper.find('[data-testid="openapi-viewer-content"]').element
    wrapper.unmount()
    expect(unmount).toHaveBeenCalledTimes(1)
    expect(content.childNodes.length).toBe(0)
  })

  it('does not initialize Redoc if unmounted before the loader resolves', async () => {
    const pending = deferred<{ init: ReturnType<typeof vi.fn> }>()
    const init = vi.fn()
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: () => pending.promise,
      },
    })
    wrapper.unmount()

    pending.resolve({ init })
    await flushPromises()
    expect(init).not.toHaveBeenCalled()
  })

  it('unmounts a handle that resolves after a re-initialization', async () => {
    const lateUnmount = vi.fn()
    const first = deferred<{ init: () => { unmount: () => void } }>()
    const secondInit = vi.fn(() => ({ unmount: vi.fn() }))
    const loadRedoc = vi.fn()
      .mockImplementationOnce(() => first.promise)
      .mockImplementationOnce(async () => ({ init: secondInit }))

    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc,
      },
    })

    await wrapper.setProps({
      spec: { ...sampleSpec, info: { title: 'Updated API', version: '2.0.0' } },
    })
    await flushPromises()

    first.resolve({ init: () => ({ unmount: lateUnmount }) })
    await flushPromises()

    expect(secondInit).toHaveBeenCalledTimes(1)
    expect(lateUnmount).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('applies dark theme state', async () => {
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        dark: true,
        loadRedoc: async () => ({ init: () => ({ unmount: vi.fn() }) }),
      },
    })
    await flushPromises()

    expect(wrapper.attributes('data-theme')).toBe('dark')
    expect(wrapper.classes()).toContain('openapi-viewer--dark')
    wrapper.unmount()
  })

  it('cleans up the previous instance before re-initializing on spec change', async () => {
    const firstUnmount = vi.fn()
    const firstInit = vi.fn(() => ({ unmount: firstUnmount }))
    const secondInit = vi.fn(() => ({ unmount: vi.fn() }))
    const loadRedoc = vi.fn()
      .mockResolvedValueOnce({ init: firstInit })
      .mockResolvedValueOnce({ init: secondInit })

    const wrapper = mount(OpenApiViewer, {
      props: { spec: sampleSpec, loadRedoc },
    })
    await flushPromises()
    expect(firstInit).toHaveBeenCalledTimes(1)

    await wrapper.setProps({ spec: { ...sampleSpec, info: { title: 'New Title', version: '2.0.0' } } })
    await flushPromises()

    expect(firstUnmount).toHaveBeenCalledTimes(1)
    expect(secondInit).toHaveBeenCalledTimes(1)
    expect(secondInit.mock.calls[0][0]).toEqual(
      expect.objectContaining({ info: expect.objectContaining({ title: 'New Title' }) })
    )
    wrapper.unmount()
  })

  it('navigates internal Redoc links without changing the app hash URL', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const seenLocations: string[] = []
    const onPopState = () => {
      seenLocations.push(`${window.location.pathname}${window.location.search}${window.location.hash}`)
    }
    window.addEventListener('popstate', onPopState)

    const init = vi.fn((_spec: unknown, _options: unknown, element?: HTMLElement) => {
      const link = document.createElement('a')
      link.href = '/health'
      link.textContent = 'Health'
      element?.appendChild(link)
      return { unmount: vi.fn() }
    })
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => ({ init }),
      },
    })
    await flushPromises()

    const clickEvent = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
    wrapper.find('a[href="/health"]').element.dispatchEvent(clickEvent)
    await flushPromises()

    expect(clickEvent.defaultPrevented).toBe(true)
    // Temporary location keeps Redoc's target pathname and the app's /api-docs hash
    // so Vue Router's popstate listener does not redirect away from the viewer.
    expect(seenLocations).toEqual(['/health#/api-docs'])
    expect(window.location.href).toBe('http://localhost:3000/#/api-docs')

    wrapper.unmount()
    window.removeEventListener('popstate', onPopState)
  })

  it('does not intercept external links inside Redoc content', async () => {
    window.history.replaceState(null, '', '/#/api-docs')
    const seenLocations: string[] = []
    const onPopState = () => seenLocations.push(window.location.pathname)
    window.addEventListener('popstate', onPopState)

    const init = vi.fn((_spec: unknown, _options: unknown, element?: HTMLElement) => {
      const link = document.createElement('a')
      link.href = 'https://example.com/docs'
      link.target = '_blank'
      link.textContent = 'External'
      element?.appendChild(link)
      return { unmount: vi.fn() }
    })
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => ({ init }),
      },
    })
    await flushPromises()

    // Prevent any real navigation attempt in happy-dom while observing that our handler stays out.
    const preventNavigation = (event: Event) => event.preventDefault()
    wrapper.find('a').element.addEventListener('click', preventNavigation)
    wrapper.find('a').element.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 }))
    await flushPromises()

    expect(seenLocations).toEqual([])
    expect(window.location.href).toBe('http://localhost:3000/#/api-docs')
    wrapper.unmount()
    window.removeEventListener('popstate', onPopState)
  })

  it('rewrites Redocly CDN logo image sources to a local data URI', async () => {
    const init = vi.fn((_spec: unknown, _options: unknown, element?: HTMLElement) => {
      const imgByProperty = document.createElement('img')
      imgByProperty.src = 'https://cdn.redoc.ly/redoc/logo-mini-full.svg'
      imgByProperty.alt = 'redocly logo'
      element?.appendChild(imgByProperty)

      const imgByAttribute = document.createElement('img')
      imgByAttribute.setAttribute('src', 'https://cdn.redoc.ly/redoc/logo-mini.svg')
      element?.appendChild(imgByAttribute)
      return { unmount: vi.fn() }
    })
    const wrapper = mount(OpenApiViewer, {
      props: {
        spec: sampleSpec,
        loadRedoc: async () => ({ init }),
      },
    })
    await flushPromises()

    const images = wrapper.findAll('img')
    expect(images).toHaveLength(2)
    for (const image of images) {
      expect(image.attributes('src')).toMatch(/^data:image\/gif;base64,/)
      expect(image.attributes('src')).not.toContain('cdn.redoc.ly')
    }
    expect(wrapper.html()).not.toContain('cdn.redoc.ly')

    wrapper.unmount()

    const restoredImage = document.createElement('img')
    restoredImage.src = 'https://cdn.redoc.ly/redoc/logo-mini.svg'
    expect(restoredImage.getAttribute('src')).toContain('cdn.redoc.ly')
  })
})
