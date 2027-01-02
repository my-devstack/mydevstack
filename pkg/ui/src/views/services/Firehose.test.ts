import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'

const apiMocks = vi.hoisted(() => ({
  listDeliveryStreams: vi.fn(),
  describeDeliveryStream: vi.fn(),
  createDeliveryStream: vi.fn(),
  deleteDeliveryStream: vi.fn(),
  updateDestination: vi.fn(),
  startDeliveryStreamEncryption: vi.fn(),
  stopDeliveryStreamEncryption: vi.fn(),
  listTagsForDeliveryStream: vi.fn(),
  tagDeliveryStream: vi.fn(),
  untagDeliveryStream: vi.fn(),
  putRecord: vi.fn(),
}))

vi.mock('@/api/services/firehose', () => apiMocks)

const toastMocks = vi.hoisted(() => ({
  success: vi.fn(),
  error: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
}))

vi.mock('@/composables/useToast', () => ({
  useToast: () => toastMocks,
}))

vi.mock('@/composables/useContentReload', () => ({
  useContentReload: () => ({ reloadTrigger: 0 }),
}))

import Firehose from './Firehose.vue'
import { useSettingsStore } from '@/stores/settings'

const describeFor = (name: string) => ({
  DeliveryStreamDescription: {
    DeliveryStreamName: name,
    DeliveryStreamARN: `arn:aws:firehose:us-east-1:000000000000:deliverystream/${name}`,
    DeliveryStreamStatus: 'ACTIVE',
    DeliveryStreamType: 'DirectPut',
    VersionId: '1',
    CreateTimestamp: 1700000000,
    Destinations: [
      {
        DestinationId: 'destinationId-000000000001',
        ExtendedS3DestinationDescription: {
          BucketARN: 'arn:aws:s3:::my-bucket',
          Prefix: 'logs/',
          CompressionFormat: 'UNCOMPRESSED',
          BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
        },
      },
    ],
  },
})

const FirehoseCreateModalStub = {
  name: 'FirehoseCreateModal',
  props: ['open', 'isLoading'],
  emits: ['update:open', 'create'],
  template: '<div data-testid="create-modal" :data-open="String(open)" />',
}
const FirehoseStreamDetailModalStub = {
  name: 'FirehoseStreamDetailModal',
  props: [
    'open',
    'streamName',
    'description',
    'tags',
    'loading',
    'actionLoading',
    'error',
    'lastRecordId',
  ],
  emits: [
    'update:open',
    'refresh',
    'update-destination',
    'start-encryption',
    'stop-encryption',
    'add-tags',
    'remove-tag',
    'send-record',
    'delete',
  ],
  template: '<div data-testid="detail-modal" :data-open="String(open)" :data-stream="streamName" />',
}
const ConfirmModalStub = {
  name: 'ConfirmModal',
  props: ['open', 'title', 'message', 'confirmText'],
  emits: ['update:open', 'confirm', 'cancel'],
  template: '<div data-testid="confirm-modal" :data-open="String(open)" :data-title="title" :data-message="message">{{ confirmText }}</div>',
}
const EmptyStateStub = {
  name: 'EmptyState',
  props: ['title', 'description', 'actionLabel', 'icon'],
  emits: ['action'],
  template:
    '<div data-testid="empty-state"><span data-testid="empty-title">{{ title }}</span><button data-testid="empty-action" @click="$emit(\'action\')">{{ actionLabel }}</button></div>',
}

const CodeSnippetStub = {
  name: 'CodeSnippet',
  props: ['snippets', 'title', 'defaultTab', 'disableHighlight'],
  template: '<div data-testid="code-snippet" />',
}

const stubs = {
  FirehoseCreateModal: FirehoseCreateModalStub,
  FirehoseStreamDetailModal: FirehoseStreamDetailModalStub,
  ConfirmModal: ConfirmModalStub,
  EmptyState: EmptyStateStub,
  CodeSnippet: CodeSnippetStub,
  FireIcon: true,
  ArrowPathIcon: true,
  PlusIcon: true,
}

const mountView = () => mount(Firehose, { global: { stubs } })

