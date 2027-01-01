import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import FirehoseCreateModal from './FirehoseCreateModal.vue'
import FirehoseStreamDetailModal from './FirehoseStreamDetailModal.vue'
import FirehoseStreamRow from './FirehoseStreamRow.vue'
import FirehoseDestinationSection from './FirehoseDestinationSection.vue'
import { useSettingsStore } from '@/stores/settings'
import { FIREHOSE_ROLE_ARN } from '@/composables/useFirehose'
import type { FirehoseStreamSummary } from '@/composables/useFirehose'
import type { FirehoseDeliveryStreamDescription } from '@/api/services/firehose'

const ModalStub = {
  props: ['open', 'title', 'size'],
  template:
    '<div v-if="open" role="dialog" data-testid="modal"><h2 data-testid="modal-title">{{ title }}</h2><slot /><slot name="footer" /></div>',
}

const global = { stubs: { Modal: ModalStub } }

const summary: FirehoseStreamSummary = {
  DeliveryStreamName: 'stream-1',
  DeliveryStreamARN: 'arn:aws:firehose:us-east-1:000000000000:deliverystream/stream-1',
  DeliveryStreamStatus: 'ACTIVE',
  DeliveryStreamType: 'DirectPut',
  Destination: 's3://my-bucket/logs/',
  CreateTimestamp: 1700000000,
  DescribeError: '',
}

const description: FirehoseDeliveryStreamDescription = {
  DeliveryStreamName: 'stream-1',
  DeliveryStreamARN: 'arn:aws:firehose:us-east-1:000000000000:deliverystream/stream-1',
  DeliveryStreamStatus: 'ACTIVE',
  DeliveryStreamType: 'DirectPut',
  VersionId: '1',
  CreateTimestamp: 1700000000,
  Destinations: [
    {
      DestinationId: 'destinationId-000000000001',
      ExtendedS3DestinationDescription: {
        RoleARN: FIREHOSE_ROLE_ARN,
        BucketARN: 'arn:aws:s3:::my-bucket',
        Prefix: 'logs/',
        CompressionFormat: 'UNCOMPRESSED',
        BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
      },
    },
  ],
  DeliveryStreamEncryptionConfiguration: { Status: 'DISABLED' },
}

