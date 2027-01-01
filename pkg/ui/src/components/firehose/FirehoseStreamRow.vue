<script setup lang="ts">
import { computed } from 'vue'
import { TrashIcon } from '@heroicons/vue/24/outline'
import Button from '@/components/common/Button.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useSettingsStore } from '@/stores/settings'
import { formatTimestamp, statusBadgeStatus } from '@/composables/useFirehose'
import type { FirehoseStreamSummary } from '@/composables/useFirehose'

interface Props {
  stream: FirehoseStreamSummary
}

const props = defineProps<Props>()

const emit = defineEmits<{
  view: [stream: FirehoseStreamSummary]
  delete: [stream: FirehoseStreamSummary]
}>()

const settingsStore = useSettingsStore()

const statusLabel = computed(() => props.stream.DeliveryStreamStatus || 'UNKNOWN')
const badgeStatus = computed(() => statusBadgeStatus(statusLabel.value))
const typeLabel = computed(() => props.stream.DeliveryStreamType || '—')
const destinationLabel = computed(() => props.stream.Destination || '—')
const createdLabel = computed(() => formatTimestamp(props.stream.CreateTimestamp))
const deleteTitle = computed(() =>
  settingsStore.readOnly
    ? 'Read-only mode: action not allowed'
    : 'Delete Delivery Stream',
)
</script>

<template>
  <div
    class="grid grid-cols-12 gap-4 px-4 py-3 items-center border rounded-lg"
    :class="settingsStore.darkMode ? 'border-dark-border bg-dark-surface' : 'border-light-border bg-light-surface'"
    data-testid="firehose-stream-row"
  >
    <!-- NAME -->
    <div class="col-span-4 min-w-0">
      <div
        class="font-medium truncate text-light-text dark:text-dark-text"
        data-testid="firehose-stream-name"
      >
        {{ stream.DeliveryStreamName }}
      </div>
      <div
        class="text-xs truncate text-light-muted dark:text-dark-muted"
        data-testid="firehose-stream-arn"
        :title="stream.DeliveryStreamARN || ''"
      >
        {{ stream.DeliveryStreamARN || '—' }}
      </div>
    </div>

    <!-- TYPE -->
    <div class="col-span-2 flex items-center gap-2 min-w-0">
      <span class="text-sm truncate text-light-text dark:text-dark-text">{{ typeLabel }}</span>
      <button
        v-if="stream.Destination"
        type="button"
        class="text-xs font-medium text-primary-600 hover:text-primary-700 hover:underline"
        title="View S3 destination"
        data-testid="firehose-destination-link"
        @click="emit('view', stream)"
      >
        S3
      </button>
    </div>

    <!-- STATUS -->
    <div
      class="col-span-1"
      :title="stream.DescribeError || undefined"
    >
      <StatusBadge
        :status="badgeStatus"
        :label="statusLabel"
        size="sm"
      />
    </div>

    <!-- DESTINATION -->
    <div
      class="col-span-2 text-sm truncate text-light-text dark:text-dark-text"
      data-testid="firehose-stream-destination"
      :title="destinationLabel"
    >
      {{ destinationLabel }}
    </div>

    <!-- CREATED -->
    <div
      class="col-span-2 text-sm text-light-muted dark:text-dark-muted"
      data-testid="firehose-stream-created"
    >
      {{ createdLabel }}
    </div>

    <!-- ACTIONS -->
    <div class="col-span-1 flex items-center justify-end gap-1">
      <Button
        variant="secondary"
        size="sm"
        title="View Delivery Stream"
        @click="emit('view', stream)"
      >
        View
      </Button>
      <button
        type="button"
        class="p-1.5 rounded text-red-500 hover:text-red-700 hover:bg-red-50 dark:hover:bg-red-900/20 disabled:opacity-50 disabled:cursor-not-allowed"
        :title="deleteTitle"
        :disabled="settingsStore.readOnly"
        :aria-disabled="settingsStore.readOnly ? 'true' : undefined"
        data-testid="firehose-delete-button"
        @click="emit('delete', stream)"
      >
        <TrashIcon class="h-4 w-4" />
      </button>
    </div>
  </div>
</template>
