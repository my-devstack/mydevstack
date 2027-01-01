<script setup lang="ts">
import { onMounted, watch } from 'vue'
import { FireIcon, ArrowPathIcon, PlusIcon } from '@heroicons/vue/24/outline'
import Button from '@/components/common/Button.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ConfirmModal from '@/components/common/ConfirmModal.vue'
import CodeSnippet from '@/components/common/CodeSnippet.vue'
import { useSettingsStore } from '@/stores/settings'
import { usePagination } from '@/composables/usePagination'
import { useFirehose } from '@/composables/useFirehose'
import type { FirehoseStreamSummary } from '@/composables/useFirehose'
import {
  FirehoseCreateModal,
  FirehoseStreamRow,
  FirehoseStreamDetailModal,
} from '@/components/firehose'

const settingsStore = useSettingsStore()

const {
  // state
  streams,
  isLoading,
  errorMessage,
  showCreateModal,
  showDetailModal,
  showDeleteModal,
  createLoading,
  detailLoading,
  actionLoading,
  selectedName,
  selectedDescription,
  selectedTags,
  detailError,
  streamToDelete,
  lastRecordId,
  // computed
  codeExamples,
  // functions
  loadStreams,
  openDetail,
  closeDetail,
  refreshDetail,
  createStream,
  openDeleteModal,
  confirmDeleteStream,
  updateDestination,
  startEncryption,
  stopEncryption,
  addTags,
  removeTag,
  sendRecord,
  setupReloadWatcher,
} = useFirehose()

const reloadTrigger = setupReloadWatcher()

const {
  currentPage: streamPage,
  itemsPerPage: streamsPerPage,
  totalPages: totalStreamPages,
  paginatedItems: paginatedStreams,
  goToPage,
  perPageOptions,
} = usePagination(streams, { defaultPerPage: 10, perPageOptions: [10, 25, 50, 100] })

onMounted(() => {
  loadStreams()
})

watch(reloadTrigger, () => {
  loadStreams()
})

watch(showDetailModal, (isOpen) => {
  if (!isOpen) closeDetail()
})

function handleView(stream: FirehoseStreamSummary) {
  openDetail(stream)
}

function handleDelete(stream: FirehoseStreamSummary) {
  openDeleteModal(stream)
}

function handleDeleteFromDetail() {
  const summary =
    streams.value.find((s) => s.DeliveryStreamName === selectedName.value) ||
    ({
      DeliveryStreamName: selectedName.value,
      DeliveryStreamARN: selectedDescription.value?.DeliveryStreamARN || '',
      DeliveryStreamStatus: selectedDescription.value?.DeliveryStreamStatus || 'UNKNOWN',
      DeliveryStreamType: selectedDescription.value?.DeliveryStreamType || '',
      Destination: '',
      CreateTimestamp: selectedDescription.value?.CreateTimestamp ?? null,
      DescribeError: '',
    } as FirehoseStreamSummary)
  openDeleteModal(summary)
}
</script>

