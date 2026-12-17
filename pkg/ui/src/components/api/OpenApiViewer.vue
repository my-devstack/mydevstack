<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { OpenApiDocument } from './openapiSpec'

interface RedocRenderHandle {
  unmount?: () => void
}

interface RedocInitOptions {
  hideDownloadButtons?: boolean
  disableTelemetry?: boolean
  router?: 'hash' | 'history'
  [key: string]: unknown
}

type RedocInit = (
  spec: unknown,
  options?: RedocInitOptions,
  element?: HTMLElement
) => RedocRenderHandle | void

interface RedocModuleLike {
  init?: RedocInit
  default?: {
    init?: RedocInit
  }
}

type ViewerState = 'loading' | 'ready' | 'error'

const props = withDefaults(defineProps<{
  spec?: OpenApiDocument | null
  parseError?: string | null
  dark?: boolean
  loadRedoc?: () => Promise<RedocModuleLike>
}>(), {
  spec: null,
  parseError: null,
  dark: false,
  loadRedoc: undefined,
})

const containerRef = ref<HTMLElement | null>(null)
const state = ref<ViewerState>('loading')
const errorMessage = ref('')

let renderToken = 0
let redocHandle: RedocRenderHandle | null = null
let restoreImageSrcGuard: (() => void) | null = null

const REDOC_OPTIONS: RedocInitOptions = {
  hideDownloadButtons: true,
  disableTelemetry: true,
  // Redoc's default hash router treats our app route "#/api-docs" as a Redoc path and renders 404.
  // History routing starts from the page pathname ("/") and avoids reading the app hash.
  router: 'history',
}

const REDOC_CDN_LOGO_MARKER = 'cdn.redoc.ly'
// 1x1 transparent GIF used so Redoc's attribution <img> never reaches the CDN.
const BLANK_IMAGE_DATA_URI = 'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7'

function sanitizeImageSource(value: unknown): string | null {
  if (typeof value === 'string' && value.includes(REDOC_CDN_LOGO_MARKER)) {
    return BLANK_IMAGE_DATA_URI
  }
  return null
}

function installImageSrcGuard() {
  if (restoreImageSrcGuard || typeof HTMLImageElement === 'undefined' || typeof Element === 'undefined') {
    return
  }

  const restoreFns: Array<() => void> = []
  const imageProto = HTMLImageElement.prototype
  const srcDescriptor = Object.getOwnPropertyDescriptor(imageProto, 'src')

  if (srcDescriptor?.set && srcDescriptor.configurable !== false) {
    try {
      Object.defineProperty(imageProto, 'src', {
        ...srcDescriptor,
        set(this: HTMLImageElement, value: string) {
          const replacement = sanitizeImageSource(value)
          srcDescriptor.set?.call(this, replacement ?? value)
        },
      })
      restoreFns.push(() => {
        try {
          Object.defineProperty(imageProto, 'src', srcDescriptor)
        } catch {
          // Ignore restoration failures (environment may have replaced the property).
        }
      })
    } catch {
      // Fall back to setAttribute interception below.
    }
  }

  const originalSetAttribute = Element.prototype.setAttribute
  try {
    Element.prototype.setAttribute = function (this: Element, name: string, value: string) {
      const replacement = name?.toLowerCase() === 'src' && this instanceof HTMLImageElement
        ? sanitizeImageSource(value)
        : null
      return originalSetAttribute.call(this, name, replacement ?? value)
    }
    restoreFns.push(() => {
      Element.prototype.setAttribute = originalSetAttribute
    })
  } catch {
    // Keep whatever guards were installed.
  }

  if (restoreFns.length === 0) return
  restoreImageSrcGuard = () => {
    for (const restore of restoreFns) restore()
    restoreImageSrcGuard = null
  }
}

function disposeRedoc() {
  if (redocHandle?.unmount) {
    try {
      redocHandle.unmount()
    } catch {
      // Redoc already unmounted or DOM detached; continue clearing the container.
    }
  }
  redocHandle = null
  if (containerRef.value) {
    containerRef.value.replaceChildren()
  }
}

function navigateRedocWithoutLeavingApp(url: URL) {
  const appUrl = window.location.href
  const appHash = window.location.hash
  const state = window.history.state
  // Keep the app hash in the temporary URL so Vue Router's global popstate listener
  // still resolves the same /api-docs route while Redoc reads the target pathname.
  const redocLocation = `${url.pathname}${url.search}${appHash || url.hash}`

  try {
    window.history.replaceState(state, '', redocLocation)
    window.dispatchEvent(new PopStateEvent('popstate', { state }))
  } catch {
    // If synthetic navigation fails, leave the app URL untouched.
  } finally {
    try {
      window.history.replaceState(state, '', appUrl)
    } catch {
      // Ignore restoration failures.
    }
  }
}

