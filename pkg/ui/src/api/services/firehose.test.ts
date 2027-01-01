import { describe, it, expect, vi, beforeEach } from 'vitest'

const mockFetch = vi.fn()
globalThis.fetch = mockFetch

function mockResponse(data: any, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    statusText: status === 200 ? 'OK' : 'Error',
    json: () => Promise.resolve(data),
    text: () => Promise.resolve(typeof data === 'string' ? data : JSON.stringify(data)),
    headers: new Headers({ 'content-type': 'application/json' }),
  }
}

import {
  listDeliveryStreams,
  createDeliveryStream,
  describeDeliveryStream,
  deleteDeliveryStream,
  updateDestination,
  startDeliveryStreamEncryption,
  stopDeliveryStreamEncryption,
  listTagsForDeliveryStream,
  tagDeliveryStream,
  untagDeliveryStream,
  putRecord,
} from './firehose'

describe('Firehose Service', () => {
  beforeEach(() => {
    mockFetch.mockReset()
  })

  describe('listDeliveryStreams', () => {
    it('GET /firehose/streams returns stream names', async () => {
      mockFetch.mockResolvedValue(
        mockResponse({ DeliveryStreamNames: ['stream-a', 'stream-b'], HasMoreDeliveryStreams: false }),
      )
      const result = await listDeliveryStreams()
      expect(result.DeliveryStreamNames).toHaveLength(2)
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('GET')
    })

    it('passes exclusiveStartDeliveryStreamName and limit query params', async () => {
      mockFetch.mockResolvedValue(mockResponse({ DeliveryStreamNames: [] }))
      await listDeliveryStreams({ exclusiveStartDeliveryStreamName: 'stream-a', limit: 25 })
      const url = mockFetch.mock.calls[0][0] as string
      expect(url).toContain('/firehose/streams?')
      expect(url).toContain('exclusiveStartDeliveryStreamName=stream-a')
      expect(url).toContain('limit=25')
    })
  })

  describe('createDeliveryStream', () => {
    it('POST /firehose/streams with DirectPut + ExtendedS3 destination', async () => {
      mockFetch.mockResolvedValue(mockResponse({ DeliveryStreamARN: 'arn:aws:firehose:us-east-1:000000000000:deliverystream/my-stream' }))
      const result = await createDeliveryStream({
        DeliveryStreamName: 'my-stream',
        DeliveryStreamType: 'DirectPut',
        ExtendedS3DestinationConfiguration: {
          RoleARN: 'arn:aws:iam::000000000000:role/firehose-delivery-role',
          BucketARN: 'arn:aws:s3:::my-bucket',
          Prefix: 'logs/',
          BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
          CompressionFormat: 'UNCOMPRESSED',
        },
        Tags: [{ Key: 'env', Value: 'dev' }],
      })
      expect(result.DeliveryStreamARN).toContain('my-stream')
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('POST')
      const body = JSON.parse(mockFetch.mock.calls[0][1].body)
      expect(body.DeliveryStreamName).toBe('my-stream')
      expect(body.DeliveryStreamType).toBe('DirectPut')
      expect(body.ExtendedS3DestinationConfiguration.BucketARN).toBe('arn:aws:s3:::my-bucket')
      expect(body.ExtendedS3DestinationConfiguration.BufferingHints).toEqual({
        SizeInMBs: 5,
        IntervalInSeconds: 300,
      })
      expect(body.Tags).toEqual([{ Key: 'env', Value: 'dev' }])
    })
  })

  describe('describeDeliveryStream', () => {
    it('GET /firehose/streams/{streamName} returns description', async () => {
      mockFetch.mockResolvedValue(
        mockResponse({ DeliveryStreamDescription: { DeliveryStreamName: 'my-stream', DeliveryStreamStatus: 'ACTIVE' } }),
      )
      const result = await describeDeliveryStream('my-stream')
      expect(result.DeliveryStreamDescription?.DeliveryStreamStatus).toBe('ACTIVE')
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('GET')
    })

    it('encodes stream names with special characters', async () => {
      mockFetch.mockResolvedValue(mockResponse({ DeliveryStreamDescription: {} }))
      await describeDeliveryStream('stream/a b')
      expect(mockFetch.mock.calls[0][0]).toContain('/firehose/streams/stream%2Fa%20b')
    })
  })

  describe('deleteDeliveryStream', () => {
    it('DELETE /firehose/streams/{streamName}', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await deleteDeliveryStream('my-stream')
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('DELETE')
    })
  })

  describe('updateDestination', () => {
    it('PUT /firehose/streams/{streamName}/destination with version + destination id + update', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await updateDestination('my-stream', {
        CurrentDeliveryStreamVersionId: '1',
        DestinationId: 'destinationId-000000000001',
        ExtendedS3DestinationUpdate: {
          BucketARN: 'arn:aws:s3:::new-bucket',
          Prefix: 'new/',
          BufferingHints: { SizeInMBs: 10, IntervalInSeconds: 60 },
          CompressionFormat: 'GZIP',
        },
      })
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream\/destination$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('PUT')
      const body = JSON.parse(mockFetch.mock.calls[0][1].body)
      expect(body.CurrentDeliveryStreamVersionId).toBe('1')
      expect(body.DestinationId).toBe('destinationId-000000000001')
      expect(body.ExtendedS3DestinationUpdate.BucketARN).toBe('arn:aws:s3:::new-bucket')
      expect(body.ExtendedS3DestinationUpdate.CompressionFormat).toBe('GZIP')
    })
  })

  describe('encryption', () => {
    it('POST /firehose/streams/{streamName}/encryption with key type', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await startDeliveryStreamEncryption('my-stream', { KeyType: 'AWS_OWNED_CMK' })
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream\/encryption$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('POST')
      const body = JSON.parse(mockFetch.mock.calls[0][1].body)
      expect(body.DeliveryStreamEncryptionConfigurationInput.KeyType).toBe('AWS_OWNED_CMK')
    })

    it('POST /firehose/streams/{streamName}/encryption without input posts empty body', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await startDeliveryStreamEncryption('my-stream')
      const body = JSON.parse(mockFetch.mock.calls[0][1].body)
      expect(body).toEqual({})
    })

    it('DELETE /firehose/streams/{streamName}/encryption', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await stopDeliveryStreamEncryption('my-stream')
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream\/encryption$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('DELETE')
    })
  })

  describe('tags', () => {
    it('GET /firehose/streams/{streamName}/tags returns tags', async () => {
      mockFetch.mockResolvedValue(
        mockResponse({ Tags: [{ Key: 'env', Value: 'dev' }], HasMoreTags: false }),
      )
      const result = await listTagsForDeliveryStream('my-stream')
      expect(result.Tags).toEqual([{ Key: 'env', Value: 'dev' }])
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream\/tags$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('GET')
    })

    it('GET tags passes exclusiveStartTagKey and limit', async () => {
      mockFetch.mockResolvedValue(mockResponse({ Tags: [] }))
      await listTagsForDeliveryStream('my-stream', { exclusiveStartTagKey: 'env', limit: 10 })
      const url = mockFetch.mock.calls[0][0] as string
      expect(url).toContain('exclusiveStartTagKey=env')
      expect(url).toContain('limit=10')
    })

    it('POST /firehose/streams/{streamName}/tags sends Tags array', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await tagDeliveryStream('my-stream', [{ Key: 'team', Value: 'data' }])
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream\/tags$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('POST')
      const body = JSON.parse(mockFetch.mock.calls[0][1].body)
      expect(body.Tags).toEqual([{ Key: 'team', Value: 'data' }])
    })

    it('DELETE /firehose/streams/{streamName}/tags repeats tagKeys', async () => {
      mockFetch.mockResolvedValue(mockResponse({}))
      await untagDeliveryStream('my-stream', ['env', 'team'])
      const url = mockFetch.mock.calls[0][0] as string
      expect(url).toContain('/firehose/streams/my-stream/tags?')
      expect(url).toContain('tagKeys=env')
      expect(url).toContain('tagKeys=team')
      expect(mockFetch.mock.calls[0][1].method).toBe('DELETE')
    })
  })

  describe('putRecord', () => {
    it('POST /firehose/streams/{streamName}/records base64-encodes Data', async () => {
      mockFetch.mockResolvedValue(mockResponse({ RecordId: 'rec-1' }))
      const result = await putRecord('my-stream', '{"hello":"world"}')
      expect(result.RecordId).toBe('rec-1')
      expect(mockFetch.mock.calls[0][0]).toMatch(/\/firehose\/streams\/my-stream\/records$/)
      expect(mockFetch.mock.calls[0][1].method).toBe('POST')
      const body = JSON.parse(mockFetch.mock.calls[0][1].body)
      expect(body.Data).toBe(btoa('{"hello":"world"}'))
      expect(atob(body.Data)).toBe('{"hello":"world"}')
    })
  })

  describe('errors', () => {
    it('throws APIError with the server error message', async () => {
      mockFetch.mockResolvedValue(mockResponse({ error: 'Failed to list delivery streams' }, 500))
      await expect(listDeliveryStreams()).rejects.toThrow('Failed to list delivery streams')
    })

    it('throws APIError when fetch rejects', async () => {
      mockFetch.mockRejectedValue(new Error('network down'))
      await expect(listDeliveryStreams()).rejects.toThrow(/Failed to GET/)
    })

    it('returns empty object for empty response body', async () => {
      mockFetch.mockResolvedValue({
        ok: true,
        status: 200,
        text: () => Promise.resolve(''),
      })
      await expect(deleteDeliveryStream('my-stream')).resolves.toEqual({})
    })
  })
})
