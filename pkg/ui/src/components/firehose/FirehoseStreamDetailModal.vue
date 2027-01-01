<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/common/Modal.vue'
import Button from '@/components/common/Button.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import FirehoseDestinationSection from './FirehoseDestinationSection.vue'
import { useSettingsStore } from '@/stores/settings'
import { formatTimestamp, statusBadgeStatus } from '@/composables/useFirehose'
import type { FirehoseDestinationForm } from '@/composables/useFirehose'
import type {
  FirehoseDeliveryStreamDescription,
  FirehoseTag,
} from '@/api/services/firehose'

interface Props {
  open: boolean
  streamName: string
  description: FirehoseDeliveryStreamDescription | null
  tags: FirehoseTag[]
  loading?: boolean
  actionLoading?: boolean
  error?: string
  lastRecordId?: string
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  actionLoading: false,
  error: '',
  lastRecordId: '',
})

const emit = defineEmits<{
  'update:open': [value: boolean]
  refresh: []
  'update-destination': [payload: FirehoseDestinationForm]
  'start-encryption': []
  'stop-encryption': []
  'add-tags': [tags: FirehoseTag[]]
  'remove-tag': [key: string]
  'send-record': [data: string]
  delete: []
}>()

const settingsStore = useSettingsStore()

const tagKey = ref('')
const tagValue = ref('')

const defaultRecord = '{\n  "message": "hello firehose"\n}'
const recordData = ref(defaultRecord)

const title = computed(() =>
  props.streamName ? `Delivery stream: ${props.streamName}` : 'Delivery stream',
)

// Reseed local inputs whenever the modal opens for a stream.
watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      tagKey.value = ''
      tagValue.value = ''
      recordData.value = defaultRecord
    }
  },
  { immediate: true },
)

const status = computed(() => props.description?.DeliveryStreamStatus || '')
const statusBadge = computed(() => statusBadgeStatus(status.value))

const destination = computed(
  () => props.description?.Destinations?.[0]?.ExtendedS3DestinationDescription ?? null,
)

const encryptionStatus = computed(
  () => props.description?.DeliveryStreamEncryptionConfiguration?.Status || 'DISABLED',
)
const encryptionEnabled = computed(() => encryptionStatus.value === 'ENABLED')

const canAddTag = computed(
  () => tagKey.value.trim().length > 0 && !settingsStore.readOnly,
)

function addTag() {
  if (!canAddTag.value) return
  emit('add-tags', [{ Key: tagKey.value.trim(), Value: tagValue.value }])
  tagKey.value = ''
  tagValue.value = ''
}

function sendRecord() {
  emit('send-record', recordData.value)
}
</script>

