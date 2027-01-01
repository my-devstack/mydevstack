import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import SQSCreateQueueModal from './SQSCreateQueueModal.vue'

const modalStub = {
  template: '<div v-if="open" data-testid="modal">{{title}}<slot /><slot name="footer" /></div>',
  props: ['open', 'title', 'size'],
  emits: ['update:open', 'close'],
}
const buttonStub = {
  template: '<button :disabled="disabled" :data-loading="loading" @click="$emit(\'click\')"><slot /></button>',
  props: ['variant', 'loading', 'disabled', 'mutating'],
  emits: ['click'],
}
const formInputStub = {
  template: '<label class="form-input">{{label}}<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)"></label>',
  props: ['modelValue', 'label', 'type', 'placeholder', 'required'],
  emits: ['update:modelValue'],
}

const stubs = { Modal: modalStub, Button: buttonStub, FormInput: formInputStub }

const mountModal = (open = true, loading = false) =>
  mount(SQSCreateQueueModal, {
    props: { open, loading },
    global: { stubs },
  })

describe('SQSCreateQueueModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // v-if mount pattern: modal is mounted already open, so the watcher must be
  // `{ immediate: true }` to seed defaults on mount.
  it('seeds empty queue name and unchecked FIFO when mounted with open=true', () => {
    const wrapper = mountModal(true)
    const input = wrapper.find('input[type="text"], .form-input input')
    const fifo = wrapper.find('input[type="checkbox"]')
    expect((input.element as HTMLInputElement).value).toBe('')
    expect((fifo.element as HTMLInputElement).checked).toBe(false)
  })

  it('renders modal when mounted with open=true', () => {
    const wrapper = mountModal(true)
    expect(wrapper.find('[data-testid="modal"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Create Queue')
  })

  it('does not render modal content when open=false', () => {
    const wrapper = mountModal(false)
    expect(wrapper.find('[data-testid="modal"]').exists()).toBe(false)
  })

  it('resets queue name and FIFO when reopened after editing', async () => {
    const wrapper = mountModal(true)
    const input = wrapper.find('.form-input input')
    await input.setValue('my-queue-name')
    const fifo = wrapper.find('input[type="checkbox"]')
    await fifo.setValue(true)
    expect((input.element as HTMLInputElement).value).toBe('my-queue-name')
    expect((fifo.element as HTMLInputElement).checked).toBe(true)

    await wrapper.setProps({ open: false })
    await wrapper.setProps({ open: true })

    expect((wrapper.find('.form-input input').element as HTMLInputElement).value).toBe('')
    expect((wrapper.find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(false)
  })

  it('emits create with trimmed name and FIFO flag', async () => {
    const wrapper = mountModal(true)
    await wrapper.find('.form-input input').setValue('  my-fifo-queue.fifo  ')
    await wrapper.find('input[type="checkbox"]').setValue(true)
    const createBtn = wrapper.findAll('button').find(b => b.text().includes('Create'))!
    await createBtn.trigger('click')
    expect(wrapper.emitted('create')![0]).toEqual(['my-fifo-queue.fifo', true])
  })

  it('does not emit create when queue name is blank', async () => {
    const wrapper = mountModal(true)
    await wrapper.find('.form-input input').setValue('   ')
    const createBtn = wrapper.findAll('button').find(b => b.text().includes('Create'))!
    await createBtn.trigger('click')
    expect(wrapper.emitted('create')).toBeUndefined()
  })

  it('emits update:open false on cancel', async () => {
    const wrapper = mountModal(true)
    const cancelBtn = wrapper.findAll('button').find(b => b.text().includes('Cancel'))!
    await cancelBtn.trigger('click')
    expect(wrapper.emitted('update:open')![0]).toEqual([false])
  })
})
