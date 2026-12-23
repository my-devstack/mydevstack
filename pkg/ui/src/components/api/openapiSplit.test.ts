import { describe, it, expect } from 'vitest'
import { parseOpenApiSpec, type OpenApiDocument } from './openapiSpec'
import {
  resolveJsonPointer,
  slugifyServiceName,
  splitOpenApiSpec,
} from './openapiSplit'

const HTTP_METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace']

function makeDoc(): OpenApiDocument {
  return {
    openapi: '3.0.0',
    info: { title: 'Sample API', version: '2.0.0' },
    servers: [{ url: 'http://localhost:8081' }],
    security: [{ MockSignature: [] }],
    tags: [
      { name: 'S3', description: 'Storage service' },
      { name: 'Lambda' },
      { name: 'Empty Service' },
    ],
    paths: {
      '/s3/buckets': {
        summary: 'Buckets',
        parameters: [{ $ref: '#/components/parameters/Limit' }],
        get: {
          tags: ['S3'],
          responses: {
            '200': {
              description: 'ok',
              content: { 'application/json': { schema: { $ref: '#/components/schemas/Bucket' } } },
            },
          },
        },
        post: {
          tags: ['S3'],
          responses: { '200': { description: 'ok' } },
        },
      },
      '/lambda/functions': {
        get: {
          tags: ['Lambda'],
          security: [{ ApiKey: [] }],
          responses: {
            '200': {
              description: 'ok',
              content: { 'application/json': { schema: { $ref: '#/components/schemas/Function' } } },
            },
          },
        },
      },
      '/misc': {
        get: {
          responses: {
            '200': {
              description: 'ok',
              content: { 'application/json': { schema: { $ref: '#/components/schemas/Misc' } } },
            },
          },
        },
      },
      '/multi': {
        get: {
          tags: ['S3', 'Lambda'],
          responses: { '200': { description: 'ok' } },
        },
      },
    },
    components: {
      schemas: {
        Bucket: {
          type: 'object',
          properties: { Owner: { $ref: '#/components/schemas/Owner' } },
        },
        Owner: { type: 'object', properties: { Name: { type: 'string' } } },
        Function: { type: 'object', properties: { Runtime: { type: 'string' } } },
        Misc: { type: 'object', properties: { Id: { type: 'string' } } },
        Unused: { type: 'object' },
      },
      parameters: {
        Limit: {
          name: 'limit',
          in: 'query',
          schema: { type: 'integer' },
        },
      },
      securitySchemes: {
        MockSignature: { type: 'apiKey', in: 'header', name: 'X-Mock-Signature' },
        ApiKey: { type: 'apiKey', in: 'header', name: 'X-Api-Key' },
        UnusedScheme: { type: 'apiKey', in: 'header', name: 'X-Unused' },
      },
    },
  }
}

function deepFreeze<T>(value: T): T {
  if (value && typeof value === 'object') {
    Object.freeze(value)
    for (const item of Object.values(value as Record<string, unknown>)) {
      deepFreeze(item)
    }
  }
  return value
}

function collectRefs(value: unknown, refs: string[] = []): string[] {
  if (Array.isArray(value)) {
    for (const item of value) collectRefs(item, refs)
  } else if (value && typeof value === 'object') {
    for (const [key, item] of Object.entries(value)) {
      if (key === '$ref' && typeof item === 'string') refs.push(item)
      else collectRefs(item, refs)
    }
  }
  return refs
}

function operationsOf(spec: OpenApiDocument): string[] {
  const result: string[] = []
  for (const [path, item] of Object.entries(spec.paths ?? {})) {
    if (!item || typeof item !== 'object') continue
    for (const method of HTTP_METHODS) {
      if ((item as Record<string, unknown>)[method]) result.push(`${method} ${path}`)
    }
  }
  return result
}