<template>
  <Modal
    :open="open"
    :title="title"
    size="lg"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-5">
      <!-- Top status row -->
      <div
        v-if="streamName"
        class="flex items-center gap-3"
      >
        <StatusBadge
          :status="statusBadge"
          :label="status || 'UNKNOWN'"
        />
        <span
          v-if="loading"
          class="text-xs text-light-muted dark:text-dark-muted"
        >
          Loading…
        </span>
      </div>

      <div
        v-if="error"
        class="p-3 rounded-lg text-sm bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-400"
        role="alert"
      >
        {{ error }}
      </div>

      <!-- Overview -->
      <section
        v-if="description"
        class="border rounded-lg p-4 border-light-border dark:border-dark-border"
      >
        <h3 class="text-sm font-semibold mb-3 text-light-text dark:text-dark-text">
          Overview
        </h3>
        <dl class="grid grid-cols-2 gap-y-2 text-sm">
          <dt class="text-light-muted dark:text-dark-muted">
            ARN
          </dt>
          <dd
            class="text-light-text dark:text-dark-text break-all"
            data-testid="firehose-detail-arn"
          >
            {{ description.DeliveryStreamARN || '—' }}
          </dd>
          <dt class="text-light-muted dark:text-dark-muted">
            Type
          </dt>
          <dd
            class="text-light-text dark:text-dark-text"
            data-testid="firehose-detail-type"
          >
            {{ description.DeliveryStreamType || '—' }}
          </dd>
          <dt class="text-light-muted dark:text-dark-muted">
            Created
          </dt>
          <dd
            class="text-light-text dark:text-dark-text"
            data-testid="firehose-detail-created"
          >
            {{ formatTimestamp(description.CreateTimestamp) }}
          </dd>
          <dt class="text-light-muted dark:text-dark-muted">
            Status
          </dt>
          <dd
            class="text-light-text dark:text-dark-text"
            data-testid="firehose-detail-status"
          >
            {{ status || '—' }}
          </dd>
        </dl>
      </section>

      <!-- Destination -->
      <FirehoseDestinationSection
        :destination="destination"
        :loading="actionLoading"
        @update="emit('update-destination', $event)"
      />

      <!-- Encryption -->
      <section class="border rounded-lg p-4 border-light-border dark:border-dark-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <h3 class="text-sm font-semibold text-light-text dark:text-dark-text">
              Encryption
            </h3>
            <StatusBadge
              :status="encryptionEnabled ? 'active' : 'inactive'"
              :label="encryptionStatus"
            />
          </div>
          <Button
            v-if="!encryptionEnabled"
            variant="secondary"
            size="sm"
            mutating
            :loading="actionLoading"
            @click="emit('start-encryption')"
          >
            Start encryption
          </Button>
          <Button
            v-else
            variant="secondary"
            size="sm"
            mutating
            :loading="actionLoading"
            @click="emit('stop-encryption')"
          >
            Stop encryption
          </Button>
        </div>
      </section>

      <!-- Tags -->
      <section class="border rounded-lg p-4 border-light-border dark:border-dark-border">
        <h3 class="text-sm font-semibold mb-3 text-light-text dark:text-dark-text">
          Tags
        </h3>
        <div
          v-if="tags.length === 0"
          class="text-xs text-light-muted dark:text-dark-muted mb-3"
        >
          No tags
        </div>
        <div class="flex flex-wrap gap-2 mb-3">
          <span
            v-for="tag in tags"
            :key="tag.Key"
            class="inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs bg-light-bg dark:bg-dark-bg text-light-text dark:text-dark-text border border-light-border dark:border-dark-border"
            data-testid="firehose-tag-chip"
          >
            {{ tag.Key }}={{ tag.Value }}
            <button
              type="button"
              class="text-red-500 hover:text-red-700 disabled:opacity-50"
              :title="`Remove tag ${tag.Key}`"
              :disabled="settingsStore.readOnly"
              @click="emit('remove-tag', tag.Key)"
            >
              ✕
            </button>
          </span>
        </div>
        <div class="flex items-center gap-2">
          <input
            v-model="tagKey"
            type="text"
            placeholder="Key"
            aria-label="New tag key"
            class="flex-1 rounded-md border px-2 py-1.5 text-sm"
            :class="settingsStore.darkMode ? 'bg-dark-surface border-dark-border text-dark-text' : 'bg-white border-light-border text-light-text'"
          >
          <input
            v-model="tagValue"
            type="text"
            placeholder="Value"
            aria-label="New tag value"
            class="flex-1 rounded-md border px-2 py-1.5 text-sm"
            :class="settingsStore.darkMode ? 'bg-dark-surface border-dark-border text-dark-text' : 'bg-white border-light-border text-light-text'"
          >
          <Button
            variant="secondary"
            size="sm"
            mutating
            :loading="actionLoading"
            :disabled="!canAddTag"
            @click="addTag"
          >
            Add tag
          </Button>
        </div>
      </section>

      <!-- Send test record -->
      <section class="border rounded-lg p-4 border-light-border dark:border-dark-border">
        <h3 class="text-sm font-semibold mb-3 text-light-text dark:text-dark-text">
          Send test record
        </h3>
        <label
          for="firehose-record-data"
          class="block text-sm font-medium mb-1.5 text-light-text dark:text-dark-text"
        >
          Record data (JSON)
        </label>
        <textarea
          id="firehose-record-data"
          v-model="recordData"
          rows="4"
          class="w-full rounded-md border px-3 py-2 text-sm font-mono"
          :class="settingsStore.darkMode ? 'bg-dark-surface border-dark-border text-dark-text' : 'bg-white border-light-border text-light-text'"
        />
        <div class="flex items-center justify-between mt-3">
          <span
            v-if="lastRecordId"
            class="text-xs text-emerald-600 dark:text-emerald-400"
            data-testid="firehose-record-id"
          >
            RecordId: {{ lastRecordId }}
          </span>
          <span v-else />
          <Button
            mutating
            size="sm"
            :loading="actionLoading"
            @click="sendRecord"
          >
            Send record
          </Button>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="flex justify-between w-full">
        <Button
          variant="danger"
          size="sm"
          mutating
          @click="emit('delete')"
        >
          Delete stream
        </Button>
        <Button
          variant="secondary"
          size="sm"
          @click="emit('update:open', false)"
        >
          Close
        </Button>
      </div>
    </template>
  </Modal>
</template>
