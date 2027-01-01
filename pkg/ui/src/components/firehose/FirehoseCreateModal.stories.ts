import type { Meta, StoryObj } from '@storybook/vue3'
import FirehoseCreateModal from './FirehoseCreateModal.vue'

const meta: Meta<typeof FirehoseCreateModal> = {
  title: 'Services/Firehose/CreateModal',
  component: FirehoseCreateModal,
  tags: ['autodocs'],
  argTypes: {
    open: { control: 'boolean' },
    isLoading: { control: 'boolean' },
  },
  args: { open: true, isLoading: false },
}

export default meta
type Story = StoryObj<typeof meta>

const render = (args: Record<string, unknown>) => ({
  components: { FirehoseCreateModal },
  setup: () => ({ args }),
  template: '<div class="h-[700px]"><FirehoseCreateModal v-bind="args" /></div>',
})

export const Default: Story = { args: { open: true }, render }
export const Loading: Story = { args: { open: true, isLoading: true }, render }
export const Empty: Story = { args: { open: true, isLoading: false }, render }
export const Error: Story = {
  args: { open: true, isLoading: false },
  render,
  parameters: { docs: { description: { story: 'Validation errors render under the name and bucket fields.' } } },
}
export const Closed: Story = { args: { open: false }, render }