describe('FirehoseCreateModal (integration)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('mounts open with reseeded defaults', () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: true, isLoading: false },
      global,
    })
    expect(wrapper.find('[data-testid="modal-title"]').text()).toBe('Create Delivery Stream')
    const name = wrapper.find('input#firehose-name').element as HTMLInputElement
    expect(name.value).toBe('')
    const interval = wrapper.find('input#firehose-interval').element as HTMLInputElement
    expect(interval.value).toBe('300')
    const size = wrapper.find('input#firehose-size').element as HTMLInputElement
    expect(size.value).toBe('5')
  })

  it('does not render when closed', () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: false, isLoading: false },
      global,
    })
    expect(wrapper.find('[data-testid="modal"]').exists()).toBe(false)
  })

  it('reseeds form on reopen after edits', async () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: true, isLoading: false },
      global,
    })
    const name = wrapper.find('input#firehose-name')
    await name.setValue('typed-name')
    expect((name.element as HTMLInputElement).value).toBe('typed-name')

    await wrapper.setProps({ open: false })
    await wrapper.setProps({ open: true })
    await nextTick()
    expect((wrapper.find('input#firehose-name').element as HTMLInputElement).value).toBe('')
  })

  it('disables Create until name and bucket are valid', async () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: true, isLoading: false },
      global,
    })
    const buttons = wrapper.findAll('button')
    const createBtn = buttons.find((b) => b.text() === 'Create')!
    expect(createBtn.attributes('disabled')).toBeDefined()

    await wrapper.find('input#firehose-name').setValue('bad name!')
    await wrapper.find('input#firehose-bucket').setValue('my-bucket')
    await nextTick()
    expect(createBtn.attributes('disabled')).toBeDefined()

    await wrapper.find('input#firehose-name').setValue('my-stream')
    await nextTick()
    expect(createBtn.attributes('disabled')).toBeUndefined()
  })

  it('emits create payload with tags, compression and encryption', async () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: true, isLoading: false },
      global,
    })

    await wrapper.find('input#firehose-name').setValue('my-stream')
    await wrapper.find('input#firehose-bucket').setValue('my-bucket')
    await wrapper.find('input#firehose-prefix').setValue('logs/')
    await wrapper.find('input#firehose-interval').setValue('60')
    await wrapper.find('input#firehose-size').setValue('10')
    await wrapper.find('select#firehose-compression').setValue('GZIP')
    await wrapper.find('input#firehose-encryption').setValue(true)

    await wrapper.find('[data-testid="firehose-add-tag"]').trigger('click')
    const keyInputs = wrapper.findAll('input[aria-label="Tag key"]')
    const valueInputs = wrapper.findAll('input[aria-label="Tag value"]')
    expect(keyInputs).toHaveLength(1)
    await keyInputs[0].setValue('env')
    await valueInputs[0].setValue('dev')

    const createBtn = wrapper.findAll('button').find((b) => b.text() === 'Create')!
    await createBtn.trigger('click')

    const emitted = wrapper.emitted('create')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toEqual({
      name: 'my-stream',
      bucket: 'my-bucket',
      prefix: 'logs/',
      intervalInSeconds: 60,
      sizeInMBs: 10,
      compression: 'GZIP',
      encryption: true,
      tags: [{ Key: 'env', Value: 'dev' }],
    })
  })

  it('removes a tag row', async () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: true, isLoading: false },
      global,
    })
    await wrapper.find('[data-testid="firehose-add-tag"]').trigger('click')
    expect(wrapper.findAll('input[aria-label="Tag key"]')).toHaveLength(1)
    await wrapper.find('button[title="Remove tag"]').trigger('click')
    expect(wrapper.findAll('input[aria-label="Tag key"]')).toHaveLength(0)
  })

  it('Cancel emits update:open false', async () => {
    const wrapper = mount(FirehoseCreateModal, {
      props: { open: true, isLoading: false },
      global,
    })
    const cancel = wrapper.findAll('button').find((b) => b.text() === 'Cancel')!
    await cancel.trigger('click')
    expect(wrapper.emitted('update:open')![0]).toEqual([false])
  })
})

