/**
 * Firehose composable
 * Holds list/detail state and all Firehose actions (create, delete, tags,
 * encryption, destination update, put record).
 * @module composables/useFirehose
 */

import { ref, computed } from 'vue'
import { useToast } from '@/composables/useToast'
import { useContentReload } from '@/composables/useContentReload'
import { APIError } from '@/api/client'
import * as firehoseApi from '@/api/services/firehose'
import type {
  FirehoseDeliveryStreamDescription,
  FirehoseExtendedS3DestinationUpdate,
  FirehoseTag,
} from '@/api/services/firehose'

/** IAM role assumed by Firehose to write into the destination bucket. */
export const FIREHOSE_ROLE_ARN = 'arn:aws:iam::000000000000:role/firehose-delivery-role'

export const COMPRESSION_FORMATS = [
  'UNCOMPRESSED',
  'GZIP',
  'ZIP',
  'Snappy',
  'HADOOP_SNAPPY',
] as const

export interface FirehoseStreamSummary {
  DeliveryStreamName: string
  DeliveryStreamARN: string
  DeliveryStreamStatus: string
  DeliveryStreamType: string
  /** Display form, e.g. `s3://bucket/prefix`. Empty when describe failed. */
  Destination: string
  CreateTimestamp: number | null
  /** Non-empty when the per-row describe call failed. */
  DescribeError: string
}

export interface FirehoseCreateForm {
  name: string
  bucket: string
  prefix: string
  intervalInSeconds: number
  sizeInMBs: number
  compression: string
  encryption: boolean
  tags: FirehoseTag[]
}

export interface FirehoseDestinationForm {
  bucket: string
  prefix: string
  intervalInSeconds: number
  sizeInMBs: number
  compression: string
}

export const STREAM_NAME_PATTERN = /^[a-zA-Z0-9_.-]{1,64}$/

export function emptyCreateForm(): FirehoseCreateForm {
  return {
    name: '',
    bucket: '',
    prefix: '',
    intervalInSeconds: 300,
    sizeInMBs: 5,
    compression: 'UNCOMPRESSED',
    encryption: false,
    tags: [],
  }
}

