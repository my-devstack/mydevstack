/**
 * Firehose Service API Client
 * REST HTTP client for Amazon Data Firehose via Go proxy
 * @module api/services/firehose
 */

import { PROXY_BACKEND } from '@/config'
import { APIError } from '../client'

import type {
  FirehoseTag,
  FirehoseBufferingHints,
  FirehoseEncryptionConfiguration,
  FirehoseExtendedS3DestinationConfiguration,
  FirehoseExtendedS3DestinationUpdate,
  FirehoseEncryptionConfigurationInput,
  FirehoseCreateDeliveryStreamInput,
  FirehoseListDeliveryStreamsOutput,
  FirehoseCreateDeliveryStreamOutput,
  FirehoseUpdateDestinationInput,
  FirehoseDeliveryStreamEncryptionConfiguration,
  FirehoseDestinationDescription,
  FirehoseDeliveryStreamDescription,
  FirehoseDescribeDeliveryStreamOutput,
  FirehoseListTagsForDeliveryStreamOutput,
  FirehosePutRecordOutput,
} from '../types/aws'

export type {
  FirehoseTag,
  FirehoseBufferingHints,
  FirehoseEncryptionConfiguration,
  FirehoseExtendedS3DestinationConfiguration,
  FirehoseExtendedS3DestinationUpdate,
  FirehoseEncryptionConfigurationInput,
  FirehoseCreateDeliveryStreamInput,
  FirehoseListDeliveryStreamsOutput,
  FirehoseCreateDeliveryStreamOutput,
  FirehoseUpdateDestinationInput,
  FirehoseDeliveryStreamEncryptionConfiguration,
  FirehoseDestinationDescription,
  FirehoseDeliveryStreamDescription,
  FirehoseDescribeDeliveryStreamOutput,
  FirehoseListTagsForDeliveryStreamOutput,
  FirehosePutRecordOutput,
}

export type CreateDeliveryStreamInput = FirehoseCreateDeliveryStreamInput
export type ListDeliveryStreamsOutput = FirehoseListDeliveryStreamsOutput
export type CreateDeliveryStreamOutput = FirehoseCreateDeliveryStreamOutput
export type UpdateDestinationInput = FirehoseUpdateDestinationInput
export type DescribeDeliveryStreamOutput = FirehoseDescribeDeliveryStreamOutput
export type ListTagsForDeliveryStreamOutput = FirehoseListTagsForDeliveryStreamOutput
export type PutDeliveryStreamRecordOutput = FirehosePutRecordOutput
export type DeliveryStreamDescription = FirehoseDeliveryStreamDescription
export type DestinationDescription = FirehoseDestinationDescription
export type DeliveryStreamEncryptionConfiguration = FirehoseDeliveryStreamEncryptionConfiguration

function enc(s: string): string {
  return encodeURIComponent(s)
}

/** UTF-8 safe base64 encoding (record Data is base64 on the wire). */
function base64Encode(text: string): string {
  const bytes = new TextEncoder().encode(text)
  let binary = ''
  bytes.forEach((b) => {
    binary += String.fromCharCode(b)
  })
  return btoa(binary)
}

export class FirehoseService {
  private baseUrl: string

  constructor() {
    this.baseUrl = PROXY_BACKEND.replace(/\/$/, '')
  }

  private async request<T = any>(method: string, path: string, body?: object): Promise<T> {
    const url = `${this.baseUrl}${path}`
    const fetchOptions: RequestInit = { method }
    if (body !== undefined) {
      fetchOptions.headers = { 'Content-Type': 'application/json' }
      fetchOptions.body = JSON.stringify(body)
    }
    try {
      const response = await fetch(url, fetchOptions)
      if (!response.ok) {
        let message = `Firehose ${method} ${path} failed with status ${response.status}`
        try {
          const errorText = await response.text()
          if (errorText) {
            try {
              const parsed = JSON.parse(errorText)
              if (parsed && typeof parsed.error === 'string' && parsed.error) {
                message = parsed.error
              } else {
                message = errorText
              }
            } catch {
              message = errorText
            }
          }
        } catch {
          // keep fallback message
        }
        throw new APIError(message, response.status, 'firehose')
      }
      const text = await response.text()
      if (!text) return {} as T
      return JSON.parse(text) as T
    } catch (error) {
      if (error instanceof APIError) throw error
      console.error(`Firehose ${method} ${path} error:`, error)
      throw new APIError(`Failed to ${method} ${path}`, 500, 'firehose')
    }
  }