describe('FirehoseStreamDetailModal (integration)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  const mountDetail = (props: Record<string, unknown> = {}) =>
    mount(FirehoseStreamDetailModal, {
      props: {
        open: true,
        streamName: 'stream-1',
        description,
        tags: [{ Key: 'env', Value: 'dev' }],
        loading: false,
        actionLoading: false,
        error: '',
        lastRecordId: '',
        ...props,
      },
      global,
    })

  it('renders title, status badge and overview values', () => {
    const wrapper = mountDetail()
    expect(wrapper.find('[data-testid="modal-title"]').text()).toBe('Delivery stream: stream-1')
    expect(wrapper.text()).toContain('ACTIVE')
    expect(wrapper.find('[data-testid="firehose-detail-type"]').text()).toBe('DirectPut')
    expect(wrapper.find('[data-testid="firehose-detail-created"]').text()).toBe('2023-11-14 22:13 UTC')
    expect(wrapper.find('[data-testid="firehose-detail-arn"]').text()).toContain('deliverystream/stream-1')
    expect(wrapper.find('[data-testid="firehose-detail-status"]').text()).toBe('ACTIVE')
  })

  it('renders destination section values', () => {
    const wrapper = mountDetail()
    expect(wrapper.find('[data-testid="firehose-dest-bucket"]').text()).toBe('s3://my-bucket')
    expect(wrapper.find('[data-testid="firehose-dest-prefix"]').text()).toBe('logs/')
    expect(wrapper.find('[data-testid="firehose-dest-compression"]').text()).toBe('UNCOMPRESSED')
    expect(wrapper.find('[data-testid="firehose-dest-buffering"]').text()).toBe('5 MiB / 300s')
  })

  it('shows Start encryption when DISABLED and emits start-encryption', async () => {
    const wrapper = mountDetail()
    const btn = wrapper.findAll('button').find((b) => b.text() === 'Start encryption')!
    await btn.trigger('click')
    expect(wrapper.emitted('start-encryption')).toBeTruthy()
  })

  it('shows Stop encryption when ENABLED and emits stop-encryption', async () => {
    const wrapper = mountDetail({
      description: {
        ...description,
        DeliveryStreamEncryptionConfiguration: { Status: 'ENABLED' },
      },
    })
    const btn = wrapper.findAll('button').find((b) => b.text() === 'Stop encryption')!
    await btn.trigger('click')
    expect(wrapper.emitted('stop-encryption')).toBeTruthy()
  })

  it('lists tag chips and emits remove-tag', async () => {
    const wrapper = mountDetail()
    const chip = wrapper.find('[data-testid="firehose-tag-chip"]')
    expect(chip.text()).toContain('env=dev')
    await wrapper.find('button[title="Remove tag env"]').trigger('click')
    expect(wrapper.emitted('remove-tag')![0]).toEqual(['env'])
  })

  it('adds a tag from key/value inputs', async () => {
    const wrapper = mountDetail()
    await wrapper.find('input[aria-label="New tag key"]').setValue('team')
    await wrapper.find('input[aria-label="New tag value"]').setValue('data')
    const addBtn = wrapper.findAll('button').find((b) => b.text() === 'Add tag')!
    await addBtn.trigger('click')
    expect(wrapper.emitted('add-tags')![0]).toEqual([[{ Key: 'team', Value: 'data' }]])
  })

  it('sends test record from textarea', async () => {
    const wrapper = mountDetail()
    const textarea = wrapper.find('textarea#firehose-record-data')
    expect((textarea.element as HTMLTextAreaElement).value).toContain('hello firehose')
    await textarea.setValue('{"a":1}')
    const sendBtn = wrapper.findAll('button').find((b) => b.text() === 'Send record')!
    await sendBtn.trigger('click')
    expect(wrapper.emitted('send-record')![0]).toEqual(['{"a":1}'])
  })

  it('shows RecordId when provided', () => {
    const wrapper = mountDetail({ lastRecordId: 'rec-1' })
    expect(wrapper.find('[data-testid="firehose-record-id"]').text()).toBe('RecordId: rec-1')
  })

  it('shows error banner and loading text', () => {
    const wrapper = mountDetail({ description: null, error: 'Stream not found', loading: true })
    expect(wrapper.find('[role="alert"]').text()).toBe('Stream not found')
    expect(wrapper.text()).toContain('Loading')
    expect(wrapper.find('[data-testid="firehose-detail-arn"]').exists()).toBe(false)
  })

  it('footer Delete stream emits delete and Close emits update:open false', async () => {
    const wrapper = mountDetail()
    const del = wrapper.findAll('button').find((b) => b.text() === 'Delete stream')!
    await del.trigger('click')
    expect(wrapper.emitted('delete')).toBeTruthy()
    const close = wrapper.findAll('button').find((b) => b.text() === 'Close')!
    await close.trigger('click')
    expect(wrapper.emitted('update:open')![0]).toEqual([false])
  })

  it('read-only disables Add tag and tag remove buttons', async () => {
    const wrapper = mountDetail()
    const settings = useSettingsStore()
    settings.readOnly = true
    await nextTick()
    const addBtn = wrapper.findAll('button').find((b) => b.text() === 'Add tag')!
    expect(addBtn.attributes('disabled')).toBeDefined()
    expect(wrapper.find('button[title="Remove tag env"]').attributes('disabled')).toBeDefined()
  })
})

