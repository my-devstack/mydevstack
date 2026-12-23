import { describe, it, expect } from 'vitest'
import { parseOpenApiSpec } from './openapiSpec'
import { splitOpenApiSpec } from './openapiSplit'
import { getOpenApiServiceManifest, loadOpenApiService } from './openapiServices'

describe('openapiServices', () => {
  it('exposes the committed bundle manifest in tag order', async () => {
    const rawModule = await import('@openapi?raw')
    const full = parseOpenApiSpec(rawModule.default)
    const expected = splitOpenApiSpec(full).manifest
    const manifest = getOpenApiServiceManifest()

    expect(manifest).toEqual(expected)
    expect(manifest.map((entry) => entry.name)).toEqual(
      (full.tags ?? []).map((tag) => tag.name)
    )
  })

  it('lazy-loads a single service chunk matching the pure splitter output', async () => {
    const rawModule = await import('@openapi?raw')
    const full = parseOpenApiSpec(rawModule.default)
    const { specs } = splitOpenApiSpec(full)

    const loaded = await loadOpenApiService('s3')
    expect(loaded).toEqual(specs.s3)
    expect(loaded.info?.title).toBe('MyDevStack AWS Proxy API')
    expect(loaded.tags?.map((tag) => tag.name)).toEqual(['S3'])
    expect(Object.keys(loaded.paths ?? {}).length).toBeGreaterThan(0)
    expect(Object.keys(specs.s3.paths ?? {}).length).toBeLessThan(
      Object.keys(full.paths ?? {}).length
    )
  })

  it('loads the Management chunk with its referenced components only', async () => {
    const loaded = await loadOpenApiService('management')

    expect(loaded.tags?.map((tag) => tag.name)).toEqual(['Management'])
    expect(Object.keys(loaded.components?.schemas as object).length).toBeGreaterThan(0)
    expect(Object.keys(loaded.components?.schemas as object).length).toBeLessThan(50)
  })

  it('rejects unknown service ids', async () => {
    await expect(loadOpenApiService('does-not-exist')).rejects.toThrow(
      'Unknown API service: does-not-exist'
    )
  })
})
