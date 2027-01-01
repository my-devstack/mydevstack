<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Button from '@/components/common/Button.vue'
import FormInput from '@/components/common/FormInput.vue'
import FormSelect from '@/components/common/FormSelect.vue'
import { useSettingsStore } from '@/stores/settings'
import { COMPRESSION_FORMATS, bucketNameFromArn } from '@/composables/useFirehose'
import type { FirehoseDestinationForm } from '@/composables/useFirehose'
import type { FirehoseExtendedS3DestinationUpdate } from '@/api/services/firehose'

interface Props {
  destination: FirehoseExtendedS3DestinationUpdate | null
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), { loading: false })

const emit = defineEmits<{
  update: [payload: FirehoseDestinationForm]
}>()

const settingsStore = useSettingsStore()

const editing = ref(false)

const compressionOptions = COMPRESSION_FORMATS.map((format) => ({
  value: format,
  label: format,
}))

const display = computed(() => {
  const dest = props.destination
  return {
    bucket: dest?.BucketARN ? `s3://${bucketNameFromArn(dest.BucketARN)}` : '—',
    prefix: dest?.Prefix || '—',
    compression: dest?.CompressionFormat || '—',
    buffering: dest?.BufferingHints
      ? `${dest.BufferingHints.SizeInMBs ?? '—'} MiB / ${dest.BufferingHints.IntervalInSeconds ?? '—'}s`
      : '—',
  }
})

const form = ref<FirehoseDestinationForm>({
  bucket: '',
  prefix: '',
  intervalInSeconds: 300,
  sizeInMBs: 5,
  compression: 'UNCOMPRESSED',
})

function seedForm() {
  const dest = props.destination
  form.value = {
    bucket: dest?.BucketARN ? bucketNameFromArn(dest.BucketARN) : '',
    prefix: dest?.Prefix || '',
    intervalInSeconds: dest?.BufferingHints?.IntervalInSeconds ?? 300,
    sizeInMBs: dest?.BufferingHints?.SizeInMBs ?? 5,
    compression: dest?.CompressionFormat || 'UNCOMPRESSED',
  }
}

// Re-seed whenever the destination arrives or the editor is opened.
watch(
  () => props.destination,
  () => {
    if (!editing.value) seedForm()
  },
  { immediate: true },
)

function startEditing() {
  seedForm()
  editing.value = true
}

function cancelEditing() {
  editing.value = false
}

function save() {
  emit('update', { ...form.value })
  editing.value = false
}

function updateField<K extends keyof FirehoseDestinationForm>(
  key: K,
  value: FirehoseDestinationForm[K],
) {
  form.value = { ...form.value, [key]: value }
}
</script>

<template>
  <section class="border rounded-lg p-4 border-light-border dark:border-dark-border">
    <div class="flex items-center justify-between mb-3">
      <h3 class="text-sm font-semibold text-light-text dark:text-dark-text">
        Destination
      </h3>
      <Button
        v-if="!editing"
        variant="secondary"
        size="sm"
        mutating
        @click="startEditing"
      >
        Edit destination
      </Button>
    </div>

    <template v-if="!editing">
      <dl class="grid grid-cols-2 gap-y-2 text-sm">
        <dt class="text-light-muted dark:text-dark-muted">
          Bucket
        </dt>
        <dd
          class="text-light-text dark:text-dark-text break-all"
          data-testid="firehose-dest-bucket"
        >
          {{ display.bucket }}
        </dd>
        <dt class="text-light-muted dark:text-dark-muted">
          Prefix
        </dt>
        <dd
          class="text-light-text dark:text-dark-text break-all"
          data-testid="firehose-dest-prefix"
        >
          {{ display.prefix }}
        </dd>
        <dt class="text-light-muted dark:text-dark-muted">
          Compression
        </dt>
        <dd
          class="text-light-text dark:text-dark-text"
          data-testid="firehose-dest-compression"
        >
          {{ display.compression }}
        </dd>
        <dt class="text-light-muted dark:text-dark-muted">
          Buffering hints
        </dt>
        <dd
          class="text-light-text dark:text-dark-text"
          data-testid="firehose-dest-buffering"
        >
          {{ display.buffering }}
        </dd>
      </dl>
    </template>

    <div
      v-else
      class="space-y-3"
      data-testid="firehose-destination-form"
    >
      <FormInput
        id="firehose-dest-bucket-input"
        :model-value="form.bucket"
        label="Destination S3 bucket"
        placeholder="my-bucket"
        required
        @update:model-value="updateField('bucket', String($event))"
      />
      <FormInput
        id="firehose-dest-prefix-input"
        :model-value="form.prefix"
        label="Destination prefix"
        placeholder="logs/"
        @update:model-value="updateField('prefix', String($event))"
      />
      <div class="grid grid-cols-2 gap-4">
        <FormInput
          id="firehose-dest-interval-input"
          :model-value="form.intervalInSeconds"
          label="Destination buffering interval (seconds)"
          type="number"
          @update:model-value="updateField('intervalInSeconds', Number($event))"
        />
        <FormInput
          id="firehose-dest-size-input"
          :model-value="form.sizeInMBs"
          label="Destination buffering size (MiB)"
          type="number"
          @update:model-value="updateField('sizeInMBs', Number($event))"
        />
      </div>
      <FormSelect
        id="firehose-dest-compression-input"
        :model-value="form.compression"
        label="Destination compression"
        :options="compressionOptions"
        @update:model-value="updateField('compression', String($event))"
      />
      <div class="flex justify-end gap-2">
        <Button
          variant="secondary"
          size="sm"
          :disabled="settingsStore.readOnly"
          @click="cancelEditing"
        >
          Cancel
        </Button>
        <Button
          size="sm"
          mutating
          :loading="loading"
          :disabled="!form.bucket.trim()"
          @click="save"
        >
          Save destination
        </Button>
      </div>
    </div>
  </section>
</template>