  async listDeliveryStreams(options?: {
    exclusiveStartDeliveryStreamName?: string
    limit?: number
  }): Promise<FirehoseListDeliveryStreamsOutput> {
    const qs = new URLSearchParams()
    if (options?.exclusiveStartDeliveryStreamName) {
      qs.set('exclusiveStartDeliveryStreamName', options.exclusiveStartDeliveryStreamName)
    }
    if (options?.limit !== undefined) qs.set('limit', String(options.limit))
    const query = qs.toString()
    return this.request('GET', `/firehose/streams${query ? `?${query}` : ''}`)
  }

  async createDeliveryStream(input: FirehoseCreateDeliveryStreamInput): Promise<FirehoseCreateDeliveryStreamOutput> {
    return this.request('POST', '/firehose/streams', input)
  }

  async describeDeliveryStream(streamName: string): Promise<FirehoseDescribeDeliveryStreamOutput> {
    return this.request('GET', `/firehose/streams/${enc(streamName)}`)
  }

  async deleteDeliveryStream(streamName: string): Promise<any> {
    return this.request('DELETE', `/firehose/streams/${enc(streamName)}`)
  }

  async updateDestination(streamName: string, input: FirehoseUpdateDestinationInput): Promise<any> {
    return this.request('PUT', `/firehose/streams/${enc(streamName)}/destination`, input)
  }

  async startDeliveryStreamEncryption(
    streamName: string,
    input?: FirehoseEncryptionConfigurationInput,
  ): Promise<any> {
    const body = input ? { DeliveryStreamEncryptionConfigurationInput: input } : {}
    return this.request('POST', `/firehose/streams/${enc(streamName)}/encryption`, body)
  }

  async stopDeliveryStreamEncryption(streamName: string): Promise<any> {
    return this.request('DELETE', `/firehose/streams/${enc(streamName)}/encryption`)
  }

  async listTagsForDeliveryStream(
    streamName: string,
    options?: { exclusiveStartTagKey?: string; limit?: number },
  ): Promise<FirehoseListTagsForDeliveryStreamOutput> {
    const qs = new URLSearchParams()
    if (options?.exclusiveStartTagKey) qs.set('exclusiveStartTagKey', options.exclusiveStartTagKey)
    if (options?.limit !== undefined) qs.set('limit', String(options.limit))
    const query = qs.toString()
    return this.request('GET', `/firehose/streams/${enc(streamName)}/tags${query ? `?${query}` : ''}`)
  }

  async tagDeliveryStream(streamName: string, tags: FirehoseTag[]): Promise<any> {
    return this.request('POST', `/firehose/streams/${enc(streamName)}/tags`, { Tags: tags })
  }

  async untagDeliveryStream(streamName: string, tagKeys: string[]): Promise<any> {
    const qs = new URLSearchParams()
    for (const key of tagKeys) qs.append('tagKeys', key)
    return this.request('DELETE', `/firehose/streams/${enc(streamName)}/tags?${qs.toString()}`)
  }

  /**
   * Put a single record. `data` is plain text; it is base64-encoded for the API.
   */
  async putRecord(streamName: string, data: string): Promise<FirehosePutRecordOutput> {
    return this.request('POST', `/firehose/streams/${enc(streamName)}/records`, {
      Data: base64Encode(data),
    })
  }
}

export const firehoseService = new FirehoseService()

// Exported wrappers
export const listDeliveryStreams = (options?: {
  exclusiveStartDeliveryStreamName?: string
  limit?: number
}) => firehoseService.listDeliveryStreams(options)
export const createDeliveryStream = (input: FirehoseCreateDeliveryStreamInput) =>
  firehoseService.createDeliveryStream(input)
export const describeDeliveryStream = (streamName: string) =>
  firehoseService.describeDeliveryStream(streamName)
export const deleteDeliveryStream = (streamName: string) =>
  firehoseService.deleteDeliveryStream(streamName)
export const updateDestination = (streamName: string, input: FirehoseUpdateDestinationInput) =>
  firehoseService.updateDestination(streamName, input)
export const startDeliveryStreamEncryption = (
  streamName: string,
  input?: FirehoseEncryptionConfigurationInput,
) => firehoseService.startDeliveryStreamEncryption(streamName, input)
export const stopDeliveryStreamEncryption = (streamName: string) =>
  firehoseService.stopDeliveryStreamEncryption(streamName)
export const listTagsForDeliveryStream = (
  streamName: string,
  options?: { exclusiveStartTagKey?: string; limit?: number },
) => firehoseService.listTagsForDeliveryStream(streamName, options)
export const tagDeliveryStream = (streamName: string, tags: FirehoseTag[]) =>
  firehoseService.tagDeliveryStream(streamName, tags)
export const untagDeliveryStream = (streamName: string, tagKeys: string[]) =>
  firehoseService.untagDeliveryStream(streamName, tagKeys)
export const putRecord = (streamName: string, data: string) =>
  firehoseService.putRecord(streamName, data)

export default firehoseService