describe('Firehose.vue', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: [] })
    apiMocks.describeDeliveryStream.mockImplementation(async (name: string) => describeFor(name))
    apiMocks.listTagsForDeliveryStream.mockResolvedValue({ Tags: [], HasMoreTags: false })
    apiMocks.deleteDeliveryStream.mockResolvedValue({})
  })

  it('renders heading Firehose and count', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('h1').text()).toBe('Firehose')
    expect(wrapper.find('[data-testid="firehose-count"]').text()).toBe('0 delivery streams')
  })

  it('renders singular count for one stream', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['only-one'] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('[data-testid="firehose-count"]').text()).toBe('1 delivery stream')
  })

  it('shows loading skeleton before list resolves', async () => {
    let resolveList: (v: any) => void = () => {}
    apiMocks.listDeliveryStreams.mockImplementation(
      () => new Promise((resolve) => { resolveList = resolve }),
    )
    const wrapper = mountView()
    await nextTick()
    expect(wrapper.find('[data-testid="firehose-loading"]').exists()).toBe(true)
    resolveList({ DeliveryStreamNames: [] })
    await flushPromises()
    expect(wrapper.find('[data-testid="firehose-loading"]').exists()).toBe(false)
  })

  it('shows empty state when no streams', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('[data-testid="empty-title"]').text()).toBe('No delivery streams')
    expect(wrapper.find('[data-testid="empty-action"]').text()).toBe('Create Delivery Stream')
  })

  it('empty state action opens create modal', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-testid="empty-action"]').trigger('click')
    expect(wrapper.find('[data-testid="create-modal"]').attributes('data-open')).toBe('true')
  })

  it('renders stream rows with name, type, status, destination', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a', 'stream-b'] })
    const wrapper = mountView()
    await flushPromises()
    const rows = wrapper.findAll('[data-testid="firehose-stream-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].find('[data-testid="firehose-stream-name"]').text()).toBe('stream-a')
    expect(rows[0].text()).toContain('DirectPut')
    expect(rows[0].text()).toContain('ACTIVE')
    expect(rows[0].find('[data-testid="firehose-stream-destination"]').text()).toBe(
      's3://my-bucket/logs/',
    )
  })

  it('keeps row when describe fails', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['bad-stream'] })
    apiMocks.describeDeliveryStream.mockRejectedValue(new Error('nope'))
    const wrapper = mountView()
    await flushPromises()
    const rows = wrapper.findAll('[data-testid="firehose-stream-row"]')
    expect(rows).toHaveLength(1)
    expect(rows[0].text()).toContain('UNKNOWN')
  })

  it('shows error banner with Retry that reloads', async () => {
    apiMocks.listDeliveryStreams.mockRejectedValueOnce(new Error('proxy down'))
    const wrapper = mountView()
    await flushPromises()
    const alert = wrapper.find('[role="alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('proxy down')

    const retry = wrapper.findAll('button').find((b) => b.text() === 'Retry')!
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    await retry.trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid="firehose-stream-row"]')).toHaveLength(1)
  })

  it('paginates 12 streams at 10 per page with Previous / Next', async () => {
    const names = Array.from({ length: 12 }, (_, i) => `stream-${String(i + 1).padStart(2, '0')}`)
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: names })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.findAll('[data-testid="firehose-stream-row"]')).toHaveLength(10)
    expect(wrapper.text()).toContain('Page 1 of 2')

    const next = wrapper.findAll('button').find((b) => b.text() === 'Next')!
    await next.trigger('click')
    expect(wrapper.findAll('[data-testid="firehose-stream-row"]')).toHaveLength(2)
    expect(wrapper.text()).toContain('Page 2 of 2')

    const prev = wrapper.findAll('button').find((b) => b.text() === 'Previous')!
    await prev.trigger('click')
    expect(wrapper.text()).toContain('Page 1 of 2')
  })

  it('Show select offers 10/25/50/100', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('Show:')
    const options = wrapper.findAll('select option').map((o) => o.text())
    expect(options).toEqual(['10', '25', '50', '100'])
  })

  it('Create Delivery Stream button opens create modal', async () => {
    const wrapper = mountView()
    await flushPromises()
    const createBtn = wrapper.findAll('button').find((b) => b.text().includes('Create Delivery Stream'))!
    await createBtn.trigger('click')
    expect(wrapper.find('[data-testid="create-modal"]').attributes('data-open')).toBe('true')
  })

  it('View button opens detail modal for that stream', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    const viewBtn = wrapper.findAll('button').find((b) => b.text() === 'View')!
    await viewBtn.trigger('click')
    await flushPromises()
    const detail = wrapper.findComponent(FirehoseStreamDetailModalStub)
    expect(detail.props('open')).toBe(true)
    expect(detail.props('streamName')).toBe('stream-a')
    expect(detail.props('description')).toBeTruthy()
  })

  it('delete icon opens ConfirmModal with exact title and message', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-testid="firehose-delete-button"]').trigger('click')
    const confirm = wrapper.findComponent(ConfirmModalStub)
    expect(confirm.props('open')).toBe(true)
    expect(confirm.props('title')).toBe('Delete Delivery Stream')
    expect(confirm.props('message')).toBe(
      'Are you sure you want to delete stream stream-a? This action cannot be undone.',
    )
    expect(confirm.props('confirmText')).toBe('Delete')
  })

  it('confirming delete calls deleteDeliveryStream and reloads', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-testid="firehose-delete-button"]').trigger('click')
    const confirm = wrapper.findComponent(ConfirmModalStub)
    confirm.vm.$emit('confirm')
    await flushPromises()
    expect(apiMocks.deleteDeliveryStream).toHaveBeenCalledWith('stream-a')
    expect(apiMocks.listDeliveryStreams).toHaveBeenCalledTimes(2)
  })

  it('detail modal delete event opens ConfirmModal for that stream', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.findAll('button').find((b) => b.text() === 'View')!.trigger('click')
    await flushPromises()
    const detail = wrapper.findComponent(FirehoseStreamDetailModalStub)
    detail.vm.$emit('delete')
    await nextTick()
    const confirm = wrapper.findComponent(ConfirmModalStub)
    expect(confirm.props('open')).toBe(true)
    expect(confirm.props('message')).toContain('stream stream-a')
  })

  it('detail modal update:open false clears selection', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.findAll('button').find((b) => b.text() === 'View')!.trigger('click')
    await flushPromises()
    const detail = wrapper.findComponent(FirehoseStreamDetailModalStub)
    detail.vm.$emit('update:open', false)
    await nextTick()
    expect(wrapper.findComponent(FirehoseStreamDetailModalStub).props('open')).toBe(false)
    expect(wrapper.findComponent(FirehoseStreamDetailModalStub).props('streamName')).toBe('')
  })

  it('read-only disables Create Delivery Stream with read-only title', async () => {
    const wrapper = mountView()
    await flushPromises()
    const settings = useSettingsStore()
    settings.readOnly = true
    await nextTick()
    const createBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('Create Delivery Stream'))!
    expect(createBtn.attributes('disabled')).toBeDefined()
    expect(createBtn.attributes('title')).toBe('Read-only mode: action not allowed')
  })

  it('read-only disables row delete buttons', async () => {
    apiMocks.listDeliveryStreams.mockResolvedValue({ DeliveryStreamNames: ['stream-a'] })
    const wrapper = mountView()
    await flushPromises()
    const settings = useSettingsStore()
    settings.readOnly = true
    await nextTick()
    const del = wrapper.find('[data-testid="firehose-delete-button"]')
    expect(del.attributes('disabled')).toBeDefined()
    expect(del.attributes('title')).toBe('Read-only mode: action not allowed')
  })

  it('renders Usage Examples CodeSnippet', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.findComponent({ name: 'CodeSnippet' }).exists()).toBe(true)
  })

  it('passes 4 language snippets to CodeSnippet with aws-cli default tab', async () => {
    const wrapper = mountView()
    await flushPromises()
    const snippet = wrapper.findComponent(CodeSnippetStub)
    expect(snippet.exists()).toBe(true)
    expect(snippet.props('title')).toBe('Usage Examples')
    expect(snippet.props('defaultTab')).toBe('aws-cli')
    expect(snippet.props('disableHighlight')).toBe(true)

    const snippets = snippet.props('snippets') as { language: string; label: string; code: string }[]
    expect(snippets).toHaveLength(4)
    expect(snippets.map((s) => s.language)).toEqual(['aws-cli', 'javascript', 'python', 'go'])
    expect(snippets.map((s) => s.label)).toEqual(['AWS CLI', 'JavaScript', 'Python', 'Go'])
    expect(snippets.map((s) => s.label)).not.toContain('PutRecord')
    expect(snippets.map((s) => s.label)).not.toContain('Verify in S3')
  })

  it('Usage Examples renders 4 language tabs and switching changes the code', async () => {
    const { CodeSnippet: _ignored, ...rest } = stubs
    const wrapper = mount(Firehose, { global: { stubs: rest } })
    await flushPromises()

    const labels = ['AWS CLI', 'JavaScript', 'Python', 'Go']
    const tabs = wrapper
      .findAll('button')
      .filter((b) => labels.includes(b.text().trim()))
    expect(tabs.map((b) => b.text().trim())).toEqual(labels)

    const codeEl = () => wrapper.find('pre code')
    expect(codeEl().text()).toContain('aws firehose list-delivery-streams')

    await tabs[1].trigger('click')
    expect(codeEl().text()).toContain('ListDeliveryStreamsCommand')

    await tabs[2].trigger('click')
    expect(codeEl().text()).toContain('list_delivery_streams')

    await tabs[3].trigger('click')
    expect(codeEl().text()).toContain('ListDeliveryStreams')
  })
})
