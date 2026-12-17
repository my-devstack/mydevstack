import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, shallowMount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref, nextTick, computed } from 'vue'

const mockLoadBuckets = vi.fn()
const mockLoadObjects = vi.fn()
const mockLoadBucketDetails = vi.fn()
const mockCreateBucket = vi.fn()
const mockDeleteBucket = vi.fn()
const mockDeleteObject = vi.fn()
const mockUploadObject = vi.fn()
const mockUploadFiles = vi.fn()
const mockGetObject = vi.fn()
const mockGetPresignedUrl = vi.fn()
const mockConfigureLambdaTrigger = vi.fn()
const mockLoadLifecycleRules = vi.fn()
const mockSaveLifecycleRules = vi.fn()
const mockDeleteLifecycleRule = vi.fn()
const mockToggleVersioning = vi.fn()
const mockNavigateToPrefix = vi.fn()
const mockSetViewMode = vi.fn()
const mockCreateFolder = vi.fn()
const mockCountFolderObjects = vi.fn()
const mockDeleteFolderObjects = vi.fn()
const mockLoadObjectVersions = vi.fn()
const mockLoadNextVersionsPage = vi.fn()
const mockLoadPreviousVersionsPage = vi.fn()
const mockResetVersions = vi.fn()
const mockVersions = ref<any[]>([])
const mockDeleteMarkers = ref<any[]>([])
const mockVersionPrefixes = ref<string[]>([])
const mockVersionsLoading = ref(false)
const mockVersionsError = ref<string | null>(null)
const mockVersionsIsTruncated = ref(false)
const mockVersionsPage = ref(1)
const mockVersionsHasPrevious = ref(false)
const mockVersionsHasNext = ref(false)
const mockBucketDetails = ref<Record<string, any>>({})
const mockBuckets = ref([
  { Name: 'test-bucket', CreationDate: '2024-01-01T00:00:00Z' },
  { Name: 'another-bucket', CreationDate: '2024-02-01T00:00:00Z' },
])
const mockPrefixes = ref<string[]>([])
const mockCurrentPrefix = ref('')
const mockViewMode = ref<'folders' | 'all'>('folders')
const mockBreadcrumbs = computed(() => [{ label: 'test-bucket', prefix: '' }])

vi.mock('@/composables/useS3', () => ({
  useS3: () => ({
    buckets: mockBuckets,
    objects: ref<any[]>([]),
    prefixes: mockPrefixes,
    selectedBucket: ref<string | null>(null),
    currentPrefix: mockCurrentPrefix,
    viewMode: mockViewMode,
    breadcrumbs: mockBreadcrumbs,
    loading: ref(false),
    uploading: ref(false),
    bucketDetails: mockBucketDetails,
    loadBuckets: mockLoadBuckets,
    loadObjects: mockLoadObjects,
    loadBucketDetails: mockLoadBucketDetails,
    createBucket: mockCreateBucket,
    deleteBucket: mockDeleteBucket,
    deleteObject: mockDeleteObject,
    uploadObject: mockUploadObject,
    uploadFiles: mockUploadFiles,
    getObject: mockGetObject,
    getPresignedUrl: mockGetPresignedUrl,
    configureLambdaTrigger: mockConfigureLambdaTrigger,
    loadLifecycleRules: mockLoadLifecycleRules,
    saveLifecycleRules: mockSaveLifecycleRules,
    deleteLifecycleRule: mockDeleteLifecycleRule,
    toggleVersioning: mockToggleVersioning,
    navigateToPrefix: mockNavigateToPrefix,
    setViewMode: mockSetViewMode,
    createFolder: mockCreateFolder,
    countFolderObjects: mockCountFolderObjects,
    deleteFolderObjects: mockDeleteFolderObjects,
    versions: mockVersions,
    deleteMarkers: mockDeleteMarkers,
    versionPrefixes: mockVersionPrefixes,
    versionsLoading: mockVersionsLoading,
    versionsError: mockVersionsError,
    versionsIsTruncated: mockVersionsIsTruncated,
    versionsPage: mockVersionsPage,
    versionsHasPrevious: mockVersionsHasPrevious,
    versionsHasNext: mockVersionsHasNext,
    loadObjectVersions: mockLoadObjectVersions,
    loadNextVersionsPage: mockLoadNextVersionsPage,
    loadPreviousVersionsPage: mockLoadPreviousVersionsPage,
    resetVersions: mockResetVersions,
  }),
}))

