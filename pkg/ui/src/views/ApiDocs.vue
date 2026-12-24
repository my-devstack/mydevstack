<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import OpenApiViewer from '@/components/api/OpenApiViewer.vue'
import { type OpenApiDocument } from '@/components/api/openapiSpec'
import type { OpenApiServiceManifestEntry } from '@/components/api/openapiSplit'
import { getOpenApiServiceManifest, loadOpenApiService } from '@/components/api/openapiServices'
import { useSettingsStore } from '@/stores/settings'

const settingsStore = useSettingsStore()

const services = ref<OpenApiServiceManifestEntry[]>([])
const selectedServiceId = ref('')
const spec = ref<OpenApiDocument | null>(null)
const parseError = ref<string | null>(null)
const loading = ref(true)
const errorMessage = ref('')

let requestToken = 0

function errorText(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback
}

async function loadService(id: string): Promise<void> {
  const token = ++requestToken
  loading.value = true
  errorMessage.value = ''
  parseError.value = null

  try {
    const loaded = await loadOpenApiService(id)
    if (token !== requestToken) return
    spec.value = loaded
    loading.value = false
  } catch (error) {
    if (token !== requestToken) return
    spec.value = null
    loading.value = false
    errorMessage.value = errorText(error, `Failed to load API reference for "${id}".`)
  }
}

async function initialize(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  parseError.value = null

  try {
    const manifest = getOpenApiServiceManifest()
    if (!Array.isArray(manifest) || manifest.length === 0) {
      loading.value = false
      errorMessage.value = 'No API services are available.'
      return
    }
    services.value = manifest
    selectedServiceId.value = manifest[0].id
    await loadService(manifest[0].id)
  } catch (error) {
    loading.value = false
    errorMessage.value = errorText(error, 'Failed to load the API service manifest.')
  }
}

function handleServiceChange(event: Event): void {
  const target = event.target
  const id = target instanceof HTMLSelectElement ? target.value : selectedServiceId.value
  selectedServiceId.value = id
  if (!id) return
  void loadService(id)
}

onMounted(() => {
  void initialize()
})

onBeforeUnmount(() => {
  requestToken += 1
})

const dark = computed(() => settingsStore.darkMode)
</script>

<template>
  <div
    class="space-y-4"
    data-testid="api-docs-view"
  >
    <header>
      <h1
        class="text-2xl font-bold"
        :class="dark ? 'text-dark-text' : 'text-light-text'"
      >
        API Docs
      </h1>
    </header>

    <div
      v-if="services.length > 0"
      class="flex flex-wrap items-center gap-2"
    >
      <label
        for="api-docs-service-select"
        class="text-sm font-medium"
        :class="dark ? 'text-dark-text' : 'text-light-text'"
      >
        Service
      </label>
      <select
        id="api-docs-service-select"
        :value="selectedServiceId"
        class="rounded-md border px-3 py-1.5 text-sm"
        :class="dark
          ? 'border-dark-border bg-dark-surface text-dark-text'
          : 'border-light-border bg-white text-light-text'"
        data-testid="api-docs-service-select"
        @change="handleServiceChange"
      >
        <option
          v-for="service in services"
          :key="service.id"
          :value="service.id"
        >
          {{ service.name }}
        </option>
      </select>
    </div>

    <div
      v-if="loading"
      class="flex items-center gap-3 rounded-lg border px-4 py-8 text-sm"
      :class="dark
        ? 'border-dark-border text-dark-text'
        : 'border-light-border text-light-text'"
      data-testid="api-docs-loading"
      role="status"
    >
      <span
        class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"
        aria-hidden="true"
      />
      <span>Loading API reference…</span>
    </div>

    <div
      v-else-if="errorMessage"
      class="rounded-lg border px-4 py-6"
      :class="dark
        ? 'border-dark-border text-dark-text'
        : 'border-light-border text-light-text'"
      data-testid="api-docs-error"
      role="alert"
    >
      <p class="font-medium">
        Unable to load API reference
      </p>
      <p
        class="mt-1 text-sm opacity-80"
        data-testid="api-docs-error-message"
      >
        {{ errorMessage }}
      </p>
    </div>

    <OpenApiViewer
      v-else
      :spec="spec"
      :parse-error="parseError"
      :dark="dark"
    />
  </div>
</template>
