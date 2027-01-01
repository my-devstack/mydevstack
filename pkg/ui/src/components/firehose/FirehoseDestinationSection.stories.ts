import type { Meta, StoryObj } from '@storybook/vue3'
import FirehoseDestinationSection from './FirehoseDestinationSection.vue'

const destination = {
  RoleARN: 'arn:aws:iam::000000000000:role/firehose-delivery-role',
  BucketARN: 'arn:aws:s3:::my-bucket',
  Prefix: 'logs/',
  CompressionFormat: 'UNCOMPRESSED',
  BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
}

const meta: Meta<typeof FirehoseDestinationSection> = {
  title: 'Services/Firehose/DestinationSection',
  component: FirehoseDestinationSection,
  tags: ['autodocs'],
  argTypes: { loading: { control: 'boolean' } },
  args: { destination, loading: false },
}

export default meta
type Story = StoryObj<typeof meta>

const render = (args: Record<string, unknown>) => ({
  components: { FirehoseDestinationSection },
  setup: () => ({ args }),
  template: '<div class="w-full max-w-2xl p-4"><FirehoseDestinationSection v-bind="args" /></div>',
})

export const Default: Story = { args: {}, render }
export const Loading: Story = { args: { loading: true }, render }
export const Empty: Story = { args: { destination: null }, render }
export const Error: Story = { args: { destination: null, loading: false }, render }