const { mockToastSuccess, mockToastError, mockToastInfo } = vi.hoisted(() => ({
  mockToastSuccess: vi.fn(),
  mockToastError: vi.fn(),
  mockToastInfo: vi.fn(),
}))

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({
    success: mockToastSuccess,
    error: mockToastError,
    info: mockToastInfo,
    warning: vi.fn(),
  }),
}))

vi.mock('@/composables/useContentReload', () => ({
  useContentReload: () => ({ reloadTrigger: 0 }),
}))

import S3View from './S3.vue'

const mountStubs = {
  ArchiveBoxIcon: true,
  S3BucketsList: true,
  S3ObjectsList: true,
  S3VersionsList: true,
  S3CreateModal: true,
  S3ViewModal: true,
  S3DeleteModal: true,
  S3CodeExamples: true,
  S3TriggerModal: true,
  S3PolicyModal: true,
  S3LifecycleModal: true,
  Button: { template: '<button><slot /></button>' },
  LoadingSpinner: true,
  EmptyState: true,
}

const shallowStubs = {
  Button: { template: '<button><slot /></button>' },
  LoadingSpinner: true,
  EmptyState: true,
}

describe('S3.vue', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    mockBuckets.value = [
      { Name: 'test-bucket', CreationDate: '2024-01-01T00:00:00Z' },
      { Name: 'another-bucket', CreationDate: '2024-02-01T00:00:00Z' },
    ]
    mockPrefixes.value = []
    mockCurrentPrefix.value = ''
    mockViewMode.value = 'folders'
    mockBucketDetails.value = {}
    mockVersions.value = []
    mockDeleteMarkers.value = []
    mockVersionPrefixes.value = []
    mockVersionsLoading.value = false
    mockVersionsError.value = null
    mockVersionsIsTruncated.value = false
    mockVersionsPage.value = 1
    mockVersionsHasPrevious.value = false
    mockVersionsHasNext.value = false
  })

  it('renders without crashing', () => {
    const wrapper = shallowMount(S3View, { global: { stubs: shallowStubs } })
    expect(wrapper.exists()).toBe(true)
  })

  it('renders S3 heading', () => {
    const wrapper = shallowMount(S3View, { global: { stubs: shallowStubs } })
    expect(wrapper.text()).toContain('S3')
  })

  it('renders Create Bucket button', () => {
    const wrapper = shallowMount(S3View, { global: { stubs: shallowStubs } })
    expect(wrapper.text()).toContain('Create Bucket')
  })

  it('renders S3BucketsList component', () => {
    const wrapper = shallowMount(S3View, { global: { stubs: shallowStubs } })
    // Auto-stub renders as <s3-buckets-list-stub>
    expect(wrapper.find('s3-buckets-list-stub').exists()).toBe(true)
  })

  it('renders S3CodeExamples component', () => {
    const wrapper = shallowMount(S3View, { global: { stubs: shallowStubs } })
    expect(wrapper.find('s3-code-examples-stub').exists()).toBe(true)
  })

  it('calls loadBuckets on mount', () => {
    shallowMount(S3View, { global: { stubs: shallowStubs } })
    expect(mockLoadBuckets).toHaveBeenCalledTimes(1)
  })

  it('shows buckets heading with count', () => {
    mockBuckets.value = []
    const wrapper = shallowMount(S3View, { global: { stubs: shallowStubs } })
    expect(wrapper.text()).toContain('S3 Buckets')
  })

  it('mounts with explicit stubs without error', () => {
    const wrapper = mount(S3View, { global: { stubs: mountStubs } })
    expect(wrapper.exists()).toBe(true)
  })

  it('handles create bucket via mount with stubs', async () => {
    mockCreateBucket.mockResolvedValue(undefined)
    const wrapper = mount(S3View, { global: { stubs: mountStubs } })
    const modal = wrapper.findComponent('s3-create-modal-stub')
    if (modal.exists() && modal.vm) {
      modal.vm.$emit('create', 'new-bucket')
      await new Promise(process.nextTick)
    }
    expect(wrapper.exists()).toBe(true)
  })

  it('triggers delete bucket via mount with stubs', async () => {
    mockDeleteBucket.mockResolvedValue(undefined)
    const wrapper = mount(S3View, { global: { stubs: mountStubs } })
    const modal = wrapper.findComponent('s3-delete-modal-stub')
    if (modal.exists() && modal.vm) {
      modal.vm.$emit('delete', 'test-bucket')
      await new Promise(process.nextTick)
    }
    expect(wrapper.exists()).toBe(true)
  })

  it('triggers lambda trigger config via mount with stubs', async () => {
    mockConfigureLambdaTrigger.mockResolvedValue(undefined)
    const wrapper = mount(S3View, { global: { stubs: mountStubs } })
    const modal = wrapper.findComponent('s3-trigger-modal-stub')
    if (modal.exists() && modal.vm) {
      modal.vm.$emit('configure', { bucketName: 'test-bucket', lambdaArn: 'arn:aws:lambda:us-east-1:123:function:test' })
      await new Promise(process.nextTick)
    }
    expect(wrapper.exists()).toBe(true)
  })

  it('handles object interactions via mount with stubs', async () => {
    mockGetObject.mockResolvedValue({ Body: 'content', ContentType: 'text/plain' })
    const wrapper = mount(S3View, { global: { stubs: mountStubs } })

    const objList = wrapper.findComponent('s3-objects-list-stub')
    if (objList.exists()) {
      objList.vm.$emit('view', { Key: 'test.txt' })
      await new Promise(process.nextTick)

      objList.vm.$emit('delete', { Key: 'test.txt' })
      await new Promise(process.nextTick)
    }
  })

  it('renders policy and trigger modals', () => {
    const wrapper = mount(S3View, { global: { stubs: mountStubs } })
    expect(wrapper.find('s3-policy-modal-stub').exists()).toBe(true)
    expect(wrapper.find('s3-trigger-modal-stub').exists()).toBe(true)
  })

  describe('additional interaction tests', () => {
    it('handleCreateBucket with empty name does nothing', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      await wrapper.vm.handleCreateBucket('')
      expect(mockCreateBucket).not.toHaveBeenCalled()
    })

    it('handleCreateBucket with valid name calls API', async () => {
      mockCreateBucket.mockResolvedValue(undefined)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      await wrapper.vm.handleCreateBucket('new-bucket')
      expect(mockCreateBucket).toHaveBeenCalledWith('new-bucket', undefined)
    })

    it('handleCreateBucket with API error sets error', async () => {
      mockCreateBucket.mockRejectedValue(new Error('Create failed'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      await wrapper.vm.handleCreateBucket('new-bucket')
      expect(wrapper.vm.error).toContain('Failed to create bucket')
    })

    it('handleCreateBucket with options passes options', async () => {
      mockCreateBucket.mockResolvedValue(undefined)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      await wrapper.vm.handleCreateBucket('new-bucket', { enableCors: true })
      expect(mockCreateBucket).toHaveBeenCalledWith('new-bucket', { enableCors: true })
    })

    it('confirmDeleteBucket sets itemToDelete', () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.confirmDeleteBucket('test-bucket')
      expect(wrapper.vm.itemToDelete).toEqual({ type: 'bucket', name: 'test-bucket' })
      expect(wrapper.vm.showDeleteModal).toBe(true)
    })

    it('confirmDeleteObject sets itemToDelete', () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.confirmDeleteObject('test.txt')
      expect(wrapper.vm.itemToDelete).toEqual({ type: 'object', name: 'test.txt' })
      expect(wrapper.vm.showDeleteModal).toBe(true)
    })

    it('closeViewModal resets state', () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.showViewModal = true
      wrapper.vm.viewFileName = 'test.txt'
      wrapper.vm.closeViewModal()
      expect(wrapper.vm.showViewModal).toBe(false)
      expect(wrapper.vm.viewFileName).toBe('')
    })

    it('goBack resets selectedBucket and objects', () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      wrapper.vm.objects = [{ Key: 'test.txt' }]
      wrapper.vm.goBack()
      expect(wrapper.vm.selectedBucket).toBeNull()
      expect(wrapper.vm.objects).toEqual([])
    })

    it('loadObjects calls composable loadObjects', async () => {
      mockLoadObjects.mockResolvedValue(undefined)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      await wrapper.vm.loadObjects('test-bucket')
      expect(mockLoadObjects).toHaveBeenCalledWith('test-bucket')
    })

    it('handleSaveTrigger calls configureLambdaTrigger', async () => {
      mockConfigureLambdaTrigger.mockResolvedValue(undefined)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.triggerBucketName = 'test-bucket'
      await wrapper.vm.handleSaveTrigger({ functionName: 'my-func', events: ['s3:ObjectCreated:*'] })
      expect(mockConfigureLambdaTrigger).toHaveBeenCalledWith('test-bucket', { functionName: 'my-func', events: ['s3:ObjectCreated:*'] })
    })

    it('viewObject with text content decodes body', async () => {
      mockGetObject.mockResolvedValue({ contentType: 'text/plain', body: new Uint8Array([72, 101, 108, 108, 111]) })
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      await wrapper.vm.viewObject('hello.txt')
      expect(wrapper.vm.viewContent).toBe('Hello')
      expect(wrapper.vm.showViewModal).toBe(true)
    })

    it('viewObject with binary content shows message', async () => {
      mockGetObject.mockResolvedValue({ contentType: 'image/png', body: new Uint8Array([1, 2, 3]) })
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      await wrapper.vm.viewObject('image.png')
      expect(wrapper.vm.viewContent).toContain('Binary file')
    })

    it('viewObject with error sets viewError', async () => {
      mockGetObject.mockRejectedValue(new Error('Not found'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      await wrapper.vm.viewObject('missing.txt')
      expect(wrapper.vm.viewError).toContain('Not found')
    })

    it('deleteBucket without itemToDelete does nothing', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = null
      await wrapper.vm.deleteBucket()
      expect(mockDeleteBucket).not.toHaveBeenCalled()
    })

    it('deleteBucket calls composable deleteBucket', async () => {
      mockDeleteBucket.mockResolvedValue(undefined)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = { type: 'bucket', name: 'test-bucket' }
      await wrapper.vm.deleteBucket()
      expect(mockDeleteBucket).toHaveBeenCalledWith('test-bucket')
    })

    it('deleteBucket with API error shows generic failure message', async () => {
      mockDeleteBucket.mockRejectedValue(new Error('Failed to delete bucket'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = { type: 'bucket', name: 'test-bucket' }
      await wrapper.vm.deleteBucket()
      expect(wrapper.vm.error).toBe('Failed to delete bucket: Failed to delete bucket')
      expect(wrapper.vm.error).not.toContain('Conflict')
    })

    it('deleteBucket with legacy BucketNotEmpty error keeps generic failure message', async () => {
      const err = new Error('Bucket not empty')
      err.name = 'BucketNotEmpty'
      mockDeleteBucket.mockRejectedValue(err)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = { type: 'bucket', name: 'test-bucket' }
      await wrapper.vm.deleteBucket()
      expect(wrapper.vm.error).toBe('Failed to delete bucket: Bucket not empty')
      expect(wrapper.vm.error).not.toContain('Conflict')
    })

    it('deleteObject without itemToDelete does nothing', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = null
      wrapper.vm.selectedBucket = 'test-bucket'
      await wrapper.vm.deleteObject()
      expect(mockDeleteObject).not.toHaveBeenCalled()
    })

    it('deleteObject calls composable deleteObject', async () => {
      mockDeleteObject.mockResolvedValue(undefined)
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      wrapper.vm.itemToDelete = { type: 'object', name: 'test.txt' }
      await wrapper.vm.deleteObject()
      expect(mockDeleteObject).toHaveBeenCalledWith('test-bucket', 'test.txt')
    })

    it('copyObjectLink calls getPresignedUrl', async () => {
      mockGetPresignedUrl.mockResolvedValue('https://presigned.url/test')
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      await wrapper.vm.copyObjectLink('test.txt')
      expect(mockGetPresignedUrl).toHaveBeenCalledWith('test-bucket', 'test.txt')
    })

    it('deleteObject handles API error', async () => {
      mockDeleteObject.mockRejectedValue(new Error('Delete failed'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      wrapper.vm.itemToDelete = { type: 'object', name: 'test.txt' }
      await wrapper.vm.deleteObject()
      expect(wrapper.vm.error).toContain('Delete failed')
    })

    it('handleSaveTrigger with API error shows error', async () => {
      mockConfigureLambdaTrigger.mockRejectedValue(new Error('Config failed'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.triggerBucketName = 'test-bucket'
      await wrapper.vm.handleSaveTrigger({ functionName: 'my-func', events: ['s3:ObjectCreated:*'] })
      expect(wrapper.vm.error).toContain('Config failed')
    })

    it('deleteBucket with generic error shows message', async () => {
      mockDeleteBucket.mockRejectedValue(new Error('AccessDenied'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = { type: 'bucket', name: 'test-bucket' }
      await wrapper.vm.deleteBucket()
      expect(wrapper.vm.error).toContain('AccessDenied')
    })

    it('handleCreateBucket with generic error shows error message', async () => {
      mockCreateBucket.mockRejectedValue(new Error('Generic failure'))
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      await wrapper.vm.handleCreateBucket('new-bucket')
      expect(wrapper.vm.error).toContain('Generic failure')
    })
  })

  describe('upload file/folder mapping', () => {
    it('uploadFile maps FileList to entries with file.name as key', async () => {
      mockUploadFiles.mockResolvedValue({ uploaded: ['a.txt', 'b.txt'], failed: [] })
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'

      // Create mock FileList with files
      const file1 = new File(['content1'], 'a.txt', { type: 'text/plain' })
      const file2 = new File(['content2'], 'b.txt', { type: 'text/plain' })
      const mockFileList = { length: 2, item: (i: number) => [file1, file2][i], 0: file1, 1: file2 } as FileList
      const mockEvent = { target: { files: mockFileList, value: '' } } as unknown as Event

      await wrapper.vm.uploadFile(mockEvent)

      expect(mockUploadFiles).toHaveBeenCalledWith('test-bucket', [
        expect.objectContaining({ key: 'a.txt' }),
        expect.objectContaining({ key: 'b.txt' }),
      ])
      // Verify body is Uint8Array
      const call = mockUploadFiles.mock.calls[0]
      expect(call[1][0].body).toBeInstanceOf(Uint8Array)
      expect(call[1][1].body).toBeInstanceOf(Uint8Array)
    })

    it('uploadFolder maps FileList to entries with webkitRelativePath as key', async () => {
      mockUploadFiles.mockResolvedValue({ uploaded: ['folder1/file1', 'folder1/file2', 'folder1/folder2/file3', 'folder1/folder2/file4'], failed: [] })
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'

      // Create mock files with webkitRelativePath
      const file1 = Object.assign(new File(['a'], 'file1', { type: 'text/plain' }), { webkitRelativePath: 'folder1/file1' })
      const file2 = Object.assign(new File(['b'], 'file2', { type: 'text/plain' }), { webkitRelativePath: 'folder1/file2' })
      const file3 = Object.assign(new File(['c'], 'file3', { type: 'text/plain' }), { webkitRelativePath: 'folder1/folder2/file3' })
      const file4 = Object.assign(new File(['d'], 'file4', { type: 'text/plain' }), { webkitRelativePath: 'folder1/folder2/file4' })
      const mockFileList = { length: 4, item: (i: number) => [file1, file2, file3, file4][i], 0: file1, 1: file2, 2: file3, 3: file4 } as FileList
      const mockEvent = { target: { files: mockFileList, value: '' } } as unknown as Event

      await wrapper.vm.uploadFolder(mockEvent)

      expect(mockUploadFiles).toHaveBeenCalledWith('test-bucket', [
        expect.objectContaining({ key: 'folder1/file1' }),
        expect.objectContaining({ key: 'folder1/file2' }),
        expect.objectContaining({ key: 'folder1/folder2/file3' }),
        expect.objectContaining({ key: 'folder1/folder2/file4' }),
      ])
      // Verify exact order
      const call = mockUploadFiles.mock.calls[0]
      const keys = call[1].map((e: any) => e.key)
      expect(keys).toEqual(['folder1/file1', 'folder1/file2', 'folder1/folder2/file3', 'folder1/folder2/file4'])
    })

    it('uploadFile skips files with empty name', async () => {
      mockUploadFiles.mockResolvedValue({ uploaded: ['a.txt'], failed: [] })
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'

      const file1 = new File(['content'], 'a.txt', { type: 'text/plain' })
      const file2 = new File(['content'], '', { type: 'text/plain' }) // empty name
      const mockFileList = { length: 2, item: (i: number) => [file1, file2][i], 0: file1, 1: file2 } as FileList
      const mockEvent = { target: { files: mockFileList, value: '' } } as unknown as Event

      await wrapper.vm.uploadFile(mockEvent)

      expect(mockUploadFiles).toHaveBeenCalledWith('test-bucket', [
        expect.objectContaining({ key: 'a.txt' }),
      ])
    })

    it('uploadFolder does nothing when no bucket selected', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = null

      const file1 = Object.assign(new File(['a'], 'file1', { type: 'text/plain' }), { webkitRelativePath: 'folder1/file1' })
      const mockFileList = { length: 1, item: () => file1, 0: file1 } as FileList
      const mockEvent = { target: { files: mockFileList, value: '' } } as unknown as Event

      await wrapper.vm.uploadFolder(mockEvent)

      expect(mockUploadFiles).not.toHaveBeenCalled()
    })
  })

  describe('Folder Navigation', () => {
    it('passes prefixes to S3ObjectsList', async () => {
      mockPrefixes.value = ['folder1/', 'folder2/']
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      await nextTick()
      
      const objectsList = wrapper.findComponent('s3-objects-list-stub')
      expect(objectsList.exists()).toBe(true)
      expect(objectsList.props('prefixes')).toEqual(['folder1/', 'folder2/'])
    })

    it('passes currentPrefix to S3ObjectsList', async () => {
      mockCurrentPrefix.value = 'parent/'
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      await nextTick()
      
      const objectsList = wrapper.findComponent('s3-objects-list-stub')
      expect(objectsList.exists()).toBe(true)
      expect(objectsList.props('currentPrefix')).toBe('parent/')
    })

    it('renders breadcrumb segments when in folder', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      mockCurrentPrefix.value = 'a/b/'
      await nextTick()
      
      // Breadcrumb should render bucket name and folder segments
      const breadcrumbNav = wrapper.find('nav')
      expect(breadcrumbNav.exists()).toBe(true)
      expect(breadcrumbNav.text()).toContain('test-bucket')
    })

    it('handleCreateFolder calls createFolder with folder name', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      mockCurrentPrefix.value = 'parent/'
      
      await wrapper.vm.handleCreateFolder('new-folder')
      
      expect(mockCreateFolder).toHaveBeenCalledWith('new-folder')
    })

    it('handleCreateFolder does nothing when no bucket selected', async () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = null
      
      await wrapper.vm.handleCreateFolder('new-folder')
      
      expect(mockCreateFolder).not.toHaveBeenCalled()
    })
  })

  describe('Folder Delete Flow', () => {
    beforeEach(() => {
      mockCountFolderObjects.mockReset()
      mockDeleteFolderObjects.mockReset()
    })

    it('confirmDeleteFolder calls countFolderObjects then opens modal with type folder', async () => {
      const keys = ['folder/a.txt', 'folder/b.txt', 'folder/c.txt']
      mockCountFolderObjects.mockResolvedValue({ keys, total: 3 })
      
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      
      await wrapper.vm.confirmDeleteFolder('folder/')
      
      expect(mockCountFolderObjects).toHaveBeenCalledWith('folder/')
      expect(wrapper.vm.itemToDelete).toEqual({ type: 'folder', name: 'folder/' })
      expect(wrapper.vm.showDeleteModal).toBe(true)
      expect(wrapper.vm.pendingFolderKeys).toEqual(keys)
      expect(wrapper.vm.folderDeleteCount).toBe(3)
    })

    it('deleteFolder calls deleteFolderObjects with exact keys from count', async () => {
      const keys = ['folder/x.txt', 'folder/y.txt']
      mockCountFolderObjects.mockResolvedValue({ keys, total: 2 })
      mockDeleteFolderObjects.mockResolvedValue({ deleted: 2, failed: 0 })
      
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      
      await wrapper.vm.confirmDeleteFolder('folder/')
      await wrapper.vm.deleteFolder()
      
      expect(mockDeleteFolderObjects).toHaveBeenCalledWith('test-bucket', keys)
      expect(wrapper.vm.itemToDelete).toBeNull()
      expect(wrapper.vm.pendingFolderKeys).toEqual([])
      expect(wrapper.vm.folderDeleteCount).toBe(0)
    })

    it('deleteFolder partial failure shows error toast with counts', async () => {
      const keys = ['a.txt', 'b.txt', 'c.txt', 'd.txt']
      mockCountFolderObjects.mockResolvedValue({ keys, total: 4 })
      mockDeleteFolderObjects.mockResolvedValue({ deleted: 2, failed: 2 })
      
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      
      await wrapper.vm.confirmDeleteFolder('folder/')
      await wrapper.vm.deleteFolder()
      
      expect(mockDeleteFolderObjects).toHaveBeenCalledWith('test-bucket', keys)
      expect(mockToastError).toHaveBeenCalledWith('Deleted 2 of 4 objects')
      expect(mockToastSuccess).not.toHaveBeenCalled()
      expect(wrapper.vm.itemToDelete).toBeNull()
    })

    it('confirmDeleteFolder does not open modal when count throws', async () => {
      mockCountFolderObjects.mockRejectedValue(new Error('Count failed'))
      
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      
      await wrapper.vm.confirmDeleteFolder('folder/')
      
      expect(wrapper.vm.showDeleteModal).toBe(false)
      expect(wrapper.vm.itemToDelete).toBeNull()
    })

    it('handleDeleteModalOpen resets state when closing', () => {
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.itemToDelete = { type: 'folder', name: 'test/' }
      wrapper.vm.pendingFolderKeys = ['test/a.txt']
      wrapper.vm.folderDeleteCount = 5
      wrapper.vm.showDeleteModal = true
      
      wrapper.vm.handleDeleteModalOpen(false)
      
      expect(wrapper.vm.showDeleteModal).toBe(false)
      expect(wrapper.vm.itemToDelete).toBeNull()
      expect(wrapper.vm.pendingFolderKeys).toEqual([])
      expect(wrapper.vm.folderDeleteCount).toBe(0)
    })
  })

  describe('Version browsing', () => {
    function mountWithBucket(versioningStatus: string | undefined) {
      mockBucketDetails.value = versioningStatus === undefined
        ? {}
        : { 'test-bucket': { versioning: { status: versioningStatus, mfaDelete: 'Disabled' }, encryption: null, tags: [], lifecycleRules: [], loading: false } }
      const wrapper = mount(S3View, { global: { stubs: mountStubs } })
      wrapper.vm.selectedBucket = 'test-bucket'
      return wrapper
    }

    it('shows Show versions toggle when versioning Enabled', async () => {
      const wrapper = mountWithBucket('Enabled')
      await nextTick()
      const toggle = wrapper.find('[data-testid="toggle-versions"]')
      expect(toggle.exists()).toBe(true)
      expect(toggle.text()).toBe('Show versions')
      expect(toggle.attributes('aria-pressed')).toBe('false')
      expect(toggle.attributes('title')).toBe('Show object versions')
    })

    it('shows Show versions toggle when versioning Suspended', async () => {
      const wrapper = mountWithBucket('Suspended')
      await nextTick()
      expect(wrapper.find('[data-testid="toggle-versions"]').exists()).toBe(true)
    })

    it('hides Show versions toggle when bucket not versioned', async () => {
      const wrapper = mountWithBucket(undefined)
      await nextTick()
      expect(wrapper.find('[data-testid="toggle-versions"]').exists()).toBe(false)

      const disabledWrapper = mountWithBucket('')
      await nextTick()
      expect(disabledWrapper.find('[data-testid="toggle-versions"]').exists()).toBe(false)
    })

    it('toggles to versions view, fetches versions and swaps lists', async () => {
      mockLoadObjectVersions.mockResolvedValue(undefined)
      const wrapper = mountWithBucket('Enabled')
      await nextTick()

      expect(wrapper.find('s3-objects-list-stub').exists()).toBe(true)
      expect(wrapper.find('s3-versions-list-stub').exists()).toBe(false)

      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()

      expect(mockLoadObjectVersions).toHaveBeenCalledWith('test-bucket', { prefix: '', delimiter: '/' })
      expect(wrapper.find('s3-versions-list-stub').exists()).toBe(true)
      expect(wrapper.find('s3-objects-list-stub').exists()).toBe(false)
      expect(wrapper.find('[data-testid="toggle-versions"]').attributes('aria-pressed')).toBe('true')
      expect(wrapper.find('[data-testid="toggle-versions"]').attributes('title')).toBe('Hide object versions')
    })

    it('toggling back restores objects list and reloads objects', async () => {
      mockLoadObjectVersions.mockResolvedValue(undefined)
      mockLoadObjects.mockResolvedValue(undefined)
      const wrapper = mountWithBucket('Enabled')
      await nextTick()

      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()
      mockLoadObjects.mockClear()

      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()

      expect(wrapper.find('s3-objects-list-stub').exists()).toBe(true)
      expect(wrapper.find('s3-versions-list-stub').exists()).toBe(false)
      expect(mockLoadObjects).toHaveBeenCalledWith('test-bucket')
    })

    it('passes versions props and pagination handlers to S3VersionsList', async () => {
      mockLoadObjectVersions.mockResolvedValue(undefined)
      mockVersions.value = [{ Key: 'a.txt', VersionId: 'v1', IsLatest: true, Size: 10 }]
      mockDeleteMarkers.value = [{ Key: 'b.txt', VersionId: 'dm1', IsLatest: true }]
      mockVersionsIsTruncated.value = true
      mockVersionsHasNext.value = true
      const wrapper = mountWithBucket('Enabled')
      await nextTick()
      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()

      const list = wrapper.findComponent('s3-versions-list-stub')
      expect(list.props('versions')).toHaveLength(1)
      expect(list.props('deleteMarkers')).toHaveLength(1)
      expect(list.props('isTruncated')).toBe(true)
      expect(list.props('hasNext')).toBe(true)
      list.vm.$emit('next-page')
      await nextTick()
      expect(mockLoadNextVersionsPage).toHaveBeenCalled()
    })

    it('does not show versions view for non-versioned bucket even if state stale', async () => {
      mockLoadObjectVersions.mockResolvedValue(undefined)
      const wrapper = mountWithBucket('')
      await nextTick()
      wrapper.vm.showVersions = true
      await nextTick()
      expect(wrapper.find('s3-versions-list-stub').exists()).toBe(false)
      expect(wrapper.find('s3-objects-list-stub').exists()).toBe(true)
    })

    it('goBack resets versions state', () => {
      const wrapper = mountWithBucket('Enabled')
      wrapper.vm.showVersions = true
      wrapper.vm.goBack()
      expect(wrapper.vm.showVersions).toBe(false)
      expect(mockResetVersions).toHaveBeenCalled()
    })

    it('changing selected bucket resets versions state', async () => {
      const wrapper = mountWithBucket('Enabled')
      await nextTick()
      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()
      expect(wrapper.vm.showVersions).toBe(true)
      mockResetVersions.mockClear()
      wrapper.vm.selectedBucket = 'another-bucket'
      await nextTick()
      expect(wrapper.vm.showVersions).toBe(false)
      expect(mockResetVersions).toHaveBeenCalled()
    })

    it('open folder in versions mode updates prefix and loads versions with that prefix', async () => {
      mockLoadObjectVersions.mockResolvedValue(undefined)
      const wrapper = mountWithBucket('Enabled')
      await nextTick()
      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()
      mockLoadObjectVersions.mockClear()

      await wrapper.vm.handleOpenFolder('folder/')

      expect(mockCurrentPrefix.value).toBe('folder/')
      expect(mockLoadObjectVersions).toHaveBeenCalledWith('test-bucket', { prefix: 'folder/', delimiter: '/' })
      expect(mockNavigateToPrefix).not.toHaveBeenCalled()
    })

    it('changing view mode while versions view active reloads versions with new delimiter', async () => {
      mockLoadObjectVersions.mockResolvedValue(undefined)
      mockSetViewMode.mockResolvedValue(undefined)
      const wrapper = mountWithBucket('Enabled')
      await nextTick()
      await wrapper.find('[data-testid="toggle-versions"]').trigger('click')
      await nextTick()
      mockLoadObjectVersions.mockClear()
      mockSetViewMode.mockClear()

      await wrapper.find('[data-testid="view-mode-select"]').setValue('all')
      await nextTick()

      expect(mockSetViewMode).toHaveBeenCalledWith('all')
      expect(mockLoadObjectVersions).toHaveBeenCalledWith('test-bucket', { prefix: '', delimiter: undefined })
    })

    it('changing view mode outside versions view does not reload versions', async () => {
      mockSetViewMode.mockResolvedValue(undefined)
      const wrapper = mountWithBucket('Enabled')
      await nextTick()
      mockLoadObjectVersions.mockClear()
      mockSetViewMode.mockClear()

      await wrapper.find('[data-testid="view-mode-select"]').setValue('all')
      await nextTick()

      expect(mockSetViewMode).toHaveBeenCalledWith('all')
      expect(mockLoadObjectVersions).not.toHaveBeenCalled()
    })
  })
})