function handleViewerClick(event: MouseEvent) {
  if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
    return
  }

  const target = event.target as Element | null
  const anchor = target?.closest?.('a')
  if (!anchor) return
  if (anchor.target === '_blank' || anchor.hasAttribute('download')) return

  const rawHref = anchor.getAttribute('href')
  if (!rawHref || rawHref.startsWith('#')) return

  let url: URL
  try {
    url = new URL(rawHref, window.location.href)
  } catch {
    return
  }
  if (url.origin !== window.location.origin) return

  event.preventDefault()
  event.stopImmediatePropagation()
  navigateRedocWithoutLeavingApp(url)
}

function resolveInit(module: RedocModuleLike | undefined): RedocInit | null {
  if (typeof module?.init === 'function') return module.init
  if (typeof module?.default?.init === 'function') return module.default.init
  return null
}

async function initializeViewer() {
  const token = ++renderToken
  disposeRedoc()

  if (props.parseError) {
    state.value = 'error'
    errorMessage.value = props.parseError
    return
  }

  if (!props.spec || typeof props.spec !== 'object') {
    state.value = 'error'
    errorMessage.value = 'OpenAPI specification is missing or invalid.'
    return
  }

  state.value = 'loading'
  errorMessage.value = ''

  try {
    const module = props.loadRedoc
      ? await props.loadRedoc()
      : await import('redoc/bundles/redoc.standalone.js')

    if (token !== renderToken) return

    const init = resolveInit(module)
    if (!init) {
      throw new Error('Redoc renderer is unavailable.')
    }

    const element = containerRef.value
    if (!element) {
      throw new Error('Viewer container is unavailable.')
    }

    installImageSrcGuard()
    const handle = init(props.spec, { ...REDOC_OPTIONS }, element) || null
    if (token !== renderToken) {
      handle?.unmount?.()
      return
    }

    redocHandle = handle
    state.value = 'ready'
  } catch (error) {
    if (token !== renderToken) return
    state.value = 'error'
    errorMessage.value = error instanceof Error && error.message
      ? error.message
      : 'Failed to initialize the Redoc API viewer.'
  }
}

onMounted(() => {
  void initializeViewer()
})

watch(
  () => [props.spec, props.parseError],
  () => {
    void initializeViewer()
  }
)

onBeforeUnmount(() => {
  renderToken += 1
  disposeRedoc()
  restoreImageSrcGuard?.()
  restoreImageSrcGuard = null
})
</script>

<template>
  <section
    class="openapi-viewer rounded-lg border overflow-hidden"
    :class="dark
      ? 'openapi-viewer--dark border-dark-border'
      : 'openapi-viewer--light border-light-border'"
    data-testid="openapi-viewer"
    :data-state="state"
    :data-theme="dark ? 'dark' : 'light'"
  >
    <div
      v-if="state === 'loading'"
      class="flex items-center gap-3 px-4 py-8 text-sm"
      data-testid="openapi-viewer-loading"
      role="status"
    >
      <span
        class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"
        aria-hidden="true"
      />
      <span>Loading API reference…</span>
    </div>

    <div
      v-else-if="state === 'error'"
      class="px-4 py-6"
      data-testid="openapi-viewer-error"
      role="alert"
    >
      <p class="font-medium">
        Unable to load API reference
      </p>
      <p
        class="mt-1 text-sm opacity-80"
        data-testid="openapi-viewer-error-message"
      >
        {{ errorMessage }}
      </p>
    </div>

    <div
      ref="containerRef"
      class="openapi-viewer__redoc"
      data-testid="openapi-viewer-content"
      @click.capture="handleViewerClick"
    />
  </section>
</template>

<style scoped>
.openapi-viewer {
  min-height: 240px;
  background-color: var(--bg-color);
  color: var(--text-color-primary);
}

.openapi-viewer--light {
  --bg-color: #ffffff;
  --text-color-primary: #111827;
  --text-color-secondary: #4b5563;
  --text-color-description: #4b5563;
  --border-color-primary: #e5e7eb;
  --border-color-secondary: #e5e7eb;
  --color-primary-base: #2563eb;
}

.openapi-viewer--dark {
  --bg-color: #1f2937;
  --text-color-primary: #f9fafb;
  --text-color-secondary: #d1d5db;
  --text-color-description: #d1d5db;
  --border-color-primary: #374151;
  --border-color-secondary: #374151;
  --color-primary-base: #93c5fd;
}

.openapi-viewer__redoc {
  min-height: 200px;
}

/* Hide Redoc's attribution footer (its img src is also sanitized away from CDN above). */
.openapi-viewer__redoc :deep(a[href="https://redocly.com/redoc/"]),
.openapi-viewer__redoc :deep(img[alt="redocly logo"]) {
  display: none !important;
}
</style>
