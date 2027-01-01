<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/common/Modal.vue'
import Button from '@/components/common/Button.vue'
import FormInput from '@/components/common/FormInput.vue'
import FormSelect from '@/components/common/FormSelect.vue'
import { useSettingsStore } from '@/stores/settings'
import {
  COMPRESSION_FORMATS,
  STREAM_NAME_PATTERN,
  emptyCreateForm,
} from '@/composables/useFirehose'
import type { FirehoseCreateForm } from '@/composables/useFirehose'
import type { FirehoseTag } from '@/api/services/firehose'

interface Props {
  open: boolean
  isLoading?: boolean
}

const props = withDefaults(defineProps<Props>(), { isLoading: false })

const emit = defineEmits<{
  'update:open': [value: boolean]
  create: [payload: FirehoseCreateForm]
}>()

const settingsStore = useSettingsStore()

const form = ref<FirehoseCreateForm>(emptyCreateForm())
const bucketTouched = ref(false)

const sourceOptions = [
  { value: 'DirectPut', label: 'DirectPut (direct API calls)' },
]
const destinationOptions = [
  { value: 'S3', label: 'Amazon S3' },
]
const compressionOptions = COMPRESSION_FORMATS.map((format) => ({
  value: format,
  label: format,
}))

// Re-seed the form every time the modal opens.
watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      form.value = emptyCreateForm()
      bucketTouched.value = false
    }
  },
  { immediate: true },
)

const nameError = computed(() => {
  const name = form.value.name
  if (!name) return ''
  if (!STREAM_NAME_PATTERN.test(name)) {
    return 'Must be 1-64 characters: letters, numbers, hyphens, underscores or dots'
  }
  return ''
})

const bucketError = computed(() =>
  bucketTouched.value && !form.value.bucket.trim() ? 'S3 bucket is required' : '',
)

function updateBucket(value: string) {
  bucketTouched.value = true
  updateField('bucket', value)
}

const isValid = computed(
  () =>
    form.value.name.length > 0 &&
    STREAM_NAME_PATTERN.test(form.value.name) &&
    form.value.bucket.trim().length > 0 &&
    !Number.isNaN(form.value.sizeInMBs) &&
    form.value.sizeInMBs >= 1 &&
    form.value.sizeInMBs <= 128 &&
    !Number.isNaN(form.value.intervalInSeconds) &&
    form.value.intervalInSeconds >= 0 &&
    form.value.intervalInSeconds <= 900,
)

function updateField<K extends keyof FirehoseCreateForm>(key: K, value: FirehoseCreateForm[K]) {
  form.value = { ...form.value, [key]: value }
}

function addTagRow() {
  form.value = { ...form.value, tags: [...form.value.tags, { Key: '', Value: '' }] }
}

function updateTag(index: number, field: keyof FirehoseTag, value: string) {
  const tags = form.value.tags.map((tag, i) =>
    i === index ? { ...tag, [field]: value } : tag,
  )
  form.value = { ...form.value, tags }
}

function removeTagRow(index: number) {
  form.value = { ...form.value, tags: form.value.tags.filter((_, i) => i !== index) }
}

function handleSubmit() {
  if (!isValid.value) return
  emit('create', {
    ...form.value,
    name: form.value.name.trim(),
    bucket: form.value.bucket.trim(),
    prefix: form.value.prefix.trim(),
    tags: form.value.tags.filter((t) => t.Key.trim().length > 0),
  })
}
</script>

