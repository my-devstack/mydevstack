<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { OpenApiDocument } from './openapiSpec'
import { loadRapidoc as defaultLoadRapidoc, type RapidocLoader } from './rapidocLoader'

type ViewerState = 'loading' | 'ready' | 'error'

const LIGHT_THEME = '#2563eb'
const DARK_THEME = '#93c5fd'

const props = withDefaults(defineProps<{
  spec?: OpenApiDocument | null
  parseError?: string | null
  dark?: boolean
  loadRapidoc?: RapidocLoader
}>(), {
  spec: null,
  parseError: null,
  dark: false,
  loadRapidoc: undefined,
})

const containerRef = ref<HTMLElement | null>(null)
const state = ref<ViewerState>('loading')
const errorMessage = ref('')

let renderToken = 0
let currentSpecUrl: string | null = null
let currentElement: HTMLElement | null = null

function revokeCurrentSpecUrl() {
  if (currentSpecUrl && typeof URL !== 'undefined' && typeof URL.revokeObjectURL === 'function') {
    try {
      URL.revokeObjectURL(currentSpecUrl)
    } catch {
      // Ignore revoke failures (URL may already be released).
    }
  }
  currentSpecUrl = null
}

function disposeViewer() {
  currentElement = null
  if (containerRef.value) {
    containerRef.value.replaceChildren()
  }
  revokeCurrentSpecUrl()
}

function createSpecUrl(spec: OpenApiDocument): string {
  const blob = new Blob([JSON.stringify(spec)], { type: 'application/json' })
  return URL.createObjectURL(blob)
}

function applyThemeAttributes(element: HTMLElement) {
  element.setAttribute('color-scheme', props.dark ? 'dark' : 'light')
  element.setAttribute('theme', props.dark ? DARK_THEME : LIGHT_THEME)
}

function createRapidocElement(specUrl: string): HTMLElement {
  const element = document.createElement('rapi-doc')
  element.setAttribute('data-testid', 'openapi-viewer-rapidoc')
  element.setAttribute('spec-url', specUrl)
  element.setAttribute('show-header', 'false')
  element.setAttribute('allow-spec-url-load', 'false')
  element.setAttribute('allow-spec-file-load', 'false')
  element.setAttribute('allow-spec-file-download', 'false')
  element.setAttribute('allow-try', 'false')
  element.setAttribute('mcp', 'false')
  element.setAttribute('update-route', 'false')
  element.setAttribute('render-style', 'focused')
  element.setAttribute('show-components', 'true')
  element.setAttribute('sort-tags', 'false')
  applyThemeAttributes(element)
  return element
}

function findAnchor(event: MouseEvent): HTMLAnchorElement | null {
  const path = typeof event.composedPath === 'function' ? event.composedPath() : []
  for (const node of path) {
    if (typeof HTMLAnchorElement !== 'undefined' && node instanceof HTMLAnchorElement) {
      return node
    }
  }
  const target = event.target
  if (typeof Element !== 'undefined' && target instanceof Element) {
    return target.closest('a')
  }
  if (typeof Node !== 'undefined' && target instanceof Node) {
    return target.parentElement?.closest('a') ?? null
  }
  return null
}

function eventInsideViewer(event: MouseEvent, viewer: HTMLElement): boolean {
  const path = typeof event.composedPath === 'function' ? event.composedPath() : []
  if (path.includes(viewer)) return true
  const target = event.target
  if (typeof Node !== 'undefined' && target instanceof Node) {
    return viewer.contains(target)
  }
  return false
}

function handleDocumentClick(event: MouseEvent) {
  const viewer = containerRef.value
  if (!viewer) return
  if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
    return
  }
  if (!eventInsideViewer(event, viewer)) return

  const anchor = findAnchor(event)
  if (!anchor) return
  if (anchor.target === '_blank' || anchor.hasAttribute('download')) return

  const rawHref = anchor.getAttribute('href')
  if (!rawHref) return

  let url: URL
  try {
    url = new URL(rawHref, window.location.href)
  } catch {
    return
  }
  if (url.origin !== window.location.origin) return

  // RapiDoc uses in-viewer anchors/navigation; block the browser's default
  // URL navigation so the app hash route (/#/api-docs) is never clobbered,
  // while letting RapiDoc's own shadow-DOM click handlers still run.
  event.preventDefault()
}

async function initializeViewer() {
  const token = ++renderToken
  disposeViewer()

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
    const loader = props.loadRapidoc ?? defaultLoadRapidoc
    await loader()

    if (token !== renderToken) return

    const container = containerRef.value
    if (!container) {
      throw new Error('Viewer container is unavailable.')
    }

    const specUrl = createSpecUrl(props.spec)
    if (token !== renderToken) {
      URL.revokeObjectURL(specUrl)
      return
    }

    const element = createRapidocElement(specUrl)
    currentSpecUrl = specUrl
    currentElement = element
    container.replaceChildren(element)
    state.value = 'ready'
  } catch (error) {
    if (token !== renderToken) return
    state.value = 'error'
    errorMessage.value = error instanceof Error && error.message
      ? error.message
      : 'Failed to initialize the RapiDoc API viewer.'
  }
}

function updateTheme() {
  if (currentElement) {
    applyThemeAttributes(currentElement)
  }
}

onMounted(() => {
  // Capture at document level so link navigation inside RapiDoc's shadow DOM
  // cannot change window.location before we guard it.
  document.addEventListener('click', handleDocumentClick, true)
  void initializeViewer()
})

watch(
  () => [props.spec, props.parseError],
  () => {
    void initializeViewer()
  }
)

watch(
  () => props.dark,
  () => {
    updateTheme()
  }
)

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick, true)
  renderToken += 1
  disposeViewer()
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
      class="openapi-viewer__rapidoc"
      data-testid="openapi-viewer-content"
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
}

.openapi-viewer--dark {
  --bg-color: #1f2937;
  --text-color-primary: #f9fafb;
}

.openapi-viewer__rapidoc {
  min-height: 200px;
}

.openapi-viewer__rapidoc :deep(rapi-doc) {
  display: block;
  width: 100%;
  height: calc(100vh - 190px);
  min-height: 480px;
}
</style>
