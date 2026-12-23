import { load } from 'js-yaml'

export interface OpenApiInfo {
  title?: string
  version?: string
  description?: string
  [key: string]: unknown
}

export interface OpenApiTag {
  name?: string
  description?: string
  [key: string]: unknown
}

export interface OpenApiDocument {
  openapi?: string
  swagger?: string
  info?: OpenApiInfo
  paths?: Record<string, unknown>
  tags?: OpenApiTag[]
  components?: Record<string, unknown>
  [key: string]: unknown
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/**
 * Parse and minimally validate the committed OpenAPI YAML bundle.
 * Throws a user-readable Error when the YAML is empty, malformed, or not an OpenAPI document.
 */
export function parseOpenApiSpec(raw: string): OpenApiDocument {
  if (typeof raw !== 'string' || raw.trim() === '') {
    throw new Error('OpenAPI specification is empty.')
  }

  let parsed: unknown
  try {
    parsed = load(raw)
  } catch (error) {
    const detail = error instanceof Error ? error.message : String(error)
    throw new Error(`Failed to parse OpenAPI YAML: ${detail}`)
  }

  if (!isRecord(parsed)) {
    throw new Error('OpenAPI specification must be a YAML mapping.')
  }

  if (typeof parsed.openapi !== 'string' && typeof parsed.swagger !== 'string') {
    throw new Error('OpenAPI specification is missing the "openapi" version field.')
  }

  return parsed as OpenApiDocument
}

/**
 * Validate an already-parsed OpenAPI document (for example a lazy-loaded service chunk).
 * Throws a user-readable Error when the value is not an OpenAPI document.
 */
export function validateOpenApiDocument(value: unknown): OpenApiDocument {
  if (!isRecord(value)) {
    throw new Error('OpenAPI specification must be an object.')
  }
  if (typeof value.openapi !== 'string' && typeof value.swagger !== 'string') {
    throw new Error('OpenAPI specification is missing the "openapi" version field.')
  }
  if (value.paths !== undefined && !isRecord(value.paths)) {
    throw new Error('OpenAPI specification "paths" must be an object.')
  }
  return value as OpenApiDocument
}
