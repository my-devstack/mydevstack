<script setup lang="ts">
import { computed } from 'vue'
import { FolderIcon } from '@heroicons/vue/24/outline'

export interface S3VersionRow {
  Key: string
  VersionId: string
  IsLatest?: boolean
  LastModified?: string
  ETag?: string
  Size?: number
  StorageClass?: string
}

export interface S3DeleteMarkerRow {
  Key: string
  VersionId: string
  IsLatest?: boolean
  LastModified?: string
}

const props = withDefaults(defineProps<{
  versions: S3VersionRow[]
  deleteMarkers: S3DeleteMarkerRow[]
  prefixes?: string[]
  currentPrefix?: string
  bucketName: string
  loading?: boolean
  error?: string | null
  isTruncated?: boolean
  page?: number
  hasPrevious?: boolean
  hasNext?: boolean
}>(), {
  prefixes: () => [],
  currentPrefix: '',
  loading: false,
  error: null,
  isTruncated: false,
  page: 1,
  hasPrevious: false,
  hasNext: false,
})

const emit = defineEmits<{
  'open-folder': [prefix: string]
  'next-page': []
  'previous-page': []
}>()

const folderNames = computed(() => {
  const prefix = props.currentPrefix || ''
  return (props.prefixes || []).map(p => ({
    fullPrefix: p,
    displayName: p.replace(prefix, '').replace(/\/$/, ''),
  }))
})

const isEmpty = computed(() =>
  folderNames.value.length === 0 && props.versions.length === 0 && props.deleteMarkers.length === 0
)

const showPagination = computed(() =>
  props.isTruncated || props.hasPrevious || props.hasNext
)

const canGoPrevious = computed(() => props.hasPrevious && !props.loading)
const canGoNext = computed(() => props.hasNext && !props.loading)

function getRelativeName(key: string): string {
  const prefix = props.currentPrefix || ''
  if (!prefix) return key
  if (key.startsWith(prefix)) return key.slice(prefix.length)
  return key
}