<template>
  <div class="h-full flex flex-col">
    <!-- Header -->
    <div class="flex-shrink-0 border-b border-light-border dark:border-dark-border bg-light-surface dark:bg-dark-surface px-6 py-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-4">
          <FireIcon class="h-6 w-6 text-light-text dark:text-dark-text" />
          <h1 class="text-xl font-semibold text-light-text dark:text-dark-text">
            Firehose
          </h1>
          <span
            class="text-sm text-light-muted dark:text-dark-muted"
            data-testid="firehose-count"
          >
            {{ streams.length }} delivery stream{{ streams.length !== 1 ? 's' : '' }}
          </span>
        </div>
        <div class="flex items-center gap-2">
          <Button
            variant="secondary"
            size="sm"
            title="Refresh"
            :loading="isLoading"
            @click="loadStreams"
          >
            <ArrowPathIcon class="h-4 w-4" />
          </Button>
          <Button
            mutating
            size="sm"
            @click="showCreateModal = true"
          >
            <PlusIcon class="h-4 w-4 mr-1" />
            Create Delivery Stream
          </Button>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="flex-1 overflow-y-auto p-4">
      <!-- Error banner -->
      <div
        v-if="errorMessage"
        class="mb-4 flex items-center justify-between gap-4 p-3 rounded-lg bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 text-sm text-red-700 dark:text-red-400"
        role="alert"
      >
        <span>{{ errorMessage }}</span>
        <Button
          variant="secondary"
          size="sm"
          @click="loadStreams"
        >
          Retry
        </Button>
      </div>

      <!-- Loading skeleton -->
      <div
        v-if="isLoading && streams.length === 0"
        class="space-y-3"
        data-testid="firehose-loading"
      >
        <div
          v-for="n in 3"
          :key="n"
          class="h-16 rounded-lg animate-pulse bg-light-bg dark:bg-dark-bg"
        />
      </div>

      <!-- Empty state -->
      <EmptyState
        v-else-if="!isLoading && !errorMessage && streams.length === 0"
        icon="folder"
        title="No delivery streams"
        description="Create your first Firehose delivery stream to start delivering records to S3."
        action-label="Create Delivery Stream"
        @action="showCreateModal = true"
      />

      <template v-else-if="streams.length > 0">
        <!-- Column headers -->
        <div
          class="grid grid-cols-12 gap-4 px-4 pb-2 text-xs font-semibold uppercase tracking-wider border-b text-light-muted dark:text-dark-muted border-light-border dark:border-dark-border"
        >
          <div class="col-span-4">
            Name
          </div>
          <div class="col-span-2">
            Type
          </div>
          <div class="col-span-1">
            Status
          </div>
          <div class="col-span-2">
            Destination
          </div>
          <div class="col-span-2">
            Created
          </div>
          <div class="col-span-1 text-right">
            Actions
          </div>
        </div>

        <!-- Rows -->
        <div class="space-y-2 mt-2">
          <FirehoseStreamRow
            v-for="stream in paginatedStreams"
            :key="stream.DeliveryStreamName"
            :stream="stream"
            @view="handleView"
            @delete="handleDelete"
          />
        </div>

        <!-- Pagination -->
        <div class="flex flex-wrap items-center justify-between gap-4 py-4">
          <div class="flex items-center gap-2">
            <span class="text-sm text-light-muted dark:text-dark-muted">Show:</span>
            <select
              v-model="streamsPerPage"
              class="text-sm border rounded px-2 py-1"
              :class="settingsStore.darkMode ? 'bg-dark-surface border-dark-border text-dark-text' : 'bg-white border-light-border text-light-text'"
            >
              <option
                v-for="opt in perPageOptions"
                :key="opt"
                :value="opt"
              >
                {{ opt }}
              </option>
            </select>
            <span class="text-sm text-light-muted dark:text-dark-muted">per page</span>
          </div>

          <div
            v-if="totalStreamPages > 1"
            class="flex items-center gap-2"
          >
            <button
              class="px-3 py-1 rounded border disabled:opacity-50"
              :class="settingsStore.darkMode ? 'border-dark-border text-dark-text' : 'border-light-border text-light-text'"
              :disabled="streamPage === 1"
              @click="goToPage(streamPage - 1)"
            >
              Previous
            </button>
            <span
              class="text-sm"
              :class="settingsStore.darkMode ? 'text-dark-muted' : 'text-light-muted'"
            >
              Page {{ streamPage }} of {{ totalStreamPages }}
            </span>
            <button
              class="px-3 py-1 rounded border disabled:opacity-50"
              :class="settingsStore.darkMode ? 'border-dark-border text-dark-text' : 'border-light-border text-light-text'"
              :disabled="streamPage === totalStreamPages"
              @click="goToPage(streamPage + 1)"
            >
              Next
            </button>
          </div>
        </div>
      </template>
    </div>

    <!-- Modals -->
    <FirehoseCreateModal
      :open="showCreateModal"
      :is-loading="createLoading"
      @update:open="showCreateModal = $event"
      @create="createStream"
    />

    <FirehoseStreamDetailModal
      :open="showDetailModal"
      :stream-name="selectedName"
      :description="selectedDescription"
      :tags="selectedTags"
      :loading="detailLoading"
      :action-loading="actionLoading"
      :error="detailError"
      :last-record-id="lastRecordId"
      @update:open="showDetailModal = $event"
      @refresh="refreshDetail"
      @update-destination="updateDestination"
      @start-encryption="startEncryption()"
      @stop-encryption="stopEncryption()"
      @add-tags="addTags"
      @remove-tag="removeTag"
      @send-record="sendRecord"
      @delete="handleDeleteFromDetail"
    />

    <ConfirmModal
      v-model:open="showDeleteModal"
      title="Delete Delivery Stream"
      :message="`Are you sure you want to delete stream ${streamToDelete?.DeliveryStreamName}? This action cannot be undone.`"
      confirm-text="Delete"
      @confirm="confirmDeleteStream"
    />

    <!-- Usage Examples -->
    <div class="mt-8 px-4 pb-4">
      <CodeSnippet
        title="Usage Examples"
        :snippets="codeExamples"
        default-tab="aws-cli"
        :disable-highlight="true"
      />
    </div>
  </div>
</template>
