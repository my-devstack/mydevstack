import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import {
  useFirehose,
  emptyCreateForm,
  bucketNameFromArn,
  bucketArnFromInput,
  formatDestination,
  formatTimestamp,
  statusBadgeStatus,
  friendlyError,
  FIREHOSE_ROLE_ARN,
} from './useFirehose'
import type { FirehoseStreamSummary } from './useFirehose'

vi.mock('@/api/services/firehose', () => ({
  listDeliveryStreams: vi.fn(),
  createDeliveryStream: vi.fn(),
  describeDeliveryStream: vi.fn(),
  deleteDeliveryStream: vi.fn(),
  updateDestination: vi.fn(),
  startDeliveryStreamEncryption: vi.fn(),
  stopDeliveryStreamEncryption: vi.fn(),
  listTagsForDeliveryStream: vi.fn(),
  tagDeliveryStream: vi.fn(),
  untagDeliveryStream: vi.fn(),
  putRecord: vi.fn(),
}))

const mockToastSuccess = vi.fn()
const mockToastError = vi.fn()
const mockToastWarning = vi.fn()

vi.mock('@/composables/useToast', () => ({
  useToast: vi.fn(() => ({
    success: mockToastSuccess,
    error: mockToastError,
    warning: mockToastWarning,
  })),
}))

vi.mock('@/composables/useContentReload', () => ({
  useContentReload: vi.fn(() => ({ reloadTrigger: { value: 0 } })),
}))

import * as firehoseApi from '@/api/services/firehose'
import { APIError } from '@/api/client'

const describeResponse = (name = 'stream-1') => ({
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
          RoleARN: FIREHOSE_ROLE_ARN,
          BucketARN: 'arn:aws:s3:::my-bucket',
          Prefix: 'logs/',
          CompressionFormat: 'UNCOMPRESSED',
          BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
        },
      },
    ],
    DeliveryStreamEncryptionConfiguration: { Status: 'DISABLED' },
  },
})

describe('useFirehose helpers', () => {
  it('bucketNameFromArn extracts bucket from ARN and name forms', () => {
    expect(bucketNameFromArn('arn:aws:s3:::my-bucket')).toBe('my-bucket')
    expect(bucketNameFromArn('arn:aws:s3:::my-bucket/prefix')).toBe('my-bucket')
    expect(bucketNameFromArn('my-bucket')).toBe('my-bucket')
    expect(bucketNameFromArn('s3://my-bucket/logs/')).toBe('my-bucket')
    expect(bucketNameFromArn('')).toBe('')
  })

  it('bucketArnFromInput normalizes names into ARNs', () => {
    expect(bucketArnFromInput('my-bucket')).toBe('arn:aws:s3:::my-bucket')
    expect(bucketArnFromInput('arn:aws:s3:::my-bucket')).toBe('arn:aws:s3:::my-bucket')
    expect(bucketArnFromInput('  ')).toBe('')
  })

  it('formatDestination builds s3://bucket/prefix', () => {
    expect(formatDestination(describeResponse().DeliveryStreamDescription as any)).toBe(
      's3://my-bucket/logs/',
    )
    expect(
      formatDestination({
        Destinations: [{ ExtendedS3DestinationDescription: { BucketARN: 'arn:aws:s3:::b', Prefix: '' } }],
      } as any),
    ).toBe('s3://b')
    expect(formatDestination(null)).toBe('')
  })

  it('formatTimestamp formats epoch seconds as UTC and handles null', () => {
    expect(formatTimestamp(0)).toBe('1970-01-01 00:00 UTC')
    expect(formatTimestamp(null)).toBe('—')
    expect(formatTimestamp(undefined)).toBe('—')
  })

  it('statusBadgeStatus maps Firehose statuses', () => {
    expect(statusBadgeStatus('ACTIVE')).toBe('active')
    expect(statusBadgeStatus('CREATING')).toBe('pending')
    expect(statusBadgeStatus('DELETING')).toBe('pending')
    expect(statusBadgeStatus('CREATING_FAILED')).toBe('error')
    expect(statusBadgeStatus('DELETING_FAILED')).toBe('error')
    expect(statusBadgeStatus('UNKNOWN')).toBe('inactive')
  })

  it('friendlyError returns APIError message', () => {
    expect(friendlyError(new APIError('boom', 500, 'firehose'))).toBe('boom')
    expect(friendlyError(new Error('bad'))).toBe('bad')
    expect(friendlyError('text')).toBe('text')
  })
})

