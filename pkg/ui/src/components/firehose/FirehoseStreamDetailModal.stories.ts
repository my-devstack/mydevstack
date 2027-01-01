import type { Meta, StoryObj } from '@storybook/vue3'
import FirehoseStreamDetailModal from './FirehoseStreamDetailModal.vue'
import type { FirehoseDeliveryStreamDescription } from '@/api/services/firehose'

const description: FirehoseDeliveryStreamDescription = {
  DeliveryStreamName: 'my-stream',
  DeliveryStreamARN: 'arn:aws:firehose:us-east-1:000000000000:deliverystream/my-stream',
  DeliveryStreamStatus: 'ACTIVE',
  DeliveryStreamType: 'DirectPut',
  VersionId: '1',
  CreateTimestamp: 1700000000,
  Destinations: [
    {
      DestinationId: 'destinationId-000000000001',
      ExtendedS3DestinationDescription: {
        RoleARN: 'arn:aws:iam::000000000000:role/firehose-delivery-role',
        BucketARN: 'arn:aws:s3:::my-bucket',
        Prefix: 'logs/',
        CompressionFormat: 'UNCOMPRESSED',
        BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
      },
    },
  ],
  DeliveryStreamEncryptionConfiguration: { Status: 'DISABLED' },
}

const meta: Meta<typeof FirehoseStreamDetailModal> = {
  title: 'Services/Firehose/StreamDetailModal',
  component: FirehoseStreamDetailModal,
  tags: ['autodocs'],
  argTypes: {
    open: { control: 'boolean' },
    loading: { control: 'boolean' },
    actionLoading: { control: 'boolean' },
  },
  args: {
    open: true,
    streamName: 'my-stream',
    description,
    tags: [{ Key: 'env', Value: 'dev' }],
    loading: false,
    actionLoading: false,
    error: '',
    lastRecordId: '',
  },
}

export default meta
type Story = StoryObj<typeof meta>

const render = (args: Record<string, unknown>) => ({
  components: { FirehoseStreamDetailModal },
  setup: () => ({ args }),
  template: '<div class="h-[900px]"><FirehoseStreamDetailModal v-bind="args" /></div>',
})

export const Default: Story = { args: {}, render }

export const Loading: Story = {
  args: { description: null, loading: true },
  render,
}

export const Empty: Story = {
  args: {
    description: { ...description, Destinations: [], DeliveryStreamEncryptionConfiguration: { Status: 'DISABLED' } },
    tags: [],
  },
  render,
}

export const Error: Story = {
  args: { description: null, error: 'Failed to describe delivery stream' },
  render,
}

export const EncryptionEnabled: Story = {
  args: {
    description: {
      ...description,
      DeliveryStreamEncryptionConfiguration: { Status: 'ENABLED', KeyType: 'AWS_OWNED_CMK' },
    },
  },
  render,
}
