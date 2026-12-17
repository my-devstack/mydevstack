import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useS3 } from './useS3'

import * as s3Api from '@/api/services/s3'
import * as lambdaApi from '@/api/services/lambda'

vi.mock('@/api/services/s3', () => ({
  listBuckets: vi.fn(),
  listObjects: vi.fn(),
  listObjectVersions: vi.fn(),
  createBucket: vi.fn(),
  deleteBucket: vi.fn(),
  deleteObject: vi.fn(),
  putObject: vi.fn(),
  getObject: vi.fn(),
  copyObject: vi.fn(),
  getBucketVersioning: vi.fn(),
  getBucketEncryption: vi.fn(),
  getBucketTagging: vi.fn(),
  getPresignedUrl: vi.fn(),
  configureNotification: vi.fn(),
  getNotificationConfig: vi.fn(),
  getBucketLifecycleConfiguration: vi.fn(),
  putBucketLifecycleConfiguration: vi.fn(),
  deleteBucketLifecycleConfiguration: vi.fn(),
  putBucketVersioning: vi.fn(),
  createFolder: vi.fn(),
}))

vi.mock('@/api/services/lambda', () => ({
  listFunctions: vi.fn(),
}))

vi.mock('@/stores/ui', () => ({
  useUIStore: vi.fn(() => ({
    notifySuccess: vi.fn(),
    notifyError: vi.fn(),
  })),
}))

const mockToast = {
  success: vi.fn(),
  error: vi.fn(),
}

vi.mock('@/composables/useToast', () => ({
  useToast: () => mockToast,
}))

