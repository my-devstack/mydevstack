import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useConnectionStatus } from '@/composables/useConnectionStatus'
import { SERVICE_COLORS } from '@/types/serviceRegistry'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('@/composables/useConnectionStatus', async () => {
  const { ref } = await import('vue')
  return {
    useConnectionStatus: () => ({
      status: ref({
        isConnected: true,
        endpoint: 'http://localhost:4566',
        lastChecked: new Date(),
      }),
      checkConnection: vi.fn().mockResolvedValue({
        isConnected: true,
        endpoint: 'http://localhost:4566',
      }),
    }),
  }
})

vi.mock('@/composables/useServiceRegistry', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/composables/useServiceRegistry')>()
  const { ref } = await import('vue')
  return {
    ...actual,
    useServiceRegistry: () => ({
      quickStats: [
        { name: 'S3 Buckets', value: 5, icon: 'ArchiveBoxIcon', route: '/services/s3', serviceId: 's3', loading: false, color: 'text-orange-500', bgColor: 'bg-orange-500' },
        { name: 'Lambda Functions', value: 3, icon: 'BoltIcon', route: '/services/lambda', serviceId: 'lambda', loading: false, color: 'text-yellow-500', bgColor: 'bg-yellow-500' },
        { name: 'Firehose Delivery Streams', value: 2, icon: 'WaveformIcon', route: '/services/firehose', serviceId: 'firehose', loading: false, color: 'text-orange-500', bgColor: 'bg-orange-500' },
      ],
      allServices: [
        { id: 's3', name: 'S3', icon: 'ArchiveBoxIcon', count: 5, status: 'healthy', loading: false, color: 'text-orange-500', bgColor: 'bg-orange-500' },
        { id: 'lambda', name: 'Lambda', icon: 'BoltIcon', count: 3, status: 'healthy', loading: false, color: 'text-yellow-500', bgColor: 'bg-yellow-500' },
        { id: 'firehose', name: 'Firehose Delivery Streams', icon: 'WaveformIcon', count: 2, status: 'healthy', loading: false, color: 'text-orange-500', bgColor: 'bg-orange-500' },
      ],
      isLoading: ref(false),
      lastChecked: ref(new Date()),
      fetchStats: vi.fn().mockResolvedValue(undefined),
    }),
  }
})

import Dashboard from './Dashboard.vue'

const mountDashboard = () =>
  mount(Dashboard, {
    global: {
      stubs: {
        RouterLink: { template: '<a><slot /></a>' },
      },
    },
  })

describe('Dashboard integration', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('should import useServiceRegistry composable', async () => {
    const { useServiceRegistry } = await import('@/composables/useServiceRegistry')
    expect(useServiceRegistry).toBeDefined()
  })

  it('should import useConnectionStatus composable', async () => {
    const { useConnectionStatus } = await import('@/composables/useConnectionStatus')
    expect(useConnectionStatus).toBeDefined()
  })

  it('should import service types', async () => {
    const { determineStatus } = await import('@/types/serviceRegistry')
    expect(SERVICE_COLORS).toBeDefined()
    expect(determineStatus).toBeDefined()
    expect(determineStatus(0)).toBe('healthy')
    expect(determineStatus(5)).toBe('healthy')
    expect(determineStatus(0, true)).toBe('error')
  })

  it('should export SERVICE_COLORS from useServiceRegistry', async () => {
    const { SERVICE_COLORS: exportedColors } = await import('@/composables/useServiceRegistry')
    expect(exportedColors).toBeDefined()
    expect(exportedColors.s3).toBeDefined()
    expect(exportedColors.lambda).toBeDefined()
  })

  it('should have SERVICE_COLORS with correct structure', async () => {
    expect(SERVICE_COLORS.s3).toEqual({ text: 'text-orange-500', bg: 'bg-orange-500' })
    expect(SERVICE_COLORS.lambda).toEqual({ text: 'text-yellow-500', bg: 'bg-yellow-500' })
    expect(SERVICE_COLORS.dynamodb).toEqual({ text: 'text-blue-500', bg: 'bg-blue-500' })
  })

  it('should have icon constants in SERVICE_COLORS', () => {
    expect(SERVICE_COLORS).toHaveProperty('s3')
    expect(SERVICE_COLORS).toHaveProperty('lambda')
    expect(SERVICE_COLORS).toHaveProperty('dynamodb')
    expect(SERVICE_COLORS).toHaveProperty('sqs')
    expect(SERVICE_COLORS).toHaveProperty('sns')
    expect(SERVICE_COLORS).toHaveProperty('iam')
    expect(SERVICE_COLORS).toHaveProperty('firehose')
  })
})

describe('Dashboard rendering', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('renders Firehose in quick stats', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    const cards = wrapper.findAll('div.group')
    const firehoseCard = cards.find(card => card.text().includes('Firehose Delivery Streams'))
    expect(firehoseCard).toBeDefined()
    expect(firehoseCard!.text()).toContain('Firehose Delivery Streams')
    expect(firehoseCard!.text()).toContain('2')
  })

  it('renders dedicated Firehose SVG icon in quick stats (not generic fallback)', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    const cards = wrapper.findAll('div.group')
    const firehoseCard = cards.find(card => card.text().includes('Firehose Delivery Streams'))
    expect(firehoseCard).toBeDefined()
    // Heroicons SignalIcon path used for Firehose key
    expect(firehoseCard!.html()).toContain('M9.348 14.652')
    // Generic cube fallback must not be used
    expect(firehoseCard!.html()).not.toContain('M21 7.5l-9-5.25L3 7.5')
  })

  it('resolves lowercase serviceId icons against PascalCase icon keys', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    const cards = wrapper.findAll('div.group')
    const s3Card = cards.find(card => card.text().includes('S3 Buckets'))
    expect(s3Card).toBeDefined()
    expect(s3Card!.html()).toContain('M2.25 15a4.5 4.5 0 004.5 4.5H18')
    expect(s3Card!.html()).not.toContain('M21 7.5l-9-5.25L3 7.5')
  })

  it('renders Firehose in All Services list', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    const headings = wrapper.findAll('h3')
    const allServicesHeading = headings.find(h => h.text() === 'All Services')
    expect(allServicesHeading).toBeDefined()
    const allServicesSection = allServicesHeading!.element.parentElement!
    const rows = Array.from(allServicesSection.querySelectorAll('span.text-sm'))
    const firehoseRow = rows.find(row => row.textContent?.trim() === 'Firehose Delivery Streams')
    expect(firehoseRow).toBeDefined()
    expect(allServicesSection.textContent).toContain('Firehose Delivery Streams')
  })
})
