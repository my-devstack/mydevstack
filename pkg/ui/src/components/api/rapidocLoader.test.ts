import { describe, it, expect, vi, afterEach } from 'vitest'
import {
  createRapidocLoader,
  RAPIDOC_ASSET_URL,
  RAPIDOC_SCRIPT_ATTR,
  RAPIDOC_TAG,
} from './rapidocLoader'

interface FakeScript {
  attributes: Record<string, string>
  listeners: Record<string, Array<() => void>>
  setAttribute: (name: string, value: string) => void
  addEventListener: (type: string, listener: () => void, options?: unknown) => void
  dispatch: (type: string) => void
  remove: () => void
}

function createFakeScript(): FakeScript {
  const listeners: Record<string, Array<() => void>> = {}
  const attributes: Record<string, string> = {}
  return {
    attributes,
    listeners,
    setAttribute(name: string, value: string) {
      attributes[name] = value
    },
    addEventListener(type: string, listener: () => void) {
      listeners[type] = [...(listeners[type] ?? []), listener]
    },
    dispatch(type: string) {
      for (const listener of listeners[type] ?? []) listener()
    },
    remove() {},
  }
}

function createFakeDocument(existingScript?: FakeScript) {
  const appended: FakeScript[] = []
  const children: FakeScript[] = existingScript ? [existingScript] : []
  const head = {
    appendChild(node: FakeScript) {
      appended.push(node)
      children.push(node)
      node.remove = () => {
        const index = children.indexOf(node)
        if (index >= 0) children.splice(index, 1)
      }
      return node
    },
  }
  return {
    document: {
      head,
      createElement: vi.fn(() => createFakeScript()),
      querySelector: vi.fn((selector: string) => {
        if (selector !== `script[${RAPIDOC_SCRIPT_ATTR}]`) return null
        return children.find((child) => child.attributes[RAPIDOC_SCRIPT_ATTR] !== undefined) ?? null
      }),
    } as unknown as Document,
    appended,
    children,
  }
}

function createFakeRegistry(options: {
  defined?: boolean
  whenDefined?: () => Promise<void>
} = {}) {
  const whenDefined = vi.fn(options.whenDefined ?? (() => Promise.resolve()))
  return {
    registry: {
      get: vi.fn(() => (options.defined ? class {} : undefined)),
      whenDefined,
    } as unknown as CustomElementRegistry,
    whenDefined,
  }
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('rapidocLoader', () => {
  it('exports the local rapidoc asset URL', () => {
    expect(typeof RAPIDOC_ASSET_URL).toBe('string')
    expect(RAPIDOC_ASSET_URL.length).toBeGreaterThan(0)
    expect(RAPIDOC_ASSET_URL).not.toMatch(/^https?:\/\//)
  })

  it('rejects when DOM APIs are unavailable', async () => {
    const loader = createRapidocLoader({
      assetUrl: '/assets/rapidoc.js',
      document: undefined,
      customElements: undefined,
    })
    await expect(loader()).rejects.toThrow('RapiDoc custom elements are unavailable in this environment.')
  })

  it('resolves immediately when rapi-doc is already defined', async () => {
    const { document } = createFakeDocument()
    const { registry } = createFakeRegistry({ defined: true })
    const loader = createRapidocLoader({ assetUrl: '/assets/rapidoc.js', document, customElements: registry })

    await expect(loader()).resolves.toBeUndefined()
    expect(document.createElement).not.toHaveBeenCalled()
    expect(registry.whenDefined).not.toHaveBeenCalled()
  })

  it('appends one module script and caches the load promise', async () => {
    const { document, appended } = createFakeDocument()
    const { registry, whenDefined } = createFakeRegistry({ defined: false })
    const loader = createRapidocLoader({ assetUrl: '/assets/rapidoc.js', document, customElements: registry })

    const first = loader()
    const second = loader()
    expect(second).toBe(first)
    expect(appended).toHaveLength(1)
    const script = appended[0]
    expect(script.attributes[RAPIDOC_SCRIPT_ATTR]).toBe('true')
    expect(script.attributes.type).toBe('module')
    expect(script.attributes.src).toBe('/assets/rapidoc.js')

    script.dispatch('load')
    await expect(first).resolves.toBeUndefined()
    expect(whenDefined).toHaveBeenCalledWith(RAPIDOC_TAG)

    await expect(loader()).resolves.toBeUndefined()
    expect(document.createElement).toHaveBeenCalledTimes(1)
  })

  it('waits for an existing loader script instead of appending another', async () => {
    const existing = createFakeScript()
    existing.setAttribute(RAPIDOC_SCRIPT_ATTR, 'true')
    const { document, appended } = createFakeDocument(existing)
    const { registry } = createFakeRegistry({ defined: false })
    const loader = createRapidocLoader({ assetUrl: '/assets/rapidoc.js', document, customElements: registry })

    await expect(loader()).resolves.toBeUndefined()
    expect(appended).toHaveLength(0)
    expect(document.querySelector).toHaveBeenCalledWith(`script[${RAPIDOC_SCRIPT_ATTR}]`)
    expect(registry.whenDefined).toHaveBeenCalledWith(RAPIDOC_TAG)
  })

  it('rejects, removes the failed script and resets so retry can succeed', async () => {
    const { document, appended, children } = createFakeDocument()
    const { registry } = createFakeRegistry({ defined: false })
    const loader = createRapidocLoader({ assetUrl: '/assets/rapidoc.js', document, customElements: registry })

    const first = loader()
    expect(children).toHaveLength(1)
    appended[0].dispatch('error')
    await expect(first).rejects.toThrow('Failed to load the RapiDoc viewer asset.')
    expect(children).toHaveLength(0)
    expect(document.querySelector(`script[${RAPIDOC_SCRIPT_ATTR}]`)).toBeNull()

    const retry = loader()
    expect(appended).toHaveLength(2)
    expect(children).toEqual([appended[1]])
    appended[1].dispatch('load')
    await expect(retry).resolves.toBeUndefined()
    expect(registry.whenDefined).toHaveBeenCalledWith(RAPIDOC_TAG)
  })
})