<template>
  <Modal
    :open="open"
    title="Create Delivery Stream"
    size="lg"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-4">
      <FormInput
        id="firehose-name"
        :model-value="form.name"
        label="Delivery stream name"
        placeholder="my-stream"
        required
        :error="nameError"
        help-text="1-64 characters: letters, numbers, hyphens, underscores or dots"
        @update:model-value="updateField('name', String($event))"
      />

      <FormSelect
        id="firehose-source"
        :model-value="'DirectPut'"
        label="Source"
        :options="sourceOptions"
        disabled
        help-text="DirectPut streams accept records through the API"
      />

      <FormSelect
        id="firehose-destination"
        :model-value="'S3'"
        label="Destination"
        :options="destinationOptions"
        disabled
      />

      <FormInput
        id="firehose-bucket"
        :model-value="form.bucket"
        label="S3 bucket"
        placeholder="my-bucket"
        required
        :error="bucketError"
        @update:model-value="updateBucket(String($event))"
      />

      <FormInput
        id="firehose-prefix"
        :model-value="form.prefix"
        label="S3 prefix"
        placeholder="logs/"
        @update:model-value="updateField('prefix', String($event))"
      />

      <div class="grid grid-cols-2 gap-4">
        <FormInput
          id="firehose-interval"
          :model-value="form.intervalInSeconds"
          label="Buffering interval (seconds)"
          type="number"
          placeholder="300"
          help-text="0-900 seconds"
          @update:model-value="updateField('intervalInSeconds', Number($event))"
        />
        <FormInput
          id="firehose-size"
          :model-value="form.sizeInMBs"
          label="Buffering size (MiB)"
          type="number"
          placeholder="5"
          help-text="1-128 MiB"
          @update:model-value="updateField('sizeInMBs', Number($event))"
        />
      </div>

      <FormSelect
        id="firehose-compression"
        :model-value="form.compression"
        label="Compression"
        :options="compressionOptions"
        @update:model-value="updateField('compression', String($event))"
      />

      <label class="flex items-center gap-2 text-sm text-light-text dark:text-dark-text">
        <input
          id="firehose-encryption"
          type="checkbox"
          :checked="form.encryption"
          class="rounded border-light-border dark:border-dark-border"
          @change="updateField('encryption', ($event.target as HTMLInputElement).checked)"
        >
        <span>Server-side encryption</span>
      </label>

      <!-- Tags -->
      <div>
        <div class="flex items-center justify-between mb-2">
          <span class="text-sm font-medium text-light-text dark:text-dark-text">Tags</span>
          <button
            type="button"
            class="text-xs font-medium text-primary-600 hover:text-primary-700 disabled:opacity-50"
            :disabled="settingsStore.readOnly"
            data-testid="firehose-add-tag"
            @click="addTagRow"
          >
            + Add tag
          </button>
        </div>
        <div
          v-if="form.tags.length === 0"
          class="text-xs text-light-muted dark:text-dark-muted"
        >
          No tags
        </div>
        <div
          v-for="(tag, index) in form.tags"
          :key="index"
          class="flex items-center gap-2 mb-2"
        >
          <input
            :value="tag.Key"
            type="text"
            placeholder="Key"
            aria-label="Tag key"
            class="flex-1 rounded-md border px-2 py-1.5 text-sm"
            :class="settingsStore.darkMode ? 'bg-dark-surface border-dark-border text-dark-text' : 'bg-white border-light-border text-light-text'"
            @input="updateTag(index, 'Key', ($event.target as HTMLInputElement).value)"
          >
          <input
            :value="tag.Value"
            type="text"
            placeholder="Value"
            aria-label="Tag value"
            class="flex-1 rounded-md border px-2 py-1.5 text-sm"
            :class="settingsStore.darkMode ? 'bg-dark-surface border-dark-border text-dark-text' : 'bg-white border-light-border text-light-text'"
            @input="updateTag(index, 'Value', ($event.target as HTMLInputElement).value)"
          >
          <button
            type="button"
            class="p-1 text-red-500 hover:text-red-700"
            title="Remove tag"
            @click="removeTagRow(index)"
          >
            ✕
          </button>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          variant="secondary"
          @click="emit('update:open', false)"
        >
          Cancel
        </Button>
        <Button
          mutating
          :loading="isLoading"
          :disabled="!isValid"
          @click="handleSubmit"
        >
          Create
        </Button>
      </div>
    </template>
  </Modal>
</template>