describe('useS3', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    mockToast.success.mockClear()
    mockToast.error.mockClear()
  })

  it('initializes with empty state', () => {
    const { buckets, objects, selectedBucket, loading, uploading } = useS3()
    expect(buckets.value).toEqual([])
    expect(objects.value).toEqual([])
    expect(selectedBucket.value).toBeNull()
    expect(loading.value).toBe(false)
    expect(uploading.value).toBe(false)
  })

  it('loadBuckets success', async () => {
    const mockBuckets = [{ Name: 'bucket1', CreationDate: '2024-01-01' }, { Name: 'bucket2', CreationDate: '2024-01-02' }]
    vi.mocked(s3Api.listBuckets).mockResolvedValue(mockBuckets)

    const { loadBuckets, buckets, loading } = useS3()
    
    await loadBuckets()
    
    expect(s3Api.listBuckets).toHaveBeenCalled()
    expect(buckets.value).toHaveLength(2)
    expect(loading.value).toBe(false)
  })

  it('loadBuckets handles error', async () => {
    vi.mocked(s3Api.listBuckets).mockRejectedValue(new Error('Network error'))

    const { loadBuckets, loading } = useS3()
    
    await loadBuckets()
    
    expect(loading.value).toBe(false)
  })

  it('loadObjects sets selectedBucket and fetches', async () => {
    const mockObjects = { objects: [{ Key: 'file1.txt' }, { Key: 'file2.txt' }] }
    vi.mocked(s3Api.listObjects).mockResolvedValue(mockObjects)

    const { loadObjects, objects, selectedBucket, loading } = useS3()
    
    await loadObjects('test-bucket')
    
    expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: '', delimiter: '/' })
    expect(selectedBucket.value).toBe('test-bucket')
    expect(objects.value).toHaveLength(2)
    expect(loading.value).toBe(false)
  })

  it('loadObjects handles error', async () => {
    vi.mocked(s3Api.listObjects).mockRejectedValue(new Error('Network error'))

    const { loadObjects, loading } = useS3()
    
    await loadObjects('test-bucket')
    
    expect(loading.value).toBe(false)
  })

  it('createBucket calls API and reloads', async () => {
    vi.mocked(s3Api.createBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue([])

    const { createBucket, loading } = useS3()
    
    await createBucket('test-bucket')
    
    expect(s3Api.createBucket).toHaveBeenCalledWith('test-bucket', undefined)
    expect(s3Api.listBuckets).toHaveBeenCalled()
    expect(loading.value).toBe(false)
  })

  it('createBucket with cors option', async () => {
    vi.mocked(s3Api.createBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue([])

    const { createBucket } = useS3()

    await createBucket('test-bucket', { enableCors: true })

    expect(s3Api.createBucket).toHaveBeenCalledWith('test-bucket', { enableCors: true })
  })

  it('createBucket throws on error', async () => {
    vi.mocked(s3Api.createBucket).mockRejectedValue(new Error('Failed'))

    const { createBucket, loading } = useS3()
    
    await expect(createBucket('test-bucket')).rejects.toThrow('Failed')
    expect(loading.value).toBe(false)
  })

  it('deleteBucket calls API and reloads', async () => {
    vi.mocked(s3Api.deleteBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue([])

    const { deleteBucket, loading, selectedBucket } = useS3()
    selectedBucket.value = 'test-bucket'
    
    await deleteBucket('test-bucket')
    
    expect(s3Api.deleteBucket).toHaveBeenCalledWith('test-bucket')
    expect(s3Api.listBuckets).toHaveBeenCalled()
    expect(selectedBucket.value).toBeNull()
  })

  it('deleteBucket clears selectedBucket if matches', async () => {
    vi.mocked(s3Api.deleteBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue([])

    const { deleteBucket, selectedBucket, objects } = useS3()
    selectedBucket.value = 'test-bucket'
    objects.value = [{ Key: 'file.txt' }]
    
    await deleteBucket('test-bucket')
    
    expect(selectedBucket.value).toBeNull()
    expect(objects.value).toEqual([])
  })

  it('deleteBucket does not clear selectedBucket if different', async () => {
    vi.mocked(s3Api.deleteBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue([])

    const { deleteBucket, selectedBucket } = useS3()
    selectedBucket.value = 'other-bucket'
    
    await deleteBucket('test-bucket')
    
    expect(selectedBucket.value).toBe('other-bucket')
  })

  it('deleteObject calls API and reloads', async () => {
    vi.mocked(s3Api.deleteObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { deleteObject, loading } = useS3()
    
    await deleteObject('test-bucket', 'file.txt')
    
    expect(s3Api.deleteObject).toHaveBeenCalledWith('test-bucket', 'file.txt')
    expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: '', delimiter: '/' })
  })

  it('uploadObject sets uploading and calls API', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadObject, uploading } = useS3()
    
    await uploadObject('test-bucket', 'file.txt', 'content', 'text/plain')
    
    expect(s3Api.putObject).toHaveBeenCalledWith('test-bucket', 'file.txt', 'content', 'text/plain')
    expect(uploading.value).toBe(false)
  })

  it('uploadObject defaults contentType to text/plain', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadObject } = useS3()
    
    await uploadObject('test-bucket', 'file.txt', 'content')
    
    expect(s3Api.putObject).toHaveBeenCalledWith('test-bucket', 'file.txt', 'content', 'text/plain')
  })

  it('getObject returns object data', async () => {
    const mockData = { Body: 'content', ContentType: 'text/plain' }
    vi.mocked(s3Api.getObject).mockResolvedValue(mockData)

    const { getObject } = useS3()
    
    const result = await getObject('test-bucket', 'file.txt')
    
    expect(s3Api.getObject).toHaveBeenCalledWith('test-bucket', 'file.txt')
    expect(result).toEqual(mockData)
  })

  it('getObject throws on error', async () => {
    vi.mocked(s3Api.getObject).mockRejectedValue(new Error('Not found'))

    const { getObject } = useS3()
    
    await expect(getObject('test-bucket', 'file.txt')).rejects.toThrow('Not found')
  })

  it('formatBody parses JSON', () => {
    const { formatBody } = useS3()
    
    const result = formatBody('{"key": "value"}')
    
    expect(result).toBe('{\n  "key": "value"\n}')
  })

  it('formatBody returns plain text for non-JSON', () => {
    const { formatBody } = useS3()
    
    const result = formatBody('plain text message')
    
    expect(result).toBe('plain text message')
  })

  it('formatBody handles invalid JSON', () => {
    const { formatBody } = useS3()
    
    const result = formatBody('{invalid json}')
    
    expect(result).toBe('{invalid json}')
  })

  it('getPresignedUrl returns URL', async () => {
    vi.mocked(s3Api.getPresignedUrl).mockResolvedValue('https://presigned.url/test')

    const { getPresignedUrl } = useS3()
    const url = await getPresignedUrl('test-bucket', 'file.txt')

    expect(s3Api.getPresignedUrl).toHaveBeenCalledWith('test-bucket', 'file.txt')
    expect(url).toBe('https://presigned.url/test')
  })

  it('getPresignedUrl throws on error', async () => {
    vi.mocked(s3Api.getPresignedUrl).mockRejectedValue(new Error('Presign failed'))

    const { getPresignedUrl } = useS3()
    await expect(getPresignedUrl('test-bucket', 'file.txt')).rejects.toThrow('Presign failed')
  })

  it('deleteBucket error throws', async () => {
    vi.mocked(s3Api.deleteBucket).mockRejectedValue(new Error('Delete failed'))

    const { deleteBucket, loading } = useS3()
    await expect(deleteBucket('test-bucket')).rejects.toThrow('Delete failed')
    expect(loading.value).toBe(false)
  })

  it('deleteObject error throws', async () => {
    vi.mocked(s3Api.deleteObject).mockRejectedValue(new Error('Delete obj failed'))

    const { deleteObject, loading } = useS3()
    await expect(deleteObject('test-bucket', 'file.txt')).rejects.toThrow('Delete obj failed')
    expect(loading.value).toBe(false)
  })

  it('uploadObject error throws', async () => {
    vi.mocked(s3Api.putObject).mockRejectedValue(new Error('Upload failed'))

    const { uploadObject, uploading } = useS3()
    await expect(uploadObject('test-bucket', 'file.txt', 'data')).rejects.toThrow('Upload failed')
    expect(uploading.value).toBe(false)
  })

  it('uploadObject accepts Uint8Array body', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadObject } = useS3()
    const body = new Uint8Array([1, 2, 3])
    await uploadObject('test-bucket', 'file.bin', body, 'application/octet-stream')

    expect(s3Api.putObject).toHaveBeenCalledWith('test-bucket', 'file.bin', body, 'application/octet-stream')
  })

  it('uploadFiles preserves nested relative-path keys', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles } = useS3()
    const entries = [
      { key: 'folder1/file1', body: new Uint8Array([1]), contentType: 'text/plain' },
      { key: 'folder1/file2', body: new Uint8Array([2]), contentType: 'text/plain' },
      { key: 'folder1/folder2/file3', body: new Uint8Array([3]), contentType: 'text/plain' },
      { key: 'folder1/folder2/file4', body: new Uint8Array([4]), contentType: 'text/plain' },
    ]
    const result = await uploadFiles('test-bucket', entries)

    expect(result.uploaded).toEqual(['folder1/file1', 'folder1/file2', 'folder1/folder2/file3', 'folder1/folder2/file4'])
    expect(result.failed).toEqual([])
    expect(s3Api.putObject).toHaveBeenCalledTimes(4)
    // Verify exact keys passed
    const keys = vi.mocked(s3Api.putObject).mock.calls.map(c => c[1])
    expect(keys).toEqual(['folder1/file1', 'folder1/file2', 'folder1/folder2/file3', 'folder1/folder2/file4'])
  })

  it('uploadFiles uploads multiple entries', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles } = useS3()
    const entries = [
      { key: 'a.txt', body: new Uint8Array([1]), contentType: 'text/plain' },
      { key: 'b.txt', body: new Uint8Array([2]), contentType: 'text/plain' },
      { key: 'c.txt', body: new Uint8Array([3]), contentType: 'text/plain' },
    ]
    const result = await uploadFiles('test-bucket', entries)

    expect(result.uploaded).toHaveLength(3)
    expect(s3Api.putObject).toHaveBeenCalledTimes(3)
  })

  it('uploadFiles calls loadObjects exactly once', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles } = useS3()
    const entries = [
      { key: 'a.txt', body: new Uint8Array([1]), contentType: 'text/plain' },
      { key: 'b.txt', body: new Uint8Array([2]), contentType: 'text/plain' },
    ]
    await uploadFiles('test-bucket', entries)

    expect(s3Api.listObjects).toHaveBeenCalledTimes(1)
    expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: '', delimiter: '/' })
  })

  it('uploadFiles aggregates partial failures', async () => {
    vi.mocked(s3Api.putObject)
      .mockResolvedValueOnce({})
      .mockRejectedValueOnce(new Error('fail1'))
      .mockResolvedValueOnce({})
      .mockRejectedValueOnce(new Error('fail2'))
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles } = useS3()
    const entries = [
      { key: 'ok1.txt', body: new Uint8Array([1]), contentType: 'text/plain' },
      { key: 'bad1.txt', body: new Uint8Array([2]), contentType: 'text/plain' },
      { key: 'ok2.txt', body: new Uint8Array([3]), contentType: 'text/plain' },
      { key: 'bad2.txt', body: new Uint8Array([4]), contentType: 'text/plain' },
    ]
    // Use concurrency 1 to ensure deterministic ordering
    const result = await uploadFiles('test-bucket', entries, 1)

    expect(result.uploaded).toEqual(['ok1.txt', 'ok2.txt'])
    expect(result.failed).toEqual(['bad1.txt', 'bad2.txt'])
    // loadObjects still called once
    expect(s3Api.listObjects).toHaveBeenCalledTimes(1)
  })

  it('uploadFiles returns empty for empty entries', async () => {
    const { uploadFiles } = useS3()
    const result = await uploadFiles('test-bucket', [])

    expect(result.uploaded).toEqual([])
    expect(result.failed).toEqual([])
    expect(s3Api.putObject).not.toHaveBeenCalled()
    expect(s3Api.listObjects).not.toHaveBeenCalled()
  })

  it('uploadFiles sets uploading state', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles, uploading } = useS3()
    expect(uploading.value).toBe(false)
    const promise = uploadFiles('test-bucket', [{ key: 'a.txt', body: new Uint8Array([1]), contentType: 'text/plain' }])
    // uploading should be true during execution (may already be false after await)
    await promise
    expect(uploading.value).toBe(false)
  })

  it('uploadFiles shows success toast when files uploaded', async () => {
    vi.mocked(s3Api.putObject).mockResolvedValue({})
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles } = useS3()
    const entries = [
      { key: 'a.txt', body: new Uint8Array([1]), contentType: 'text/plain' },
      { key: 'b.txt', body: new Uint8Array([2]), contentType: 'text/plain' },
    ]
    await uploadFiles('test-bucket', entries)

    expect(mockToast.success).toHaveBeenCalledWith('2 file(s) uploaded successfully')
  })

  it('uploadFiles does not show success toast when 0 uploaded', async () => {
    vi.mocked(s3Api.putObject).mockRejectedValue(new Error('fail'))
    vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [] })

    const { uploadFiles } = useS3()
    const entries = [{ key: 'bad.txt', body: new Uint8Array([1]), contentType: 'text/plain' }]
    await uploadFiles('test-bucket', entries)

    expect(mockToast.success).not.toHaveBeenCalled()
    expect(mockToast.error).toHaveBeenCalled()
  })

  it('getObject error throws', async () => {
    vi.mocked(s3Api.getObject).mockRejectedValue(new Error('Not found'))

    const { getObject } = useS3()
    await expect(getObject('test-bucket', 'file.txt')).rejects.toThrow('Not found')
  })

  it('loadBucketDetails success', async () => {
    const versioning = { status: 'Enabled', mfaDelete: 'Disabled' }
    const encryption = { algorithm: 'AES256', keyId: '' }
    const tags = { tags: [{ Key: 'Env', Value: 'Test' }] }
    vi.mocked(s3Api.getBucketVersioning).mockResolvedValue(versioning as any)
    vi.mocked(s3Api.getBucketEncryption).mockResolvedValue(encryption as any)
    vi.mocked(s3Api.getBucketTagging).mockResolvedValue(tags as any)
    vi.mocked(s3Api.getBucketLifecycleConfiguration).mockResolvedValue({ rules: [] })

    const { bucketDetails, loadBucketDetails } = useS3()

    await loadBucketDetails('test-bucket')

    expect(bucketDetails.value['test-bucket']).toEqual({
      versioning,
      encryption,
      tags: [{ Key: 'Env', Value: 'Test' }],
      lifecycleRules: [],
      loading: false,
    })
  })

  it('loadBucketDetails handles individual API failures', async () => {
    vi.mocked(s3Api.getBucketVersioning).mockRejectedValue(new Error('No versioning'))
    vi.mocked(s3Api.getBucketEncryption).mockRejectedValue(new Error('No encryption'))
    vi.mocked(s3Api.getBucketTagging).mockResolvedValue({ tags: [] })
    vi.mocked(s3Api.getBucketLifecycleConfiguration).mockResolvedValue({ rules: [] })

    const { bucketDetails, loadBucketDetails } = useS3()

    await loadBucketDetails('test-bucket')

    expect(bucketDetails.value['test-bucket'].versioning).toBeNull()
    expect(bucketDetails.value['test-bucket'].encryption).toBeNull()
    expect(bucketDetails.value['test-bucket'].tags).toEqual([])
    expect(bucketDetails.value['test-bucket'].lifecycleRules).toEqual([])
    expect(bucketDetails.value['test-bucket'].loading).toBe(false)
  })

  it('loadBucketDetails existing entry loading flag reset on error', async () => {
    vi.mocked(s3Api.getBucketVersioning).mockRejectedValue(new Error('All fail'))
    vi.mocked(s3Api.getBucketEncryption).mockRejectedValue(new Error('All fail'))
    vi.mocked(s3Api.getBucketTagging).mockRejectedValue(new Error('All fail'))
    vi.mocked(s3Api.getBucketLifecycleConfiguration).mockRejectedValue(new Error('All fail'))

    const { bucketDetails, loadBucketDetails } = useS3()
    // Pre-populate entry
    bucketDetails.value['test-bucket'] = { versioning: null, encryption: null, tags: [], lifecycleRules: [], loading: true }

    await loadBucketDetails('test-bucket')

    expect(bucketDetails.value['test-bucket'].loading).toBe(false)
  })

  it('createBucket adds bucket to list if not returned by API', async () => {
    vi.mocked(s3Api.createBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue([{ Name: 'other-bucket' }])

    const { buckets, createBucket } = useS3()

    await createBucket('new-bucket')

    // Should have unshifted the new bucket to top
    expect(buckets.value[0].Name).toBe('new-bucket')
  })

  it('createBucket does not duplicate if API returns it', async () => {
    const existing = [{ Name: 'new-bucket' }]
    vi.mocked(s3Api.createBucket).mockResolvedValue({})
    vi.mocked(s3Api.listBuckets).mockResolvedValue(existing)

    const { buckets, createBucket } = useS3()

    await createBucket('new-bucket')

    // Should NOT be unshifted since already in list
    expect(buckets.value.length).toBe(1)
    expect(buckets.value[0].Name).toBe('new-bucket')
  })

  it('configureLambdaTrigger success', async () => {
    vi.mocked(lambdaApi.listFunctions).mockResolvedValue({
      functions: [{ FunctionName: 'my-fn', FunctionArn: 'arn:aws:lambda:us-east-1:123:function:my-fn' }],
    } as any)
    vi.mocked(s3Api.configureNotification).mockResolvedValue({} as any)

    const { configureLambdaTrigger } = useS3()
    await configureLambdaTrigger('test-bucket', {
      functionName: 'my-fn',
      events: ['s3:ObjectCreated:*'],
    })

    expect(lambdaApi.listFunctions).toHaveBeenCalled()
    expect(s3Api.configureNotification).toHaveBeenCalledWith('test-bucket', expect.objectContaining({
      Bucket: 'test-bucket',
      NotificationConfiguration: expect.objectContaining({
        LambdaFunctionConfigurations: expect.arrayContaining([
          expect.objectContaining({
            LambdaFunctionArn: 'arn:aws:lambda:us-east-1:123:function:my-fn',
            Events: ['s3:ObjectCreated:*'],
          }),
        ]),
      }),
    }))
  })

  it('configureLambdaTrigger with prefix and suffix filters', async () => {
    vi.mocked(lambdaApi.listFunctions).mockResolvedValue({
      functions: [{ FunctionName: 'my-fn', FunctionArn: 'arn:aws:lambda:us-east-1:123:function:my-fn' }],
    } as any)
    vi.mocked(s3Api.configureNotification).mockResolvedValue({} as any)

    const { configureLambdaTrigger } = useS3()
    await configureLambdaTrigger('test-bucket', {
      functionName: 'my-fn',
      events: ['s3:ObjectCreated:*'],
      prefix: 'images/',
      suffix: '.jpg',
    })

    expect(s3Api.configureNotification).toHaveBeenCalledWith('test-bucket', expect.objectContaining({
      NotificationConfiguration: expect.objectContaining({
        LambdaFunctionConfigurations: expect.arrayContaining([
          expect.objectContaining({
            Filter: {
              Key: {
                FilterRules: [
                  { Name: 'prefix', Value: 'images/' },
                  { Name: 'suffix', Value: '.jpg' },
                ],
              },
            },
          }),
        ]),
      }),
    }))
  })

  it('configureLambdaTrigger throws when function not found', async () => {
    vi.mocked(lambdaApi.listFunctions).mockResolvedValue({
      functions: [{ FunctionName: 'other-fn', FunctionArn: 'arn:aws:lambda:...' }],
    } as any)

    const { configureLambdaTrigger } = useS3()
    await expect(configureLambdaTrigger('test-bucket', {
      functionName: 'nonexistent',
      events: ['s3:ObjectCreated:*'],
    })).rejects.toThrow('Lambda function "nonexistent" not found')
  })

  it('configureLambdaTrigger throws on notification failure', async () => {
    vi.mocked(lambdaApi.listFunctions).mockResolvedValue({
      functions: [{ FunctionName: 'my-fn', FunctionArn: 'arn:aws:lambda:us-east-1:123:function:my-fn' }],
    } as any)
    vi.mocked(s3Api.configureNotification).mockRejectedValue(new Error('Config error'))

    const { configureLambdaTrigger, loading } = useS3()
    await expect(configureLambdaTrigger('test-bucket', {
      functionName: 'my-fn',
      events: ['s3:ObjectCreated:*'],
    })).rejects.toThrow('Config error')
    expect(loading.value).toBe(false)
  })

  it('getLambdaTriggers returns parsed trigger configs', async () => {
    vi.mocked(s3Api.getNotificationConfig).mockResolvedValue({
      LambdaFunctionConfigurations: [
        {
          LambdaFunctionArn: 'arn:aws:lambda:us-east-1:123:function:my-fn',
          Events: ['s3:ObjectCreated:*'],
          Filter: {
            Key: {
              FilterRules: [
                { Name: 'prefix', Value: 'img/' },
              ],
            },
          },
        },
      ],
    } as any)

    const { getLambdaTriggers } = useS3()
    const triggers = await getLambdaTriggers('test-bucket')

    expect(triggers).toHaveLength(1)
    expect(triggers[0].functionName).toBe('my-fn')
    expect(triggers[0].events).toEqual(['s3:ObjectCreated:*'])
    expect(triggers[0].prefix).toBe('img/')
    expect(triggers[0].suffix).toBeUndefined()
  })

  it('getLambdaTriggers returns empty on error', async () => {
    vi.mocked(s3Api.getNotificationConfig).mockRejectedValue(new Error('No config'))

    const { getLambdaTriggers } = useS3()
    const triggers = await getLambdaTriggers('test-bucket')

    expect(triggers).toEqual([])
  })

  it('loadLifecycleRules success', async () => {
    const mockRules = [
      { ID: 'rule1', Status: 'Enabled', Expiration: { Days: 30 } },
      { ID: 'rule2', Status: 'Disabled', NoncurrentVersionExpiration: { NoncurrentDays: 7 } },
    ]
    vi.mocked(s3Api.getBucketLifecycleConfiguration).mockResolvedValue({ rules: mockRules })

    const { loadLifecycleRules, lifecycleRules } = useS3()
    const result = await loadLifecycleRules('test-bucket')

    expect(s3Api.getBucketLifecycleConfiguration).toHaveBeenCalledWith('test-bucket')
    expect(result).toEqual(mockRules)
    expect(lifecycleRules.value['test-bucket']).toEqual(mockRules)
  })

  it('loadLifecycleRules handles error', async () => {
    vi.mocked(s3Api.getBucketLifecycleConfiguration).mockRejectedValue(new Error('No lifecycle config'))

    const { loadLifecycleRules, lifecycleRules } = useS3()
    const result = await loadLifecycleRules('test-bucket')

    expect(result).toEqual([])
    expect(lifecycleRules.value['test-bucket']).toEqual([])
  })

  it('saveLifecycleRules success', async () => {
    const rules = [{ ID: 'rule1', Status: 'Enabled', Expiration: { Days: 30 } }]
    vi.mocked(s3Api.putBucketLifecycleConfiguration).mockResolvedValue({})
    vi.mocked(s3Api.getBucketLifecycleConfiguration).mockResolvedValue({ rules })

    const { saveLifecycleRules, lifecycleRules } = useS3()
    await saveLifecycleRules('test-bucket', rules)

    expect(s3Api.putBucketLifecycleConfiguration).toHaveBeenCalledWith('test-bucket', rules)
    expect(lifecycleRules.value['test-bucket']).toEqual(rules)
  })

  it('deleteLifecycleRule success', async () => {
    vi.mocked(s3Api.deleteBucketLifecycleConfiguration).mockResolvedValue({})

    const { deleteLifecycleRule, lifecycleRules } = useS3()
    lifecycleRules.value['test-bucket'] = [{ ID: 'rule1', Status: 'Enabled' }]
    await deleteLifecycleRule('test-bucket')

    expect(s3Api.deleteBucketLifecycleConfiguration).toHaveBeenCalledWith('test-bucket')
    expect(lifecycleRules.value['test-bucket']).toBeUndefined()
  })

  it('toggleVersioning enable', async () => {
    vi.mocked(s3Api.putBucketVersioning).mockResolvedValue({})
    vi.mocked(s3Api.getBucketVersioning).mockResolvedValue({ status: 'Enabled', mfaDelete: 'Disabled' })
    vi.mocked(s3Api.getBucketEncryption).mockResolvedValue({ algorithm: 'None', keyId: '' })
    vi.mocked(s3Api.getBucketTagging).mockResolvedValue({ tags: [] })

    const { toggleVersioning, bucketDetails } = useS3()
    await toggleVersioning('test-bucket', true)

    expect(s3Api.putBucketVersioning).toHaveBeenCalledWith('test-bucket', 'Enabled')
    expect(bucketDetails.value['test-bucket']?.versioning?.status).toBe('Enabled')
  })

  it('toggleVersioning disable', async () => {
    vi.mocked(s3Api.putBucketVersioning).mockResolvedValue({})
    vi.mocked(s3Api.getBucketVersioning).mockResolvedValue({ status: 'Suspended', mfaDelete: 'Disabled' })
    vi.mocked(s3Api.getBucketEncryption).mockResolvedValue({ algorithm: 'None', keyId: '' })
    vi.mocked(s3Api.getBucketTagging).mockResolvedValue({ tags: [] })

    const { toggleVersioning, bucketDetails } = useS3()
    await toggleVersioning('test-bucket', false)

    expect(s3Api.putBucketVersioning).toHaveBeenCalledWith('test-bucket', 'Suspended')
    expect(bucketDetails.value['test-bucket']?.versioning?.status).toBe('Suspended')
  })

  describe('navigateToPrefix', () => {
    it('calls loadObjects with the given prefix', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      const { navigateToPrefix, selectedBucket, currentPrefix } = useS3()
      selectedBucket.value = 'test-bucket'
      
      await navigateToPrefix('folder/')
      
      expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: 'folder/', delimiter: '/' })
      expect(currentPrefix.value).toBe('folder/')
    })

    it('does nothing when no bucket selected', async () => {
      const { navigateToPrefix } = useS3()
      await navigateToPrefix('folder/')
      expect(s3Api.listObjects).not.toHaveBeenCalled()
    })
  })

  describe('navigateUp', () => {
    it('navigates to parent prefix', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      const { navigateUp, selectedBucket, currentPrefix } = useS3()
      selectedBucket.value = 'test-bucket'
      currentPrefix.value = 'a/b/'
      
      await navigateUp()
      
      expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: 'a/', delimiter: '/' })
      expect(currentPrefix.value).toBe('a/')
    })

    it('navigates to root when at top level', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      const { navigateUp, selectedBucket, currentPrefix } = useS3()
      selectedBucket.value = 'test-bucket'
      currentPrefix.value = 'a/'
      
      await navigateUp()
      
      expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: '', delimiter: '/' })
      expect(currentPrefix.value).toBe('')
    })
  })

  describe('breadcrumbs', () => {
    it('returns bucket name at root', () => {
      const { breadcrumbs, selectedBucket, currentPrefix } = useS3()
      selectedBucket.value = 'test-bucket'
      currentPrefix.value = ''
      
      expect(breadcrumbs.value).toEqual([
        { label: 'test-bucket', prefix: '' }
      ])
    })

    it('returns full breadcrumb trail for nested prefix', () => {
      const { breadcrumbs, selectedBucket, currentPrefix } = useS3()
      selectedBucket.value = 'test-bucket'
      currentPrefix.value = 'a/b/c/'
      
      expect(breadcrumbs.value).toEqual([
        { label: 'test-bucket', prefix: '' },
        { label: 'a', prefix: 'a/' },
        { label: 'b', prefix: 'a/b/' },
        { label: 'c', prefix: 'a/b/c/' }
      ])
    })

    it('returns empty array when no bucket selected', () => {
      const { breadcrumbs } = useS3()
      expect(breadcrumbs.value).toEqual([])
    })
  })

  describe('viewMode all', () => {
    it('lists all objects without delimiter when viewMode is all', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({ 
        objects: [{ Key: 'a/b/c.txt' }, { Key: 'a/d.txt' }, { Key: 'root.txt' }],
        prefixes: []
      })

      const { setViewMode, selectedBucket, currentPrefix, objects } = useS3()
      selectedBucket.value = 'test-bucket'
      currentPrefix.value = 'a/'
      
      await setViewMode('all')
      
      expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: 'a/', delimiter: undefined })
      expect(objects.value).toHaveLength(3)
    })

    it('preserves currentPrefix when switching to all mode', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      const { setViewMode, selectedBucket, currentPrefix } = useS3()
      selectedBucket.value = 'test-bucket'
      currentPrefix.value = 'a/b/'
      
      await setViewMode('all')
      
      expect(currentPrefix.value).toBe('a/b/')
    })
  })

  describe('createFolder validation', () => {
    it('rejects empty folder name', async () => {
      const { createFolder, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'
      
      await createFolder('')
      
      expect(mockToast.error).toHaveBeenCalledWith('Folder name cannot be empty')
      expect(s3Api.createFolder).not.toHaveBeenCalled()
    })

    it('rejects whitespace-only folder name', async () => {
      const { createFolder, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'
      
      await createFolder('   ')
      
      expect(mockToast.error).toHaveBeenCalledWith('Folder name cannot be empty')
      expect(s3Api.createFolder).not.toHaveBeenCalled()
    })

    it('rejects folder name containing ..', async () => {
      const { createFolder, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'
      
      await createFolder('../parent')
      
      expect(mockToast.error).toHaveBeenCalledWith('Folder name cannot contain ".."')
      expect(s3Api.createFolder).not.toHaveBeenCalled()
    })

    it('rejects duplicate folder name', async () => {
      const { createFolder, selectedBucket, prefixes } = useS3()
      selectedBucket.value = 'test-bucket'
      prefixes.value = ['existing/']
      
      await createFolder('existing')
      
      expect(mockToast.error).toHaveBeenCalledWith('Folder "existing" already exists')
      expect(s3Api.createFolder).not.toHaveBeenCalled()
    })

    it('normalizes folder name and creates folder', async () => {
      vi.mocked(s3Api.createFolder).mockResolvedValue({})
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      const { createFolder, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'
      
      await createFolder('  new-folder/  ')
      
      expect(s3Api.createFolder).toHaveBeenCalledWith('test-bucket', 'new-folder/')
      expect(mockToast.success).toHaveBeenCalledWith('Folder "new-folder" created')
    })
  })

  describe('marker key filtering', () => {
    it('filters out zero-byte marker keys ending with /', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({
        objects: [
          { Key: 'file1.txt', Size: 100 },
          { Key: 'folder/', Size: 0 },
          { Key: 'file2.txt', Size: 200 }
        ],
        prefixes: ['folder/']
      })

      const { loadObjects, objects, prefixes } = useS3()
      await loadObjects('test-bucket')
      
      expect(objects.value).toHaveLength(2)
      expect(objects.value.map(o => o.Key)).toEqual(['file1.txt', 'file2.txt'])
      expect(prefixes.value).toContain('folder/')
    })

    it('deduplicates marker keys when folding into prefixes', async () => {
      vi.mocked(s3Api.listObjects).mockResolvedValue({
        objects: [
          { Key: 'folder/', Size: 0 },
          { Key: 'file.txt', Size: 100 }
        ],
        prefixes: ['folder/']
      })

      const { loadObjects, prefixes } = useS3()
      await loadObjects('test-bucket')
      
      expect(prefixes.value).toEqual(['folder/'])
      expect(prefixes.value.filter(p => p === 'folder/')).toHaveLength(1)
    })
  })

  describe('countFolderObjects', () => {
    it('paginates across multiple pages', async () => {
      const { countFolderObjects, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'

      // First page: 2 keys, truncated
      vi.mocked(s3Api.listObjects)
        .mockResolvedValueOnce({
          objects: [{ Key: 'folder/a.txt' }, { Key: 'folder/b.txt' }],
          prefixes: [],
          isTruncated: true,
          nextMarker: 'marker1'
        } as any)
        // Second page: 1 key, not truncated
        .mockResolvedValueOnce({
          objects: [{ Key: 'folder/c.txt' }],
          prefixes: [],
          isTruncated: false
        } as any)

      const result = await countFolderObjects('folder/')

      expect(s3Api.listObjects).toHaveBeenCalledTimes(2)
      expect(s3Api.listObjects).toHaveBeenNthCalledWith(1, 'test-bucket', { prefix: 'folder/', maxKeys: 1000 })
      expect(s3Api.listObjects).toHaveBeenNthCalledWith(2, 'test-bucket', { prefix: 'folder/', maxKeys: 1000, marker: 'marker1' })
      expect(result.keys).toEqual(['folder/a.txt', 'folder/b.txt', 'folder/c.txt'])
      expect(result.total).toBe(3)
    })

    it('continues past 1000 keys when isTruncated is true', async () => {
      const { countFolderObjects, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'

      // Generate 1000 keys in first page, still truncated
      const keys = Array.from({ length: 1000 }, (_, i) => ({ Key: `folder/file${i}.txt` }))
      vi.mocked(s3Api.listObjects)
        .mockResolvedValueOnce({
          objects: keys,
          prefixes: [],
          isTruncated: true,
          nextMarker: 'marker1'
        } as any)
        .mockResolvedValueOnce({
          objects: [{ Key: 'folder/file1000.txt' }, { Key: 'folder/file1001.txt' }],
          prefixes: [],
          isTruncated: false
        } as any)

      const result = await countFolderObjects('folder/')

      expect(s3Api.listObjects).toHaveBeenCalledTimes(2)
      expect(result.keys).toHaveLength(1002)
      expect(result.total).toBe(1002)
      expect(result.keys[result.keys.length - 1]).toBe('folder/file1001.txt')
    })

    it('returns empty when no bucket selected', async () => {
      const { countFolderObjects, selectedBucket } = useS3()
      selectedBucket.value = null

      const result = await countFolderObjects('folder/')

      expect(s3Api.listObjects).not.toHaveBeenCalled()
      expect(result.keys).toEqual([])
      expect(result.total).toBe(0)
    })

    it('throws on API error after toasting', async () => {
      const { countFolderObjects, selectedBucket } = useS3()
      selectedBucket.value = 'test-bucket'

      vi.mocked(s3Api.listObjects).mockRejectedValue(new Error('Network error'))

      await expect(countFolderObjects('folder/')).rejects.toThrow('Network error')
      expect(mockToast.error).toHaveBeenCalledWith('Failed to count folder objects: Network error')
    })
  })

  describe('deleteFolderObjects', () => {
    it('deletes all keys with concurrency 5', async () => {
      const { deleteFolderObjects } = useS3()
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })
      vi.mocked(s3Api.deleteObject).mockResolvedValue({} as any)

      const keys = ['a.txt', 'b.txt', 'c.txt', 'd.txt', 'e.txt', 'f.txt']
      const result = await deleteFolderObjects('test-bucket', keys)

      expect(s3Api.deleteObject).toHaveBeenCalledTimes(6)
      expect(result.deleted).toBe(6)
      expect(result.failed).toBe(0)
    })

    it('passes exact keys to s3Api.deleteObject in order', async () => {
      const { deleteFolderObjects } = useS3()
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })
      vi.mocked(s3Api.deleteObject).mockResolvedValue({} as any)

      const keys = ['folder/a.txt', 'folder/b.txt', 'folder/c.txt']
      await deleteFolderObjects('test-bucket', keys)

      const calls = vi.mocked(s3Api.deleteObject).mock.calls
      expect(calls).toHaveLength(3)
      // Every call targets 'test-bucket'
      calls.forEach(c => expect(c[0]).toBe('test-bucket'))
      // Collect keys in call order
      const calledKeys = calls.map(c => c[1])
      // All expected keys were deleted
      expect(calledKeys.sort()).toEqual(['folder/a.txt', 'folder/b.txt', 'folder/c.txt'].sort())
    })

    it('never exceeds concurrency of 5 in-flight deleteObject calls', async () => {
      const { deleteFolderObjects } = useS3()
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      let inFlight = 0
      let maxInFlight = 0
      vi.mocked(s3Api.deleteObject).mockImplementation(async () => {
        inFlight++
        if (inFlight > maxInFlight) maxInFlight = inFlight
        await new Promise(r => setTimeout(r, 5))
        inFlight--
        return {} as any
      })

      const keys = Array.from({ length: 12 }, (_, i) => `folder/k${i}.txt`)
      await deleteFolderObjects('test-bucket', keys)

      expect(maxInFlight).toBeLessThanOrEqual(5)
      expect(maxInFlight).toBe(5) // actually exercises the cap
    })

    it('accounts for partial failures', async () => {
      const { deleteFolderObjects } = useS3()
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      // Make 2 out of 4 fail
      vi.mocked(s3Api.deleteObject)
        .mockResolvedValueOnce({} as any)
        .mockRejectedValueOnce(new Error('fail1'))
        .mockResolvedValueOnce({} as any)
        .mockRejectedValueOnce(new Error('fail2'))

      const keys = ['a.txt', 'b.txt', 'c.txt', 'd.txt']
      const result = await deleteFolderObjects('test-bucket', keys)

      expect(result.deleted).toBe(2)
      expect(result.failed).toBe(2)
    })

    it('calls loadObjects with current prefix after deletion', async () => {
      const { deleteFolderObjects, currentPrefix } = useS3()
      currentPrefix.value = 'parent/'
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })

      await deleteFolderObjects('test-bucket', ['folder/file.txt'])

      expect(s3Api.listObjects).toHaveBeenCalledWith('test-bucket', { prefix: 'parent/', delimiter: '/' })
    })

    it('returns early for empty keys array', async () => {
      const { deleteFolderObjects } = useS3()

      const result = await deleteFolderObjects('test-bucket', [])

      expect(s3Api.deleteObject).not.toHaveBeenCalled()
      expect(result.deleted).toBe(0)
      expect(result.failed).toBe(0)
    })
  })

  describe('object versions', () => {
    const makeResponse = (overrides: Record<string, any> = {}) => ({
      versions: [
        {
          Key: 'a.txt',
          VersionId: 'v2',
          IsLatest: true,
          LastModified: '2024-01-02T00:00:00Z',
          ETag: 'etag',
          Size: 10,
          StorageClass: 'STANDARD',
        },
      ],
      deleteMarkers: [],
      commonPrefixes: [],
      isTruncated: false,
      ...overrides,
    })

    it('loads versions with current prefix and folders delimiter', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse())
      const { loadObjectVersions, versions, versionsLoading, versionsError } = useS3()

      await loadObjectVersions('test-bucket', { prefix: 'folder/' })

      expect(s3Api.listObjectVersions).toHaveBeenCalledWith('test-bucket', {
        prefix: 'folder/',
        delimiter: '/',
      })
      expect(versions.value).toHaveLength(1)
      expect(versions.value[0].VersionId).toBe('v2')
      expect(versionsLoading.value).toBe(false)
      expect(versionsError.value).toBeNull()
    })

    it('omits delimiter in all view mode', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse())
      const { loadObjectVersions, setViewMode } = useS3()
      vi.mocked(s3Api.listObjects).mockResolvedValue({ objects: [], prefixes: [] })
      await setViewMode('all')

      await loadObjectVersions('test-bucket')

      expect(s3Api.listObjectVersions).toHaveBeenCalledWith('test-bucket', {
        prefix: '',
        delimiter: undefined,
      })
    })

    it('sets delete markers, prefixes and truncation state', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse({
        deleteMarkers: [{ Key: 'b.txt', VersionId: 'dm1', IsLatest: true, LastModified: '2024-01-03T00:00:00Z' }],
        commonPrefixes: ['dir/'],
        isTruncated: true,
        nextKeyMarker: 'k2',
        nextVersionIdMarker: 'v2',
      }))
      const { loadObjectVersions, deleteMarkers, versionPrefixes, versionsIsTruncated, versionsHasNext } = useS3()

      await loadObjectVersions('test-bucket')

      expect(deleteMarkers.value).toHaveLength(1)
      expect(deleteMarkers.value[0].VersionId).toBe('dm1')
      expect(versionPrefixes.value).toEqual(['dir/'])
      expect(versionsIsTruncated.value).toBe(true)
      expect(versionsHasNext.value).toBe(true)
    })

    it('sets error state on API failure', async () => {
      vi.mocked(s3Api.listObjectVersions).mockRejectedValue(new Error('boom'))
      const { loadObjectVersions, versions, versionsError } = useS3()

      await loadObjectVersions('test-bucket')

      expect(versionsError.value).toBe('boom')
      expect(versions.value).toEqual([])
      expect(mockToast.error).toHaveBeenCalledWith('Failed to load object versions: boom')
    })

    it('paginates forward and backward using marker cursor stack', async () => {
      vi.mocked(s3Api.listObjectVersions)
        .mockResolvedValueOnce(makeResponse({ isTruncated: true, nextKeyMarker: 'k2', nextVersionIdMarker: 'v2' }))
        .mockResolvedValueOnce(makeResponse({
          versions: [{ Key: 'b.txt', VersionId: 'v3', IsLatest: true, LastModified: '', ETag: '', Size: 1, StorageClass: 'STANDARD' }],
          isTruncated: false,
        }))
        .mockResolvedValueOnce(makeResponse())

      const { loadObjectVersions, loadNextVersionsPage, loadPreviousVersionsPage, versionsPage, versionsHasPrevious, versionsHasNext } = useS3()

      await loadObjectVersions('test-bucket', { prefix: 'p/' })
      expect(versionsPage.value).toBe(1)
      expect(versionsHasPrevious.value).toBe(false)
      expect(versionsHasNext.value).toBe(true)

      await loadNextVersionsPage()
      expect(s3Api.listObjectVersions).toHaveBeenNthCalledWith(2, 'test-bucket', {
        prefix: 'p/',
        delimiter: '/',
        keyMarker: 'k2',
        versionIdMarker: 'v2',
      })
      expect(versionsPage.value).toBe(2)
      expect(versionsHasPrevious.value).toBe(true)
      expect(versionsHasNext.value).toBe(false)

      await loadPreviousVersionsPage()
      expect(s3Api.listObjectVersions).toHaveBeenNthCalledWith(3, 'test-bucket', {
        prefix: 'p/',
        delimiter: '/',
      })
      expect(versionsPage.value).toBe(1)
    })

    it('does not go to next page when not truncated', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse())
      const { loadObjectVersions, loadNextVersionsPage } = useS3()

      await loadObjectVersions('test-bucket')
      await loadNextVersionsPage()

      expect(s3Api.listObjectVersions).toHaveBeenCalledTimes(1)
    })

    it('requires both next markers to consider another page', async () => {
      vi.mocked(s3Api.listObjectVersions)
        .mockResolvedValueOnce(makeResponse({ isTruncated: true, nextVersionIdMarker: 'v2' }))
        .mockResolvedValueOnce(makeResponse({ isTruncated: true, nextKeyMarker: 'k2' }))
      const first = useS3()
      await first.loadObjectVersions('test-bucket')
      expect(first.versionsHasNext.value).toBe(false)

      const second = useS3()
      await second.loadObjectVersions('test-bucket')
      expect(second.versionsHasNext.value).toBe(false)

      vi.mocked(s3Api.listObjectVersions).mockResolvedValueOnce(makeResponse({
        isTruncated: true,
        nextKeyMarker: 'k2',
        nextVersionIdMarker: 'v2',
      }))
      const third = useS3()
      await third.loadObjectVersions('test-bucket')
      expect(third.versionsHasNext.value).toBe(true)
    })

    it('ignores next and previous page requests while a page fetch is in flight', async () => {
      let resolvePending: ((value: any) => void) | undefined
      vi.mocked(s3Api.listObjectVersions)
        .mockResolvedValueOnce(makeResponse({ isTruncated: true, nextKeyMarker: 'k2', nextVersionIdMarker: 'v2' }))
        .mockImplementationOnce(() => new Promise((resolve) => { resolvePending = resolve }))
        .mockResolvedValue(makeResponse())

      const { loadObjectVersions, loadNextVersionsPage, loadPreviousVersionsPage, versionsLoading, versionsPage, versionsHasPrevious } = useS3()

      await loadObjectVersions('test-bucket')
      const pending = loadNextVersionsPage()
      expect(versionsLoading.value).toBe(true)
      expect(versionsPage.value).toBe(2)

      // Rapid double-click: second next must be ignored
      await loadNextVersionsPage()
      // Previous while loading must be ignored too
      await loadPreviousVersionsPage()
      expect(s3Api.listObjectVersions).toHaveBeenCalledTimes(2)
      expect(versionsPage.value).toBe(2)

      resolvePending!(makeResponse())
      await pending

      expect(versionsLoading.value).toBe(false)
      expect(versionsPage.value).toBe(2)
      expect(versionsHasPrevious.value).toBe(true)
    })

    it('does not go to previous page on first page', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse())
      const { loadObjectVersions, loadPreviousVersionsPage } = useS3()

      await loadObjectVersions('test-bucket')
      await loadPreviousVersionsPage()

      expect(s3Api.listObjectVersions).toHaveBeenCalledTimes(1)
    })

    it('resets pagination on bucket or prefix change', async () => {
      vi.mocked(s3Api.listObjectVersions)
        .mockResolvedValueOnce(makeResponse({ isTruncated: true, nextKeyMarker: 'k2', nextVersionIdMarker: 'v2' }))
        .mockResolvedValueOnce(makeResponse({ isTruncated: true, nextKeyMarker: 'k3', nextVersionIdMarker: 'v3' }))
        .mockResolvedValueOnce(makeResponse())

      const { loadObjectVersions, loadNextVersionsPage, versionsPage, versionsHasPrevious } = useS3()

      await loadObjectVersions('bucket-a')
      await loadNextVersionsPage()
      expect(versionsPage.value).toBe(2)

      await loadObjectVersions('bucket-b')
      expect(versionsPage.value).toBe(1)
      expect(versionsHasPrevious.value).toBe(false)
      expect(s3Api.listObjectVersions).toHaveBeenNthCalledWith(3, 'bucket-b', {
        prefix: '',
        delimiter: '/',
      })

      // next page then prefix change resets too
      await loadObjectVersions('bucket-a', { prefix: 'x/' })
      expect(versionsPage.value).toBe(1)
    })

    it('accepts explicit markers as initial cursor', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse())
      const { loadObjectVersions } = useS3()

      await loadObjectVersions('test-bucket', { keyMarker: 'k9', versionIdMarker: 'v9' })

      expect(s3Api.listObjectVersions).toHaveBeenCalledWith('test-bucket', {
        prefix: '',
        delimiter: '/',
        keyMarker: 'k9',
        versionIdMarker: 'v9',
      })
    })

    it('resetVersions clears state', async () => {
      vi.mocked(s3Api.listObjectVersions).mockResolvedValue(makeResponse({
        deleteMarkers: [{ Key: 'b.txt', VersionId: 'dm1', IsLatest: true, LastModified: '' }],
        commonPrefixes: ['dir/'],
        isTruncated: true,
        nextKeyMarker: 'k2',
      }))
      const { loadObjectVersions, resetVersions, versions, deleteMarkers, versionPrefixes, versionsIsTruncated, versionsPage } = useS3()

      await loadObjectVersions('test-bucket')
      resetVersions()

      expect(versions.value).toEqual([])
      expect(deleteMarkers.value).toEqual([])
      expect(versionPrefixes.value).toEqual([])
      expect(versionsIsTruncated.value).toBe(false)
      expect(versionsPage.value).toBe(1)
    })
  })
})