describe('FirehoseDestinationSection (integration)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  const destination = {
    BucketARN: 'arn:aws:s3:::my-bucket',
    Prefix: 'logs/',
    CompressionFormat: 'GZIP',
    BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
  }

  it('shows destination values from props', () => {
    const wrapper = mount(FirehoseDestinationSection, {
      props: { destination, loading: false },
    })
    expect(wrapper.find('[data-testid="firehose-dest-bucket"]').text()).toBe('s3://my-bucket')
    expect(wrapper.find('[data-testid="firehose-dest-compression"]').text()).toBe('GZIP')
  })

  it('opens inline edit form and emits update', async () => {
    const wrapper = mount(FirehoseDestinationSection, {
      props: { destination, loading: false },
    })
    const editBtn = wrapper.findAll('button').find((b) => b.text() === 'Edit destination')!
    await editBtn.trigger('click')

    const bucket = wrapper.find('input#firehose-dest-bucket-input')
    expect((bucket.element as HTMLInputElement).value).toBe('my-bucket')
    await bucket.setValue('new-bucket')
    await wrapper.find('input#firehose-dest-prefix-input').setValue('new/')
    await wrapper.find('input#firehose-dest-size-input').setValue('10')
    await wrapper.find('input#firehose-dest-interval-input').setValue('60')
    await wrapper.find('select#firehose-dest-compression-input').setValue('Snappy')

    const saveBtn = wrapper.findAll('button').find((b) => b.text() === 'Save destination')!
    await saveBtn.trigger('click')

    expect(wrapper.emitted('update')![0]).toEqual([
      {
        bucket: 'new-bucket',
        prefix: 'new/',
        intervalInSeconds: 60,
        sizeInMBs: 10,
        compression: 'Snappy',
      },
    ])
  })

  it('cancel closes the inline form', async () => {
    const wrapper = mount(FirehoseDestinationSection, {
      props: { destination, loading: false },
    })
    await wrapper.findAll('button').find((b) => b.text() === 'Edit destination')!.trigger('click')
    expect(wrapper.find('[data-testid="firehose-destination-form"]').exists()).toBe(true)
    await wrapper.findAll('button').find((b) => b.text() === 'Cancel')!.trigger('click')
    expect(wrapper.find('[data-testid="firehose-destination-form"]').exists()).toBe(false)
  })
})

describe('FirehoseStreamRow (integration)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders name, ARN, type, status, destination and created', () => {
    const wrapper = mount(FirehoseStreamRow, { props: { stream: summary } })
    expect(wrapper.find('[data-testid="firehose-stream-name"]').text()).toBe('stream-1')
    expect(wrapper.find('[data-testid="firehose-stream-arn"]').text()).toContain('deliverystream/stream-1')
    expect(wrapper.text()).toContain('DirectPut')
    expect(wrapper.text()).toContain('ACTIVE')
    expect(wrapper.find('[data-testid="firehose-stream-destination"]').text()).toBe('s3://my-bucket/logs/')
    expect(wrapper.find('[data-testid="firehose-stream-created"]').text()).toBe('2023-11-14 22:13 UTC')
  })

  it('emits view from View button and S3 link', async () => {
    const wrapper = mount(FirehoseStreamRow, { props: { stream: summary } })
    await wrapper.findAll('button').find((b) => b.text() === 'View')!.trigger('click')
    await wrapper.find('[data-testid="firehose-destination-link"]').trigger('click')
    expect(wrapper.emitted('view')).toHaveLength(2)
  })

  it('delete icon has title Delete Delivery Stream and emits delete', async () => {
    const wrapper = mount(FirehoseStreamRow, { props: { stream: summary } })
    const del = wrapper.find('[data-testid="firehose-delete-button"]')
    expect(del.attributes('title')).toBe('Delete Delivery Stream')
    await del.trigger('click')
    expect(wrapper.emitted('delete')).toHaveLength(1)
  })

  it('read-only disables delete with read-only title', async () => {
    const wrapper = mount(FirehoseStreamRow, { props: { stream: summary } })
    const settings = useSettingsStore()
    settings.readOnly = true
    await nextTick()
    const del = wrapper.find('[data-testid="firehose-delete-button"]')
    expect(del.attributes('disabled')).toBeDefined()
    expect(del.attributes('title')).toBe('Read-only mode: action not allowed')
  })

  it('hides S3 link and shows UNKNOWN when describe failed', () => {
    const wrapper = mount(FirehoseStreamRow, {
      props: {
        stream: {
          ...summary,
          DeliveryStreamStatus: 'UNKNOWN',
          DeliveryStreamType: '',
          Destination: '',
          CreateTimestamp: null,
          DescribeError: 'describe failed',
        },
      },
    })
    expect(wrapper.find('[data-testid="firehose-destination-link"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="firehose-stream-created"]').text()).toBe('—')
    expect(wrapper.text()).toContain('UNKNOWN')
  })
})
