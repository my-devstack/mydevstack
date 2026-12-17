<script setup lang="ts">
import { computed } from 'vue'
import rawOpenApiSpec from '@openapi?raw'
import OpenApiViewer from '@/components/api/OpenApiViewer.vue'
import { parseOpenApiSpec, type OpenApiDocument } from '@/components/api/openapiSpec'
import { useSettingsStore } from '@/stores/settings'

const settingsStore = useSettingsStore()

let spec: OpenApiDocument | null = null
let parseError: string | null = null

try {
  spec = parseOpenApiSpec(rawOpenApiSpec)
} catch (error) {
  parseError = error instanceof Error && error.message
    ? error.message
    : 'Failed to parse OpenAPI specification.'
}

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

    <OpenApiViewer
      :spec="spec"
      :parse-error="parseError"
      :dark="dark"
    />
  </div>
</template>