describe('splitOpenApiSpec', () => {
  it('builds a deterministic manifest with stable slugs and operation counts', () => {
    const doc = makeDoc()
    const first = splitOpenApiSpec(doc)
    const second = splitOpenApiSpec(doc)

    expect(first).toEqual(second)
    expect(JSON.stringify(first)).toBe(JSON.stringify(second))
    expect(first.manifest).toEqual([
      { id: 's3', name: 'S3', description: 'Storage service', operationCount: 3 },
      { id: 'lambda', name: 'Lambda', operationCount: 2 },
      { id: 'empty-service', name: 'Empty Service', operationCount: 0 },
      { id: 'other', name: 'Other', operationCount: 1 },
    ])
  })

  it('slugs names deterministically and disambiguates collisions', () => {
    expect(slugifyServiceName('CloudWatch Logs')).toBe('cloudwatch-logs')
    expect(slugifyServiceName('API Gateway V2')).toBe('api-gateway-v2')
    expect(slugifyServiceName('!!!')).toBe('service')

    const doc: OpenApiDocument = {
      openapi: '3.0.0',
      info: { title: 'Slug API', version: '1.0.0' },
      tags: [
        { name: 'Foo Bar' },
        { name: 'foo-bar' },
        { name: 'Foo/Bar' },
        { name: '!!!' },
      ],
      paths: {},
    }
    const { manifest } = splitOpenApiSpec(doc)
    expect(manifest.map((entry) => entry.id)).toEqual([
      'foo-bar',
      'foo-bar-2',
      'foo-bar-3',
      'service',
    ])
  })

  it('covers every operation at least once and puts untagged operations in Other', () => {
    const doc = makeDoc()
    const { manifest, specs } = splitOpenApiSpec(doc)
    const allOps = operationsOf(doc)
    const covered = new Set<string>()
    for (const entry of manifest) {
      for (const op of operationsOf(specs[entry.id])) covered.add(op)
    }

    expect(Array.from(covered).sort()).toEqual([...allOps].sort())
    expect(operationsOf(specs.s3)).toEqual([
      'get /s3/buckets',
      'post /s3/buckets',
      'get /multi',
    ])
    expect(operationsOf(specs.lambda)).toEqual([
      'get /lambda/functions',
      'get /multi',
    ])
    expect(operationsOf(specs['empty-service'])).toEqual([])
    expect(operationsOf(specs.other)).toEqual(['get /misc'])
    expect(specs.other.tags).toEqual([{ name: 'Other' }])
    expect((specs.other.paths?.['/misc'] as Record<string, any>).get.tags).toEqual(['Other'])
  })

  it('preserves top-level metadata and only the selected tag metadata', () => {
    const doc = makeDoc()
    const { specs } = splitOpenApiSpec(doc)

    expect(specs.s3.openapi).toBe('3.0.0')
    expect(specs.s3.info).toEqual(doc.info)
    expect(specs.s3.servers).toEqual(doc.servers)
    expect(specs.s3.security).toEqual(doc.security)
    expect(specs.s3.tags).toEqual([{ name: 'S3', description: 'Storage service' }])
    expect(specs.lambda.tags).toEqual([{ name: 'Lambda' }])
    expect(specs.s3.info).not.toBe(doc.info)
  })

  it('preserves path-level fields and rewrites operation tags to the selected tag', () => {
    const doc = makeDoc()
    const { specs } = splitOpenApiSpec(doc)
    const pathItem = specs.s3.paths?.['/s3/buckets'] as Record<string, any>

    expect(pathItem.summary).toBe('Buckets')
    expect(pathItem.parameters).toEqual([{ $ref: '#/components/parameters/Limit' }])
    expect(pathItem.get.tags).toEqual(['S3'])
    expect((specs.lambda.paths?.['/multi'] as Record<string, any>).get.tags).toEqual(['Lambda'])
  })

  it('includes the transitive $ref closure and resolves every ref inside each chunk', () => {
    const doc = makeDoc()
    const { manifest, specs } = splitOpenApiSpec(doc)

    expect(Object.keys(specs.s3.components?.schemas as object)).toEqual(['Bucket', 'Owner'])
    expect(Object.keys(specs.s3.components?.parameters as object)).toEqual(['Limit'])
    expect(specs.s3.components?.parameters).toBeDefined()
    expect(Object.keys(specs.lambda.components?.schemas as object)).toEqual(['Function'])
    expect(Object.keys(specs.other.components?.schemas as object)).toEqual(['Misc'])

    for (const entry of manifest) {
      const chunk = specs[entry.id]
      for (const ref of collectRefs(chunk)) {
        expect(() => resolveJsonPointer(chunk, ref)).not.toThrow()
      }
      expect(JSON.stringify(chunk)).not.toContain('"Unused"')
      expect(JSON.stringify(chunk)).not.toContain('"UnusedScheme"')
    }
  })

  it('preserves referenced security schemes and omits unreferenced ones', () => {
    const doc = makeDoc()
    const { specs } = splitOpenApiSpec(doc)

    expect(Object.keys(specs.s3.components?.securitySchemes as object)).toEqual(['MockSignature'])
    expect(Object.keys(specs.lambda.components?.securitySchemes as object)).toEqual([
      'MockSignature',
      'ApiKey',
    ])
  })

  it('does not mutate the input document', () => {
    const doc = deepFreeze(makeDoc())
    const snapshot = JSON.parse(JSON.stringify(doc))
    const result = splitOpenApiSpec(doc)

    expect(doc).toEqual(snapshot)
    expect(JSON.stringify(doc)).toBe(JSON.stringify(snapshot))
    // Chunks are cloned, so mutating a chunk does not touch the source document.
    const chunk = result.specs.s3
    ;(chunk.tags as Array<Record<string, unknown>>)[0].description = 'changed'
    ;(chunk.paths?.['/s3/buckets'] as Record<string, any>).get.tags = ['changed']
    expect(doc).toEqual(snapshot)
  })

  it('throws on unresolved, unsupported and external $ref targets', () => {
    const missing = makeDoc()
    ;(missing.paths?.['/misc'] as Record<string, any>).get.responses['200'].content['application/json'].schema = {
      $ref: '#/components/schemas/Missing',
    }
    expect(() => splitOpenApiSpec(missing)).toThrow('Unresolved $ref "#/components/schemas/Missing"')

    const deepMissing = makeDoc()
    ;(deepMissing.paths?.['/misc'] as Record<string, any>).get.responses['200'].content['application/json'].schema = {
      $ref: '#/components/schemas/Bucket/properties/Nope',
    }
    expect(() => splitOpenApiSpec(deepMissing)).toThrow(
      'Unresolved $ref "#/components/schemas/Bucket/properties/Nope"'
    )

    const external = makeDoc()
    ;(external.paths?.['/misc'] as Record<string, any>).get.responses['200'].content['application/json'].schema = {
      $ref: 'https://example.com/schema.json',
    }
    expect(() => splitOpenApiSpec(external)).toThrow('Unsupported $ref')
  })

  it('throws when a referenced security scheme is missing', () => {
    const doc = makeDoc()
    delete (doc.components?.securitySchemes as Record<string, unknown>).ApiKey
    expect(() => splitOpenApiSpec(doc)).toThrow(
      'Unresolved $ref "#/components/securitySchemes/ApiKey"'
    )
  })

  it('splits the committed bundle into smaller, self-contained ref-closed chunks', async () => {
    const rawModule = await import('@openapi?raw')
    const full = parseOpenApiSpec(rawModule.default)
    const { manifest, specs } = splitOpenApiSpec(full)
    const fullSize = JSON.stringify(full).length

    expect(manifest.map((entry) => entry.name)).toEqual(
      (full.tags ?? []).map((tag) => tag.name)
    )
    expect(manifest.some((entry) => entry.name === 'Other')).toBe(false)

    const allOps = operationsOf(full)
    const covered = new Set<string>()
    let totalCount = 0
    for (const entry of manifest) {
      const chunk = specs[entry.id]
      expect(chunk.openapi).toBe('3.0.0')
      expect(chunk.info).toEqual(full.info)
      expect(chunk.servers).toEqual(full.servers)
      expect(chunk.security).toEqual(full.security)
      expect(chunk.tags).toEqual([{ ...full.tags?.find((tag) => tag.name === entry.name) }])
      expect(entry.operationCount).toBeGreaterThan(0)
      totalCount += entry.operationCount
      for (const op of operationsOf(chunk)) covered.add(op)
      for (const ref of collectRefs(chunk)) {
        expect(() => resolveJsonPointer(chunk, ref)).not.toThrow()
      }
      expect(JSON.stringify(chunk).length).toBeLessThan(fullSize)
    }

    expect(totalCount).toBe(allOps.length)
    expect(Array.from(covered).sort()).toEqual([...allOps].sort())
    expect(Object.keys(full.components?.schemas as object).length).toBeGreaterThanOrEqual(700)
  })
})