describe('useFirehose', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    vi.mocked(firehoseApi.listDeliveryStreams).mockResolvedValue({
      DeliveryStreamNames: [],
      HasMoreDeliveryStreams: false,
    })
    vi.mocked(firehoseApi.describeDeliveryStream).mockResolvedValue(describeResponse() as any)
    vi.mocked(firehoseApi.listTagsForDeliveryStream).mockResolvedValue({ Tags: [], HasMoreTags: false })
  })

  it('initializes with empty state', () => {
    const f = useFirehose()
    expect(f.streams.value).toEqual([])
    expect(f.isLoading.value).toBe(false)
    expect(f.errorMessage.value).toBe('')
    expect(f.showCreateModal.value).toBe(false)
    expect(f.showDetailModal.value).toBe(false)
    expect(f.showDeleteModal.value).toBe(false)
    expect(f.streamCount.value).toBe(0)
    expect(f.encryptionEnabled.value).toBe(false)
  })

  it('loadStreams lists names and describes each row', async () => {
    vi.mocked(firehoseApi.listDeliveryStreams).mockResolvedValue({
      DeliveryStreamNames: ['stream-1', 'stream-2'],
      HasMoreDeliveryStreams: false,
    })
    vi.mocked(firehoseApi.describeDeliveryStream)
      .mockResolvedValueOnce(describeResponse('stream-1') as any)
      .mockResolvedValueOnce(describeResponse('stream-2') as any)

    const f = useFirehose()
    await f.loadStreams()

    expect(firehoseApi.listDeliveryStreams).toHaveBeenCalledWith({ limit: 100 })
    expect(f.streams.value).toHaveLength(2)
    expect(f.streams.value[0].DeliveryStreamName).toBe('stream-1')
    expect(f.streams.value[0].DeliveryStreamStatus).toBe('ACTIVE')
    expect(f.streams.value[0].Destination).toBe('s3://my-bucket/logs/')
    expect(f.streamCount.value).toBe(2)
    expect(f.isLoading.value).toBe(false)
  })

  it('loadStreams keeps row on describe failure with DescribeError', async () => {
    vi.mocked(firehoseApi.listDeliveryStreams).mockResolvedValue({
      DeliveryStreamNames: ['good', 'bad'],
    })
    vi.mocked(firehoseApi.describeDeliveryStream).mockImplementation(async (name: string) => {
      if (name === 'bad') throw new APIError('describe failed', 500, 'firehose')
      return describeResponse('good') as any
    })

    const f = useFirehose()
    await f.loadStreams()

    expect(f.streams.value).toHaveLength(2)
    const bad = f.streams.value.find((s) => s.DeliveryStreamName === 'bad')!
    expect(bad.DeliveryStreamStatus).toBe('UNKNOWN')
    expect(bad.DescribeError).toBe('describe failed')
    expect(bad.Destination).toBe('')
  })

  it('loadStreams sets errorMessage when list fails', async () => {
    vi.mocked(firehoseApi.listDeliveryStreams).mockRejectedValue(
      new APIError('connection refused', 500, 'firehose'),
    )

    const f = useFirehose()
    await f.loadStreams()

    expect(f.errorMessage.value).toBe('connection refused')
    expect(f.streams.value).toEqual([])
  })

  it('createStream posts DirectPut + ExtendedS3 config and reloads', async () => {
    vi.mocked(firehoseApi.createDeliveryStream).mockResolvedValue({ DeliveryStreamARN: 'arn' })
    const f = useFirehose()

    const ok = await f.createStream({
      ...emptyCreateForm(),
      name: 'my-stream',
      bucket: 'my-bucket',
      prefix: 'logs/',
      compression: 'GZIP',
      encryption: true,
      tags: [{ Key: 'env', Value: 'dev' }, { Key: '', Value: 'x' }],
    })

    expect(ok).toBe(true)
    const input = vi.mocked(firehoseApi.createDeliveryStream).mock.calls[0][0]
    expect(input.DeliveryStreamName).toBe('my-stream')
    expect(input.DeliveryStreamType).toBe('DirectPut')
    expect(input.ExtendedS3DestinationConfiguration).toEqual({
      RoleARN: FIREHOSE_ROLE_ARN,
      BucketARN: 'arn:aws:s3:::my-bucket',
      Prefix: 'logs/',
      BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
      CompressionFormat: 'GZIP',
    })
    expect(input.DeliveryStreamEncryptionConfigurationInput).toEqual({ KeyType: 'AWS_OWNED_CMK' })
    expect(input.Tags).toEqual([{ Key: 'env', Value: 'dev' }])
    expect(mockToastSuccess).toHaveBeenCalledWith('Delivery stream my-stream is being created')
    expect(f.showCreateModal.value).toBe(false)
    expect(firehoseApi.listDeliveryStreams).toHaveBeenCalled()
  })

  it('createStream rejects invalid name', async () => {
    const f = useFirehose()
    const ok = await f.createStream({ ...emptyCreateForm(), name: 'bad name!', bucket: 'b' })
    expect(ok).toBe(false)
    expect(firehoseApi.createDeliveryStream).not.toHaveBeenCalled()
    expect(mockToastError).toHaveBeenCalled()
  })

  it('createStream rejects missing bucket', async () => {
    const f = useFirehose()
    const ok = await f.createStream({ ...emptyCreateForm(), name: 'ok-name', bucket: '  ' })
    expect(ok).toBe(false)
    expect(firehoseApi.createDeliveryStream).not.toHaveBeenCalled()
  })

  it('createStream surfaces API error as toast', async () => {
    vi.mocked(firehoseApi.createDeliveryStream).mockRejectedValue(
      new APIError('stream already exists', 400, 'firehose'),
    )
    const f = useFirehose()
    const ok = await f.createStream({ ...emptyCreateForm(), name: 'dup', bucket: 'b' })
    expect(ok).toBe(false)
    expect(mockToastError).toHaveBeenCalledWith('Failed to create delivery stream: stream already exists')
  })

  it('openDetail describes stream, loads tags and sets encryption state', async () => {
    vi.mocked(firehoseApi.describeDeliveryStream).mockResolvedValue({
      DeliveryStreamDescription: {
        ...describeResponse('stream-1').DeliveryStreamDescription,
        DeliveryStreamEncryptionConfiguration: { Status: 'ENABLED' },
      },
    } as any)
    vi.mocked(firehoseApi.listTagsForDeliveryStream).mockResolvedValue({
      Tags: [{ Key: 'env', Value: 'dev' }],
      HasMoreTags: false,
    })

    const f = useFirehose()
    await f.openDetail('stream-1')

    expect(f.showDetailModal.value).toBe(true)
    expect(f.selectedName.value).toBe('stream-1')
    expect(f.selectedDescription.value?.DeliveryStreamStatus).toBe('ACTIVE')
    expect(f.selectedTags.value).toEqual([{ Key: 'env', Value: 'dev' }])
    expect(f.selectedDestination.value?.BucketARN).toBe('arn:aws:s3:::my-bucket')
    expect(f.encryptionEnabled.value).toBe(true)
    expect(f.encryptionStatus.value).toBe('ENABLED')
  })

  it('openDetail records detailError on describe failure', async () => {
    vi.mocked(firehoseApi.describeDeliveryStream).mockRejectedValue(
      new APIError('Stream not found', 404, 'firehose'),
    )
    const f = useFirehose()
    await f.openDetail('missing')
    expect(f.detailError.value).toBe('Stream not found')
    expect(f.selectedDescription.value).toBeNull()
  })

  it('closeDetail resets selection', async () => {
    const f = useFirehose()
    await f.openDetail('stream-1')
    f.closeDetail()
    expect(f.showDetailModal.value).toBe(false)
    expect(f.selectedName.value).toBe('')
    expect(f.selectedDescription.value).toBeNull()
    expect(f.selectedTags.value).toEqual([])
  })

  it('confirmDeleteStream deletes, toasts, closes detail when same stream', async () => {
    vi.mocked(firehoseApi.deleteDeliveryStream).mockResolvedValue({})
    const f = useFirehose()
    await f.openDetail('stream-1')
    f.openDeleteModal({ DeliveryStreamName: 'stream-1' } as FirehoseStreamSummary)
    expect(f.showDeleteModal.value).toBe(true)
    await f.confirmDeleteStream()

    expect(firehoseApi.deleteDeliveryStream).toHaveBeenCalledWith('stream-1')
    expect(mockToastSuccess).toHaveBeenCalledWith('Delivery stream stream-1 is being deleted')
    expect(f.showDeleteModal.value).toBe(false)
    expect(f.streamToDelete.value).toBeNull()
    expect(f.showDetailModal.value).toBe(false)
  })

  it('confirmDeleteStream no-ops without selection', async () => {
    const f = useFirehose()
    await f.confirmDeleteStream()
    expect(firehoseApi.deleteDeliveryStream).not.toHaveBeenCalled()
  })

  it('confirmDeleteStream toasts on failure', async () => {
    vi.mocked(firehoseApi.deleteDeliveryStream).mockRejectedValue(
      new APIError('delete denied', 500, 'firehose'),
    )
    const f = useFirehose()
    f.openDeleteModal({ DeliveryStreamName: 'x' } as FirehoseStreamSummary)
    await f.confirmDeleteStream()
    expect(mockToastError).toHaveBeenCalledWith('Failed to delete delivery stream: delete denied')
  })

  it('updateDestination sends version id, destination id and update payload', async () => {
    vi.mocked(firehoseApi.updateDestination).mockResolvedValue({})
    const f = useFirehose()
    await f.openDetail('stream-1')

    const ok = await f.updateDestination({
      bucket: 'new-bucket',
      prefix: 'new/',
      intervalInSeconds: 60,
      sizeInMBs: 10,
      compression: 'GZIP',
    })

    expect(ok).toBe(true)
    expect(firehoseApi.updateDestination).toHaveBeenCalledWith('stream-1', {
      CurrentDeliveryStreamVersionId: '1',
      DestinationId: 'destinationId-000000000001',
      ExtendedS3DestinationUpdate: {
        BucketARN: 'arn:aws:s3:::new-bucket',
        Prefix: 'new/',
        BufferingHints: { SizeInMBs: 10, IntervalInSeconds: 60 },
        CompressionFormat: 'GZIP',
      },
    })
    expect(mockToastSuccess).toHaveBeenCalledWith('Destination updated')
  })

  it('updateDestination requires a bucket', async () => {
    const f = useFirehose()
    await f.openDetail('stream-1')
    const ok = await f.updateDestination({
      bucket: ' ',
      prefix: '',
      intervalInSeconds: 300,
      sizeInMBs: 5,
      compression: 'UNCOMPRESSED',
    })
    expect(ok).toBe(false)
    expect(mockToastError).toHaveBeenCalledWith('S3 bucket is required')
  })

  it('startEncryption and stopEncryption call API and refresh', async () => {
    vi.mocked(firehoseApi.startDeliveryStreamEncryption).mockResolvedValue({})
    vi.mocked(firehoseApi.stopDeliveryStreamEncryption).mockResolvedValue({})
    const f = useFirehose()
    await f.openDetail('stream-1')

    expect(await f.startEncryption()).toBe(true)
    expect(firehoseApi.startDeliveryStreamEncryption).toHaveBeenCalledWith('stream-1', {
      KeyType: 'AWS_OWNED_CMK',
    })

    expect(await f.stopEncryption()).toBe(true)
    expect(firehoseApi.stopDeliveryStreamEncryption).toHaveBeenCalledWith('stream-1')
  })

  it('startEncryption toasts on failure', async () => {
    vi.mocked(firehoseApi.startDeliveryStreamEncryption).mockRejectedValue(
      new APIError('kms denied', 500, 'firehose'),
    )
    const f = useFirehose()
    await f.openDetail('stream-1')
    expect(await f.startEncryption()).toBe(false)
    expect(mockToastError).toHaveBeenCalledWith('Failed to start encryption: kms denied')
  })

  it('addTags and removeTag call tag APIs', async () => {
    vi.mocked(firehoseApi.tagDeliveryStream).mockResolvedValue({})
    vi.mocked(firehoseApi.untagDeliveryStream).mockResolvedValue({})
    const f = useFirehose()
    await f.openDetail('stream-1')

    expect(await f.addTags([{ Key: 'team', Value: 'data' }])).toBe(true)
    expect(firehoseApi.tagDeliveryStream).toHaveBeenCalledWith('stream-1', [
      { Key: 'team', Value: 'data' },
    ])

    expect(await f.removeTag('team')).toBe(true)
    expect(firehoseApi.untagDeliveryStream).toHaveBeenCalledWith('stream-1', ['team'])
  })

  it('addTags no-ops with empty list', async () => {
    const f = useFirehose()
    await f.openDetail('stream-1')
    expect(await f.addTags([])).toBe(false)
    expect(firehoseApi.tagDeliveryStream).not.toHaveBeenCalled()
  })

  it('sendRecord validates JSON, base64 path via client, returns RecordId', async () => {
    vi.mocked(firehoseApi.putRecord).mockResolvedValue({ RecordId: 'rec-1' })
    const f = useFirehose()
    await f.openDetail('stream-1')

    expect(await f.sendRecord('not json')).toBeNull()
    expect(mockToastError).toHaveBeenCalledWith('Record data must be valid JSON')
    expect(firehoseApi.putRecord).not.toHaveBeenCalled()

    const id = await f.sendRecord('{"hello":"world"}')
    expect(id).toBe('rec-1')
    expect(f.lastRecordId.value).toBe('rec-1')
    expect(firehoseApi.putRecord).toHaveBeenCalledWith('stream-1', '{"hello":"world"}')
    expect(mockToastSuccess).toHaveBeenCalledWith('Record sent (RecordId: rec-1)')
  })

  it('sendRecord rejects empty payload and surfaces API error', async () => {
    vi.mocked(firehoseApi.putRecord).mockRejectedValue(
      new APIError('record too big', 400, 'firehose'),
    )
    const f = useFirehose()
    await f.openDetail('stream-1')

    expect(await f.sendRecord('   ')).toBeNull()
    expect(mockToastError).toHaveBeenCalledWith('Record data is required')

    expect(await f.sendRecord('{"a":1}')).toBeNull()
    expect(mockToastError).toHaveBeenCalledWith('Failed to send record: record too big')
  })

  it('codeExamples returns AWS CLI, JavaScript, Python and Go tabs', () => {
    const f = useFirehose()
    const snippets = f.codeExamples.value
    expect(snippets).toHaveLength(4)
    expect(snippets.map((s) => s.language)).toEqual(['aws-cli', 'javascript', 'python', 'go'])
    const labels = snippets.map((s) => s.label)
    expect(labels).toEqual(['AWS CLI', 'JavaScript', 'Python', 'Go'])
    expect(labels).not.toContain('PutRecord')
    expect(labels).not.toContain('Verify in S3')
  })

  it('codeExamples snippets are non-empty and cover the full workflow', () => {
    const f = useFirehose()
    const byLang = Object.fromEntries(f.codeExamples.value.map((s) => [s.language, s.code]))

    for (const code of Object.values(byLang)) {
      expect(code.trim().length).toBeGreaterThan(0)
      expect(code).toContain('http://localhost:4566')
      expect(code).toContain('my-stream')
      expect(code).toContain('arn:aws:iam::000000000000:role/firehose-delivery-role')
      expect(code).toContain('arn:aws:s3:::my-bucket')
      expect(code).toContain('logs/')
      expect(code).toContain('300')
      expect(code).toContain('5')
    }

    // AWS CLI
    const cli = byLang['aws-cli']
    expect(cli).toContain('aws firehose list-delivery-streams --endpoint-url http://localhost:4566')
    expect(cli).toContain('aws firehose create-delivery-stream')
    expect(cli).toContain('aws firehose put-record')
    expect(cli).toContain('aws firehose describe-delivery-stream')
    expect(cli).toContain('aws firehose delete-delivery-stream')
    expect(cli).toContain('UNCOMPRESSED')

    // JavaScript (SDK v3)
    const js = byLang['javascript']
    expect(js).toContain('@aws-sdk/client-firehose')
    expect(js).toContain('FirehoseClient')
    expect(js).toContain('ListDeliveryStreamsCommand')
    expect(js).toContain('CreateDeliveryStreamCommand')
    expect(js).toContain('PutRecordCommand')
    expect(js).toContain('TextEncoder')
    expect(js).toContain('DescribeDeliveryStreamCommand')
    expect(js).toContain('DeleteDeliveryStreamCommand')
    expect(js).toContain("CompressionFormat: 'UNCOMPRESSED'")

    // Python (boto3)
    const py = byLang['python']
    expect(py).toContain("boto3.client(\n    'firehose'")
    expect(py).toContain('list_delivery_streams')
    expect(py).toContain('create_delivery_stream')
    expect(py).toContain('put_record')
    expect(py).toContain('base64.b64encode')
    expect(py).toContain('describe_delivery_stream')
    expect(py).toContain('delete_delivery_stream')
    expect(py).toContain("'CompressionFormat': 'UNCOMPRESSED'")

    // Go (SDK v2)
    const go = byLang['go']
    expect(go).toContain('aws-sdk-go-v2/service/firehose')
    expect(go).toContain('config.WithRegion("us-east-1")')
    expect(go).toContain('o.BaseEndpoint = aws.String("http://localhost:4566")')
    expect(go).toContain('ListDeliveryStreams')
    expect(go).toContain('CreateDeliveryStream')
    expect(go).toContain('PutRecord')
    expect(go).toContain('DescribeDeliveryStream')
    expect(go).toContain('DeleteDeliveryStream')
  })

  it('setupReloadWatcher returns reload trigger', () => {
    const f = useFirehose()
    expect(f.setupReloadWatcher()).toEqual({ value: 0 })
  })
})