function formatSize(bytes: number | string | undefined): string {
  if (!bytes) return '0 B'
  const num = typeof bytes === 'string' ? parseInt(bytes) : bytes
  if (isNaN(num) || num <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(num) / Math.log(k))
  return parseFloat((num / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function formatDate(dateStr: string | undefined): string {
  if (!dateStr) return 'Unknown'
  try {
    return new Date(dateStr).toLocaleString()
  } catch {
    return dateStr
  }
}

function handleFolderKeydown(event: KeyboardEvent, prefix: string) {
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    emit('open-folder', prefix)
  }
}
</script>

<template>
  <div data-testid="s3-versions-list">
    <!-- Error Banner -->
    <div
      v-if="error"
      data-testid="versions-error"
      role="alert"
      class="mb-4 p-4 bg-red-100 border border-red-400 text-red-700 rounded-lg dark:bg-red-900 dark:border-red-700 dark:text-red-200"
    >
      {{ error }}
    </div>

    <!-- Loading -->
    <div
      v-if="loading"
      data-testid="versions-loading"
      role="status"
      class="overflow-x-auto"
    >
      <table class="w-full">
        <thead>
          <tr class="bg-gray-50 text-gray-600 dark:bg-gray-800 dark:text-gray-300">
            <th class="px-4 py-3 text-left text-sm font-medium">
              Key
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Version ID
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Status
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Size
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Last Modified
            </th>
          </tr>
        </thead>
        <tbody class="bg-white text-gray-700 dark:bg-gray-900 dark:text-gray-300">
          <tr
            v-for="i in 3"
            :key="i"
            class="border-t border-gray-200 dark:border-gray-700"
          >
            <td class="px-4 py-3">
              <div class="h-4 w-40 bg-gray-200 rounded animate-pulse dark:bg-gray-700" />
            </td>
            <td class="px-4 py-3">
              <div class="h-4 w-32 bg-gray-200 rounded animate-pulse dark:bg-gray-700" />
            </td>
            <td class="px-4 py-3">
              <div class="h-4 w-16 bg-gray-200 rounded animate-pulse dark:bg-gray-700" />
            </td>
            <td class="px-4 py-3">
              <div class="h-4 w-16 bg-gray-200 rounded animate-pulse dark:bg-gray-700" />
            </td>
            <td class="px-4 py-3">
              <div class="h-4 w-32 bg-gray-200 rounded animate-pulse dark:bg-gray-700" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Empty State (never shown while error banner active) -->
    <div
      v-else-if="isEmpty && !error"
      data-testid="versions-empty"
      class="text-center py-12"
    >
      <p class="text-lg text-gray-600 dark:text-gray-400">
        No object versions found.
      </p>
    </div>

    <!-- Versions Table -->
    <div
      v-else-if="!error"
      class="overflow-x-auto"
    >
      <table
        data-testid="versions-table"
        class="w-full"
      >
        <thead>
          <tr class="bg-gray-50 text-gray-600 dark:bg-gray-800 dark:text-gray-300">
            <th class="px-4 py-3 text-left text-sm font-medium">
              Key
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Version ID
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Status
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Size
            </th>
            <th class="px-4 py-3 text-left text-sm font-medium">
              Last Modified
            </th>
          </tr>
        </thead>
        <tbody class="bg-white text-gray-700 dark:bg-gray-900 dark:text-gray-300">
          <!-- Folder Rows -->
          <tr
            v-for="folder in folderNames"
            :key="`folder:${folder.fullPrefix}`"
            data-testid="version-folder-row"
            class="border-t border-gray-200 dark:border-gray-700 cursor-pointer hover:bg-light-border dark:hover:bg-dark-border"
            role="button"
            tabindex="0"
            @click="emit('open-folder', folder.fullPrefix)"
            @keydown="handleFolderKeydown($event, folder.fullPrefix)"
          >
            <td class="px-4 py-3 font-mono text-sm">
              <div class="flex items-center gap-2">
                <FolderIcon class="w-5 h-5 text-blue-500" />
                <span class="font-semibold">{{ folder.displayName }}</span>
              </div>
            </td>
            <td class="px-4 py-3">
              -
            </td>
            <td class="px-4 py-3">
              -
            </td>
            <td class="px-4 py-3">
              -
            </td>
            <td class="px-4 py-3">
              -
            </td>
          </tr>

          <!-- Object Version Rows -->
          <tr
            v-for="version in versions"
            :key="`version:${version.Key}:${version.VersionId}`"
            data-testid="version-row"
            class="border-t border-gray-200 dark:border-gray-700"
          >
            <td class="px-4 py-3 font-mono text-sm">
              {{ getRelativeName(version.Key) }}
            </td>
            <td
              data-testid="version-id"
              class="px-4 py-3 font-mono text-xs"
            >
              {{ version.VersionId }}
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-1">
                <span
                  v-if="version.IsLatest"
                  data-testid="badge-latest"
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400"
                >
                  Latest
                </span>
              </div>
            </td>
            <td class="px-4 py-3">
              {{ formatSize(version.Size) }}
            </td>
            <td class="px-4 py-3">
              {{ formatDate(version.LastModified) }}
            </td>
          </tr>

          <!-- Delete Marker Rows -->
          <tr
            v-for="marker in deleteMarkers"
            :key="`marker:${marker.Key}:${marker.VersionId}`"
            data-testid="delete-marker-row"
            class="border-t border-gray-200 dark:border-gray-700 bg-red-50 dark:bg-red-900/20"
          >
            <td class="px-4 py-3 font-mono text-sm">
              {{ getRelativeName(marker.Key) }}
            </td>
            <td
              data-testid="version-id"
              class="px-4 py-3 font-mono text-xs"
            >
              {{ marker.VersionId }}
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-1">
                <span
                  data-testid="badge-delete-marker"
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300"
                >
                  Delete marker
                </span>
                <span
                  v-if="marker.IsLatest"
                  data-testid="badge-latest"
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400"
                >
                  Latest
                </span>
              </div>
            </td>
            <td class="px-4 py-3">
              -
            </td>
            <td class="px-4 py-3">
              {{ formatDate(marker.LastModified) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div
      v-if="showPagination"
      data-testid="versions-pagination"
      class="flex items-center justify-between gap-4 py-4"
    >
      <button
        type="button"
        data-testid="versions-prev-button"
        class="px-3 py-1 rounded border border-light-border text-light-text disabled:opacity-50 dark:border-dark-border dark:text-dark-text"
        :disabled="!canGoPrevious"
        aria-label="Previous versions page"
        title="Previous page"
        @click="emit('previous-page')"
      >
        Previous
      </button>
      <span
        data-testid="versions-page-indicator"
        class="text-sm text-light-muted dark:text-dark-muted"
      >
        Page {{ page }}
      </span>
      <button
        type="button"
        data-testid="versions-next-button"
        class="px-3 py-1 rounded border border-light-border text-light-text disabled:opacity-50 dark:border-dark-border dark:text-dark-text"
        :disabled="!canGoNext"
        aria-label="Next versions page"
        title="Next page"
        @click="emit('next-page')"
      >
        Next
      </button>
    </div>
  </div>
</template>
