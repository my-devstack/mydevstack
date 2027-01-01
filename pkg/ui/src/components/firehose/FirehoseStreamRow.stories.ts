import type { Meta, StoryObj } from '@storybook/vue3'
import FirehoseStreamRow from './FirehoseStreamRow.vue'
import type { FirehoseStreamSummary } from '@/composables/useFirehose'

const activeStream: FirehoseStreamSummary = {
  DeliveryStreamName: 'my-stream',
  DeliveryStreamARN: 'arn:aws:firehose:us-east-1:000000000000:deliverystream/my-stream',
  DeliveryStreamStatus: 'ACTIVE',
  DeliveryStreamType: 'DirectPut',
  Destination: 's3://my-bucket/logs/',
  CreateTimestamp: 1700000000,
  DescribeError: '',
}

const meta: Meta<typeof FirehoseStreamRow> = {
  title: 'Services/Firehose/StreamRow',
  component: FirehoseStreamRow,
  tags: ['autodocs'],
  args: { stream: activeStream },
}

export default meta
type Story = StoryObj<typeof meta>

const render = (args: Record<string, unknown>) => ({
  components: { FirehoseStreamRow },
  setup: () => ({ args }),
  template: '<div class="w-full max-w-5xl p-4"><FirehoseStreamRow v-bind="args" /></div>',
})

export const Default: Story = { args: {}, render }

export const Loading: Story = {
  args: {
    stream: {
      ...activeStream,
      DeliveryStreamStatus: 'CREATING',
      Destination: '',
      DescribeError: '',
    },
  },
  render,
}

export const Empty: Story = {
  args: {
    stream: {
      ...activeStream,
      DeliveryStreamStatus: 'UNKNOWN',
      DeliveryStreamType: '',
      Destination: '',
      CreateTimestamp: null,
      DescribeError: '',
    },
  },
  render,
}

export const Error: Story = {
  args: {
    stream: {
      ...activeStream,
      DeliveryStreamStatus: 'UNKNOWN',
      DeliveryStreamType: '',
      Destination: '',
      CreateTimestamp: null,
      DescribeError: 'Failed to describe delivery stream',
    },
  },
  render,
}
