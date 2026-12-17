import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const settingsState = vi.hoisted(() => ({ darkMode: false }))

vi.mock('@/stores/settings', () => ({
  useSettingsStore: () => settingsState,
}))

import ApiDocs from './ApiDocs.vue'

const viewerStub = {
  name: 'OpenApiViewer',
  props: ['spec', 'parseError', 'dark'],
  template: '<div data-testid="openapi-viewer-stub">{{ spec?.info?.title }}</div>',
}

describe('ApiDocs view', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    settingsState.darkMode = false
  })

  it('renders the page heading without the removed description', () => {
    const wrapper = mount(ApiDocs, {
      global: { stubs: { OpenApiViewer: viewerStub } },
    })

    expect(wrapper.find('[data-testid="api-docs-view"]').exists()).toBe(true)
    expect(wrapper.find('h1').text()).toBe('API Docs')
    expect(wrapper.find('header p').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('OpenAPI reference rendered')
    expect(wrapper.text()).not.toContain('pkg/api/openapi.yaml')
    wrapper.unmount()
  })

  it('parses the committed spec bundle and passes it to OpenApiViewer', () => {
    const wrapper = mount(ApiDocs, {
      global: { stubs: { OpenApiViewer: viewerStub } },
    })

    const viewer = wrapper.findComponent({ name: 'OpenApiViewer' })
    const spec = viewer.props('spec')

    expect(viewer.props('parseError')).toBeNull()
    expect(spec).toBeTruthy()
    expect(spec.openapi).toBe('3.0.0')
    expect(spec.info.title).toBe('MyDevStack AWS Proxy API')
    expect(spec.info.version).toBe('1.18.0')
    expect(Object.keys(spec.paths).length).toBeGreaterThan(0)
    expect(viewer.props('dark')).toBe(false)
    expect(wrapper.find('[data-testid="openapi-viewer-stub"]').text()).toBe('MyDevStack AWS Proxy API')
    wrapper.unmount()
  })

  it('passes dark theme from settings store', () => {
    settingsState.darkMode = true
    const wrapper = mount(ApiDocs, {
      global: { stubs: { OpenApiViewer: viewerStub } },
    })

    expect(wrapper.findComponent({ name: 'OpenApiViewer' }).props('dark')).toBe(true)
    wrapper.unmount()
  })
})