/** Extract a plain bucket name from either a bucket name or an S3 bucket ARN. */
export function bucketNameFromArn(bucketOrArn: string): string {
  if (!bucketOrArn) return ''
  const arnMatch = bucketOrArn.match(/^arn:aws[a-z-]*:s3:::(.+)$/)
  if (arnMatch) return arnMatch[1].replace(/\/.*$/, '')
  return bucketOrArn.replace(/^s3:\/\//, '').replace(/\/.*$/, '')
}

/** Normalize a bucket input (name or ARN) into an S3 bucket ARN. */
export function bucketArnFromInput(bucketOrArn: string): string {
  const trimmed = (bucketOrArn || '').trim()
  if (!trimmed) return ''
  if (trimmed.startsWith('arn:')) return trimmed
  return `arn:aws:s3:::${bucketNameFromArn(trimmed)}`
}

/** Display string for a stream destination, e.g. `s3://bucket/prefix`. */
export function formatDestination(
  description: FirehoseDeliveryStreamDescription | null | undefined,
): string {
  const dest = description?.Destinations?.[0]?.ExtendedS3DestinationDescription
  if (!dest) return ''
  const bucket = bucketNameFromArn(dest.BucketARN || '')
  if (!bucket) return ''
  const prefix = (dest.Prefix || '').replace(/^\//, '')
  return prefix ? `s3://${bucket}/${prefix}` : `s3://${bucket}`
}

/** Deterministic UTC timestamp formatting for epoch seconds. */
export function formatTimestamp(epochSeconds: number | null | undefined): string {
  if (epochSeconds === null || epochSeconds === undefined) return '—'
  const date = new Date(epochSeconds * 1000)
  if (Number.isNaN(date.getTime())) return '—'
  return `${date.toISOString().slice(0, 16).replace('T', ' ')} UTC`
}

/** Map a Firehose stream status to a StatusBadge status. */
export function statusBadgeStatus(status: string): 'active' | 'pending' | 'inactive' | 'error' {
  switch (status) {
    case 'ACTIVE':
      return 'active'
    case 'CREATING':
    case 'DELETING':
      return 'pending'
    case 'CREATING_FAILED':
    case 'DELETING_FAILED':
      return 'error'
    default:
      return 'inactive'
  }
}

/** User-friendly message from any thrown error. */
export function friendlyError(error: unknown): string {
  if (error instanceof APIError) return error.message
  if (error instanceof Error) return error.message
  return String(error)
}

export function useFirehose() {
  const toast = useToast()
  const { reloadTrigger } = useContentReload()

  // List state
  const streams = ref<FirehoseStreamSummary[]>([])
  const isLoading = ref(false)
  const errorMessage = ref('')

  // Modal state
  const showCreateModal = ref(false)
  const showDetailModal = ref(false)
  const showDeleteModal = ref(false)

  // Action loading
  const createLoading = ref(false)
  const detailLoading = ref(false)
  const actionLoading = ref(false)

  // Selected stream
  const selectedName = ref('')
  const selectedDescription = ref<FirehoseDeliveryStreamDescription | null>(null)
  const selectedTags = ref<FirehoseTag[]>([])
  const detailError = ref('')
  const streamToDelete = ref<FirehoseStreamSummary | null>(null)

  // Last put-record result
  const lastRecordId = ref('')

  // Computed
  const streamCount = computed(() => streams.value.length)

  const selectedDestination = computed<FirehoseExtendedS3DestinationUpdate | null>(
    () => selectedDescription.value?.Destinations?.[0]?.ExtendedS3DestinationDescription ?? null,
  )

  const encryptionEnabled = computed(
    () => selectedDescription.value?.DeliveryStreamEncryptionConfiguration?.Status === 'ENABLED',
  )

  const encryptionStatus = computed(
    () => selectedDescription.value?.DeliveryStreamEncryptionConfiguration?.Status || 'DISABLED',
  )

  // Helpers
  function toSummary(name: string, desc: FirehoseDeliveryStreamDescription | null): FirehoseStreamSummary {
    return {
      DeliveryStreamName: desc?.DeliveryStreamName || name,
      DeliveryStreamARN: desc?.DeliveryStreamARN || '',
      DeliveryStreamStatus: desc?.DeliveryStreamStatus || 'UNKNOWN',
      DeliveryStreamType: desc?.DeliveryStreamType || '',
      Destination: formatDestination(desc),
      CreateTimestamp: desc?.CreateTimestamp ?? null,
      DescribeError: '',
    }
  }

  function failedSummary(name: string, message: string): FirehoseStreamSummary {
    return {
      DeliveryStreamName: name,
      DeliveryStreamARN: '',
      DeliveryStreamStatus: 'UNKNOWN',
      DeliveryStreamType: '',
      Destination: '',
      CreateTimestamp: null,
      DescribeError: message,
    }
  }

  // API functions
  async function loadStreams() {
    isLoading.value = true
    errorMessage.value = ''
    try {
      const result = await firehoseApi.listDeliveryStreams({ limit: 100 })
      const names = result.DeliveryStreamNames || []

      const summaries = await Promise.all(
        names.map(async (name) => {
          try {
            const described = await firehoseApi.describeDeliveryStream(name)
            return toSummary(name, described.DeliveryStreamDescription ?? null)
          } catch (error) {
            return failedSummary(name, friendlyError(error))
          }
        }),
      )

      streams.value = summaries
    } catch (error) {
      errorMessage.value = friendlyError(error)
      streams.value = []
    } finally {
      isLoading.value = false
    }
  }

  async function describeSelected() {
    if (!selectedName.value) return
    detailLoading.value = true
    detailError.value = ''
    try {
      const described = await firehoseApi.describeDeliveryStream(selectedName.value)
      selectedDescription.value = described.DeliveryStreamDescription ?? null
    } catch (error) {
      detailError.value = friendlyError(error)
      selectedDescription.value = null
    } finally {
      detailLoading.value = false
    }
  }

  async function loadSelectedTags() {
    if (!selectedName.value) return
    try {
      const result = await firehoseApi.listTagsForDeliveryStream(selectedName.value)
      selectedTags.value = result.Tags || []
    } catch {
      selectedTags.value = []
    }
  }

  async function refreshDetail() {
    await describeSelected()
    await loadSelectedTags()
  }

  async function openDetail(stream: FirehoseStreamSummary | string) {
    const name = typeof stream === 'string' ? stream : stream.DeliveryStreamName
    selectedName.value = name
    selectedDescription.value = null
    selectedTags.value = []
    detailError.value = ''
    lastRecordId.value = ''
    showDetailModal.value = true
    await refreshDetail()
  }

  function closeDetail() {
    showDetailModal.value = false
    selectedName.value = ''
    selectedDescription.value = null
    selectedTags.value = []
    detailError.value = ''
    lastRecordId.value = ''
  }

  function validateCreateForm(form: FirehoseCreateForm): string | null {
    if (!form.name) return 'Delivery stream name is required'
    if (!STREAM_NAME_PATTERN.test(form.name)) {
      return 'Delivery stream name must be 1-64 characters: letters, numbers, hyphens, underscores or dots'
    }
    if (!form.bucket.trim()) return 'S3 bucket is required'
    if (Number.isNaN(form.sizeInMBs) || form.sizeInMBs < 1 || form.sizeInMBs > 128) {
      return 'Buffering size must be between 1 and 128 MiB'
    }
    if (Number.isNaN(form.intervalInSeconds) || form.intervalInSeconds < 0 || form.intervalInSeconds > 900) {
      return 'Buffering interval must be between 0 and 900 seconds'
    }
    return null
  }

  async function createStream(form: FirehoseCreateForm): Promise<boolean> {
    const validationError = validateCreateForm(form)
    if (validationError) {
      toast.error(validationError)
      return false
    }

    createLoading.value = true
    try {
      const tags = form.tags.filter((t) => t.Key.trim().length > 0)
      const input: firehoseApi.FirehoseCreateDeliveryStreamInput = {
        DeliveryStreamName: form.name.trim(),
        DeliveryStreamType: 'DirectPut',
        ExtendedS3DestinationConfiguration: {
          RoleARN: FIREHOSE_ROLE_ARN,
          BucketARN: bucketArnFromInput(form.bucket),
          ...(form.prefix ? { Prefix: form.prefix } : {}),
          BufferingHints: {
            SizeInMBs: Number(form.sizeInMBs),
            IntervalInSeconds: Number(form.intervalInSeconds),
          },
          CompressionFormat: form.compression,
        },
        ...(form.encryption
          ? { DeliveryStreamEncryptionConfigurationInput: { KeyType: 'AWS_OWNED_CMK' as const } }
          : {}),
        ...(tags.length > 0 ? { Tags: tags } : {}),
      }

      await firehoseApi.createDeliveryStream(input)
      toast.success(`Delivery stream ${form.name.trim()} is being created`)
      showCreateModal.value = false
      await loadStreams()
      return true
    } catch (error) {
      toast.error(`Failed to create delivery stream: ${friendlyError(error)}`)
      return false
    } finally {
      createLoading.value = false
    }
  }

  function openDeleteModal(stream: FirehoseStreamSummary) {
    streamToDelete.value = stream
    showDeleteModal.value = true
  }

  async function confirmDeleteStream() {
    if (!streamToDelete.value) return
    const name = streamToDelete.value.DeliveryStreamName
    actionLoading.value = true
    try {
      await firehoseApi.deleteDeliveryStream(name)
      toast.success(`Delivery stream ${name} is being deleted`)
      showDeleteModal.value = false
      streamToDelete.value = null
      if (selectedName.value === name) closeDetail()
      await loadStreams()
    } catch (error) {
      toast.error(`Failed to delete delivery stream: ${friendlyError(error)}`)
    } finally {
      actionLoading.value = false
    }
  }

  async function updateDestination(form: FirehoseDestinationForm): Promise<boolean> {
    if (!selectedName.value) return false
    const bucket = bucketArnFromInput(form.bucket)
    if (!bucket) {
      toast.error('S3 bucket is required')
      return false
    }
    actionLoading.value = true
    try {
      const current = selectedDescription.value
      await firehoseApi.updateDestination(selectedName.value, {
        CurrentDeliveryStreamVersionId: current?.VersionId,
        DestinationId: current?.Destinations?.[0]?.DestinationId,
        ExtendedS3DestinationUpdate: {
          BucketARN: bucket,
          Prefix: form.prefix,
          BufferingHints: {
            SizeInMBs: Number(form.sizeInMBs),
            IntervalInSeconds: Number(form.intervalInSeconds),
          },
          CompressionFormat: form.compression,
        },
      })
      toast.success('Destination updated')
      await refreshDetail()
      await loadStreams()
      return true
    } catch (error) {
      toast.error(`Failed to update destination: ${friendlyError(error)}`)
      return false
    } finally {
      actionLoading.value = false
    }
  }

  async function startEncryption(keyType: 'AWS_OWNED_CMK' | 'CUSTOMER_MANAGED_CMK' = 'AWS_OWNED_CMK'): Promise<boolean> {
    if (!selectedName.value) return false
    actionLoading.value = true
    try {
      await firehoseApi.startDeliveryStreamEncryption(selectedName.value, { KeyType: keyType })
      toast.success('Encryption started')
      await refreshDetail()
      await loadStreams()
      return true
    } catch (error) {
      toast.error(`Failed to start encryption: ${friendlyError(error)}`)
      return false
    } finally {
      actionLoading.value = false
    }
  }

  async function stopEncryption(): Promise<boolean> {
    if (!selectedName.value) return false
    actionLoading.value = true
    try {
      await firehoseApi.stopDeliveryStreamEncryption(selectedName.value)
      toast.success('Encryption stopped')
      await refreshDetail()
      await loadStreams()
      return true
    } catch (error) {
      toast.error(`Failed to stop encryption: ${friendlyError(error)}`)
      return false
    } finally {
      actionLoading.value = false
    }
  }

  async function addTags(tags: FirehoseTag[]): Promise<boolean> {
    if (!selectedName.value || tags.length === 0) return false
    actionLoading.value = true
    try {
      await firehoseApi.tagDeliveryStream(selectedName.value, tags)
      toast.success('Tags added')
      await loadSelectedTags()
      return true
    } catch (error) {
      toast.error(`Failed to add tags: ${friendlyError(error)}`)
      return false
    } finally {
      actionLoading.value = false
    }
  }

  async function removeTag(key: string): Promise<boolean> {
    if (!selectedName.value || !key) return false
    actionLoading.value = true
    try {
      await firehoseApi.untagDeliveryStream(selectedName.value, [key])
      toast.success(`Tag ${key} removed`)
      await loadSelectedTags()
      return true
    } catch (error) {
      toast.error(`Failed to remove tag: ${friendlyError(error)}`)
      return false
    } finally {
      actionLoading.value = false
    }
  }

  async function sendRecord(data: string): Promise<string | null> {
    if (!selectedName.value) return null
    const payload = (data || '').trim()
    if (!payload) {
      toast.error('Record data is required')
      return null
    }
    try {
      JSON.parse(payload)
    } catch {
      toast.error('Record data must be valid JSON')
      return null
    }
    actionLoading.value = true
    try {
      const result = await firehoseApi.putRecord(selectedName.value, payload)
      lastRecordId.value = result.RecordId || ''
      toast.success(
        result.RecordId ? `Record sent (RecordId: ${result.RecordId})` : 'Record sent',
      )
      return result.RecordId || ''
    } catch (error) {
      toast.error(`Failed to send record: ${friendlyError(error)}`)
      return null
    } finally {
      actionLoading.value = false
    }
  }

  function setupReloadWatcher() {
    return reloadTrigger
  }

  // Usage examples — one Firehose workflow per language, same steps everywhere
  const codeExamples = computed(() => [
    {
      language: 'aws-cli',
      label: 'AWS CLI',
      code: `# List delivery streams
aws firehose list-delivery-streams --endpoint-url http://localhost:4566

# Create a DirectPut stream to S3
aws firehose create-delivery-stream \\
  --delivery-stream-name my-stream \\
  --delivery-stream-type DirectPut \\
  --extended-s3-destination-configuration '{
    "RoleARN": "arn:aws:iam::000000000000:role/firehose-delivery-role",
    "BucketARN": "arn:aws:s3:::my-bucket",
    "Prefix": "logs/",
    "BufferingHints": {"SizeInMBs": 5, "IntervalInSeconds": 300},
    "CompressionFormat": "UNCOMPRESSED"
  }' \\
  --endpoint-url http://localhost:4566

# Put a record (Data is base64 of {"hello":"world"})
aws firehose put-record \\
  --delivery-stream-name my-stream \\
  --record '{"Data": "eyJoZWxsbyI6IndvcmxkIn0="}' \\
  --endpoint-url http://localhost:4566

# Describe / delete
aws firehose describe-delivery-stream --delivery-stream-name my-stream --endpoint-url http://localhost:4566
aws firehose delete-delivery-stream --delivery-stream-name my-stream --endpoint-url http://localhost:4566`,
    },
    {
      language: 'javascript',
      label: 'JavaScript',
      code: `// Using AWS SDK v3
import {
  FirehoseClient,
  ListDeliveryStreamsCommand,
  CreateDeliveryStreamCommand,
  PutRecordCommand,
  DescribeDeliveryStreamCommand,
  DeleteDeliveryStreamCommand,
} from "@aws-sdk/client-firehose";

const client = new FirehoseClient({
  region: 'us-east-1',
  endpoint: 'http://localhost:4566',
  credentials: { accessKeyId: 'test', secretAccessKey: 'test' },
});

// List delivery streams
await client.send(new ListDeliveryStreamsCommand({}));

// Create a DirectPut stream to S3
await client.send(new CreateDeliveryStreamCommand({
  DeliveryStreamName: 'my-stream',
  DeliveryStreamType: 'DirectPut',
  ExtendedS3DestinationConfiguration: {
    RoleARN: 'arn:aws:iam::000000000000:role/firehose-delivery-role',
    BucketARN: 'arn:aws:s3:::my-bucket',
    Prefix: 'logs/',
    BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
    CompressionFormat: 'UNCOMPRESSED',
  },
}));

// Put record
const result = await client.send(new PutRecordCommand({
  DeliveryStreamName: 'my-stream',
  Record: { Data: new TextEncoder().encode(JSON.stringify({ hello: 'world' })) },
}));
console.log(result.RecordId);

// Describe / delete
await client.send(new DescribeDeliveryStreamCommand({ DeliveryStreamName: 'my-stream' }));
await client.send(new DeleteDeliveryStreamCommand({ DeliveryStreamName: 'my-stream' }));`,
    },
    {
      language: 'python',
      label: 'Python',
      code: `# Using boto3
import base64
import boto3

client = boto3.client(
    'firehose',
    region_name='us-east-1',
    endpoint_url='http://localhost:4566',
    aws_access_key_id='test',
    aws_secret_access_key='test',
)

# List delivery streams
client.list_delivery_streams()

# Create a DirectPut stream to S3
client.create_delivery_stream(
    DeliveryStreamName='my-stream',
    DeliveryStreamType='DirectPut',
    ExtendedS3DestinationConfiguration={
        'RoleARN': 'arn:aws:iam::000000000000:role/firehose-delivery-role',
        'BucketARN': 'arn:aws:s3:::my-bucket',
        'Prefix': 'logs/',
        'BufferingHints': {'SizeInMBs': 5, 'IntervalInSeconds': 300},
        'CompressionFormat': 'UNCOMPRESSED',
    },
)

# Put record
response = client.put_record(
    DeliveryStreamName='my-stream',
    Record={'Data': base64.b64encode(b'{"hello": "world"}')},
)
print(response['RecordId'])

# Describe / delete
client.describe_delivery_stream(DeliveryStreamName='my-stream')
client.delete_delivery_stream(DeliveryStreamName='my-stream')`,
    },
    {
      language: 'go',
      label: 'Go',
      code: `// Using AWS SDK for Go v2
import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/firehose"
    "github.com/aws/aws-sdk-go-v2/service/firehose/types"
)

cfg, _ := config.LoadDefaultConfig(context.Background(),
    config.WithRegion("us-east-1"),
)

client := firehose.NewFromConfig(cfg, func(o *firehose.Options) {
    o.BaseEndpoint = aws.String("http://localhost:4566")
})

// List delivery streams
streams, _ := client.ListDeliveryStreams(context.Background(), &firehose.ListDeliveryStreamsInput{})
fmt.Println(streams.DeliveryStreamNames)

// Create a DirectPut stream to S3
client.CreateDeliveryStream(context.Background(), &firehose.CreateDeliveryStreamInput{
    DeliveryStreamName: aws.String("my-stream"),
    DeliveryStreamType: types.DeliveryStreamTypeDirectPut,
    ExtendedS3DestinationConfiguration: &types.ExtendedS3DestinationConfiguration{
        RoleARN:   aws.String("arn:aws:iam::000000000000:role/firehose-delivery-role"),
        BucketARN: aws.String("arn:aws:s3:::my-bucket"),
        Prefix:    aws.String("logs/"),
        BufferingHints: &types.BufferingHints{
            SizeInMBs:         aws.Int32(5),
            IntervalInSeconds: aws.Int32(300),
        },
        CompressionFormat: types.CompressionFormatUncompressed,
    },
})

// Put record
data, _ := json.Marshal(map[string]string{"hello": "world"})
res, _ := client.PutRecord(context.Background(), &firehose.PutRecordInput{
    DeliveryStreamName: aws.String("my-stream"),
    Record:             &types.Record{Data: data},
})
fmt.Println(res.RecordId)

// Describe / delete
client.DescribeDeliveryStream(context.Background(), &firehose.DescribeDeliveryStreamInput{
    DeliveryStreamName: aws.String("my-stream"),
})
client.DeleteDeliveryStream(context.Background(), &firehose.DeleteDeliveryStreamInput{
    DeliveryStreamName: aws.String("my-stream"),
})`,
    },
  ])

  return {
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
    streamCount,
    selectedDestination,
    encryptionEnabled,
    encryptionStatus,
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

    // helpers
    statusBadgeStatus,
    formatDestination,
    formatTimestamp,
    friendlyError,
  }
}
