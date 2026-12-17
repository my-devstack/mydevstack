import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import S3VersionsList from './S3VersionsList.vue'

const versions = [
  {
    Key: 'a.txt',
    VersionId: 'v2',
    IsLatest: true,
    LastModified: '2024-01-02T00:00:00Z',
    ETag: 'etag2',
    Size: 1024,
    StorageClass: 'STANDARD',
  },
  {
    Key: 'a.txt',
    VersionId: 'v1',
    IsLatest: false,
    LastModified: '2024-01-01T00:00:00Z',
    ETag: 'etag1',
    Size: 512,
    StorageClass: 'STANDARD',
  },
]

const deleteMarkers = [
  {
    Key: 'b.txt',
    VersionId: 'dm1',
    IsLatest: true,
    LastModified: '2024-01-03T00:00:00Z',
  },
]

describe('S3VersionsList', () => {
  it('renders version rows with key, version id, badges, size and last modified', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions,
        deleteMarkers: [],
        bucketName: 'test-bucket',
      },
    })

    const rows = wrapper.findAll('[data-testid="version-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('a.txt')
    expect(rows[0].text()).toContain('v2')
    expect(rows[0].text()).toContain('1 KB')
    expect(rows[0].find('[data-testid="badge-latest"]').exists()).toBe(true)
    expect(rows[0].find('[data-testid="badge-latest"]').text()).toBe('Latest')
    expect(rows[1].text()).toContain('v1')
    expect(rows[1].text()).toContain('512 B')
    expect(rows[1].find('[data-testid="badge-latest"]').exists()).toBe(false)
    expect(rows[1].find('[data-testid="badge-delete-marker"]').exists()).toBe(false)
  })

  it('renders delete marker rows distinctly with Delete marker badge', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions,
        deleteMarkers,
        bucketName: 'test-bucket',
      },
    })

    const markerRows = wrapper.findAll('[data-testid="delete-marker-row"]')
    expect(markerRows).toHaveLength(1)
    expect(markerRows[0].classes()).toContain('bg-red-50')
    expect(markerRows[0].text()).toContain('b.txt')
    expect(markerRows[0].text()).toContain('dm1')
    expect(markerRows[0].find('[data-testid="badge-delete-marker"]').text()).toBe('Delete marker')
    expect(markerRows[0].find('[data-testid="badge-latest"]').text()).toBe('Latest')
    // Delete markers have no size
    const cells = markerRows[0].findAll('td')
    expect(cells[3].text()).toBe('-')
  })

  it('renders empty state when no versions, markers or folders', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions: [],
        deleteMarkers: [],
        bucketName: 'test-bucket',
      },
    })

    expect(wrapper.find('[data-testid="versions-empty"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('No object versions found.')
    expect(wrapper.find('[data-testid="versions-table"]').exists()).toBe(false)
  })

  it('renders loading state', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions: [],
        deleteMarkers: [],
        bucketName: 'test-bucket',
        loading: true,
      },
    })

    expect(wrapper.find('[data-testid="versions-loading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="versions-table"]').exists()).toBe(false)
  })

  it('renders error banner', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions: [],
        deleteMarkers: [],
        bucketName: 'test-bucket',
        error: 'Failed to load object versions: boom',
      },
    })

    const error = wrapper.find('[data-testid="versions-error"]')
    expect(error.exists()).toBe(true)
    expect(error.text()).toBe('Failed to load object versions: boom')
  })

  it('renders folder rows and emits open-folder on click and keyboard', async () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions: [],
        deleteMarkers: [],
        prefixes: ['dir/sub/', 'empty/'],
        currentPrefix: '',
        bucketName: 'test-bucket',
      },
    })

    const folderRows = wrapper.findAll('[data-testid="version-folder-row"]')
    expect(folderRows).toHaveLength(2)
    expect(folderRows[0].text()).toContain('dir/sub')
    await folderRows[0].trigger('click')
    expect(wrapper.emitted('open-folder')?.[0]).toEqual(['dir/sub/'])

    await folderRows[1].trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('open-folder')?.[1]).toEqual(['empty/'])
  })

  it('strips currentPrefix from keys and folder names', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions: [{ Key: 'parent/a.txt', VersionId: 'v1', IsLatest: true, Size: 10 }],
        deleteMarkers: [],
        prefixes: ['parent/child/'],
        currentPrefix: 'parent/',
        bucketName: 'test-bucket',
      },
    })

    expect(wrapper.find('[data-testid="version-row"]').text()).toContain('a.txt')
    expect(wrapper.find('[data-testid="version-folder-row"]').text()).toContain('child')
  })

  it('emits pagination events and disables buttons per stack/truncation', async () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions,
        deleteMarkers: [],
        bucketName: 'test-bucket',
        page: 2,
        isTruncated: true,
        hasPrevious: true,
        hasNext: true,
      },
    })

    const prev = wrapper.find('[data-testid="versions-prev-button"]')
    const next = wrapper.find('[data-testid="versions-next-button"]')
    expect(wrapper.find('[data-testid="versions-page-indicator"]').text()).toBe('Page 2')
    expect(prev.attributes('disabled')).toBeUndefined()
    expect(next.attributes('disabled')).toBeUndefined()

    await prev.trigger('click')
    await next.trigger('click')
    expect(wrapper.emitted('previous-page')).toBeTruthy()
    expect(wrapper.emitted('next-page')).toBeTruthy()
  })

  it('disables Previous on first page and Next when not truncated', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions,
        deleteMarkers: [],
        bucketName: 'test-bucket',
        page: 1,
        isTruncated: false,
        hasPrevious: false,
        hasNext: false,
      },
    })

    // Pagination hidden entirely when no next/prev
    expect(wrapper.find('[data-testid="versions-pagination"]').exists()).toBe(false)

    const withPrev = mount(S3VersionsList, {
      props: {
        versions,
        deleteMarkers: [],
        bucketName: 'test-bucket',
        page: 1,
        isTruncated: true,
        hasPrevious: false,
        hasNext: true,
      },
    })
    expect(withPrev.find('[data-testid="versions-prev-button"]').attributes('disabled')).toBeDefined()
    expect(withPrev.find('[data-testid="versions-next-button"]').attributes('disabled')).toBeUndefined()
  })

  it('disables Previous and Next while loading and does not emit on click', async () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions,
        deleteMarkers: [],
        bucketName: 'test-bucket',
        loading: true,
        isTruncated: true,
        hasPrevious: true,
        hasNext: true,
      },
    })

    const prev = wrapper.find('[data-testid="versions-prev-button"]')
    const next = wrapper.find('[data-testid="versions-next-button"]')
    expect(prev.exists()).toBe(true)
    expect(next.exists()).toBe(true)
    expect(prev.attributes('disabled')).toBeDefined()
    expect(next.attributes('disabled')).toBeDefined()

    await prev.trigger('click')
    await next.trigger('click')
    expect(wrapper.emitted('previous-page')).toBeUndefined()
    expect(wrapper.emitted('next-page')).toBeUndefined()
  })

  it('shows only error banner when error set, hiding empty state and table', () => {
    const wrapper = mount(S3VersionsList, {
      props: {
        versions: [],
        deleteMarkers: [],
        bucketName: 'test-bucket',
        error: 'Failed to load object versions: boom',
      },
    })

    expect(wrapper.find('[data-testid="versions-error"]').text()).toBe('Failed to load object versions: boom')
    expect(wrapper.find('[data-testid="versions-empty"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="versions-table"]').exists()).toBe(false)
  })
})
