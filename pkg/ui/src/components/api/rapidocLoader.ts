import rapidocUrl from 'rapidoc?url'

export const RAPIDOC_TAG = 'rapi-doc'
export const RAPIDOC_SCRIPT_ATTR = 'data-rapidoc-loader'
export const RAPIDOC_ASSET_URL = rapidocUrl

export interface RapidocLoaderEnvironment {
  assetUrl?: string
  document?: Document
  customElements?: CustomElementRegistry
}

export type RapidocLoader = () => Promise<void>

/**
 * Build a lazy RapiDoc loader. The RapiDoc bundle is a static module asset
 * (not a JS chunk) and is only requested from the network when this loader
 * runs, i.e. when the API viewer mounts.
 */
export function createRapidocLoader(environment: RapidocLoaderEnvironment = {}): RapidocLoader {
  const hasDom = typeof document !== 'undefined' && typeof customElements !== 'undefined'
  const env = {
    assetUrl: environment.assetUrl ?? RAPIDOC_ASSET_URL,
    document: 'document' in environment
      ? environment.document
      : (hasDom ? document : undefined),
    customElements: 'customElements' in environment
      ? environment.customElements
      : (hasDom ? customElements : undefined),
  }

  let loadPromise: Promise<void> | null = null

  return function loadRapidoc(): Promise<void> {
    if (!env.document || !env.customElements) {
      return Promise.reject(new Error('RapiDoc custom elements are unavailable in this environment.'))
    }

    const registry = env.customElements
    if (registry.get(RAPIDOC_TAG)) {
      return Promise.resolve()
    }

    if (loadPromise) {
      return loadPromise
    }

    const existing = env.document.querySelector<HTMLScriptElement>(`script[${RAPIDOC_SCRIPT_ATTR}]`)
    if (existing) {
      loadPromise = registry.whenDefined(RAPIDOC_TAG).then(() => undefined).catch((error) => {
        loadPromise = null
        throw error
      })
      return loadPromise
    }

    loadPromise = new Promise<void>((resolve, reject) => {
      const script = env.document!.createElement('script')
      script.setAttribute(RAPIDOC_SCRIPT_ATTR, 'true')
      script.setAttribute('type', 'module')
      script.setAttribute('src', env.assetUrl!)

      script.addEventListener('load', () => {
        registry.whenDefined(RAPIDOC_TAG).then(() => resolve(), reject)
      }, { once: true })

      script.addEventListener('error', () => {
        script.remove()
        reject(new Error('Failed to load the RapiDoc viewer asset.'))
      }, { once: true })

      env.document!.head.appendChild(script)
    }).catch((error) => {
      loadPromise = null
      throw error
    })

    return loadPromise
  }
}

export const loadRapidoc: RapidocLoader = createRapidocLoader()
