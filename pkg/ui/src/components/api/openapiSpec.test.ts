import { describe, it, expect } from 'vitest'
import { load } from 'js-yaml'
import { parseOpenApiSpec, validateOpenApiDocument } from './openapiSpec'

describe('parseOpenApiSpec', () => {
  it('parses a valid OpenAPI YAML document', () => {
    const spec = parseOpenApiSpec(`
openapi: 3.0.0
info:
  title: Sample API
  version: 1.2.3
paths:
  /ping:
    get:
      summary: Ping
`)

    expect(spec.openapi).toBe('3.0.0')
    expect(spec.info?.title).toBe('Sample API')
    expect(spec.info?.version).toBe('1.2.3')
    expect(spec.paths).toHaveProperty('/ping')
  })

  it('parses the committed pkg/api/openapi.yaml bundle', async () => {
    const rawModule = await import('@openapi?raw')
    const spec = parseOpenApiSpec(rawModule.default)

    expect(spec.openapi).toBe('3.0.0')
    expect(spec.info?.title).toBe('MyDevStack AWS Proxy API')
    expect(spec.info?.version).toBe('1.18.2')
    expect(Object.keys(spec.paths || {}).length).toBeGreaterThan(0)
    expect(Object.keys(spec.components?.schemas || {}).length).toBeGreaterThan(0)
  })

  it('matches js-yaml parsing of the raw module', async () => {
    const rawModule = await import('@openapi?raw')
    const parsed = load(rawModule.default) as Record<string, unknown>
    expect(parseOpenApiSpec(rawModule.default)).toEqual(parsed)
  })

  it('throws when raw content is empty', () => {
    expect(() => parseOpenApiSpec('   ')).toThrow('OpenAPI specification is empty.')
  })

  it('throws a readable error on malformed YAML', () => {
    expect(() => parseOpenApiSpec('openapi: [unterminated')).toThrow('Failed to parse OpenAPI YAML:')
  })

  it('throws when YAML root is not a mapping', () => {
    expect(() => parseOpenApiSpec('- just\n- a list\n')).toThrow('OpenAPI specification must be a YAML mapping.')
  })

  it('throws when the openapi version field is missing', () => {
    expect(() => parseOpenApiSpec('info:\n  title: Missing version\n')).toThrow(
      'OpenAPI specification is missing the "openapi" version field.'
    )
  })

  it('accepts Swagger 2.0 documents', () => {
    const spec = parseOpenApiSpec('swagger: "2.0"\ninfo:\n  title: Legacy\n  version: "1.0"\n')
    expect(spec.swagger).toBe('2.0')
  })
})

describe('validateOpenApiDocument', () => {
  it('accepts a parsed OpenAPI document', () => {
    const doc = { openapi: '3.0.0', info: { title: 'Sample' }, paths: {} }
    expect(validateOpenApiDocument(doc)).toBe(doc)
  })

  it('rejects non-objects, missing version fields and invalid paths', () => {
    expect(() => validateOpenApiDocument(null)).toThrow('OpenAPI specification must be an object.')
    expect(() => validateOpenApiDocument([])).toThrow('OpenAPI specification must be an object.')
    expect(() => validateOpenApiDocument({ info: {} })).toThrow(
      'OpenAPI specification is missing the "openapi" version field.'
    )
    expect(() => validateOpenApiDocument({ openapi: '3.0.0', paths: [] })).toThrow(
      'OpenAPI specification "paths" must be an object.'
    )
  })
})
