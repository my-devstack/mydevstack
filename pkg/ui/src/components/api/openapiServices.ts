import { loaders, manifest } from 'virtual:openapi-manifest'
import { validateOpenApiDocument, type OpenApiDocument } from './openapiSpec'
import type { OpenApiServiceManifestEntry } from './openapiSplit'

/**
 * Lightweight manifest of available API reference services/tags.
 * Loaded synchronously from the virtual manifest module (no full spec import).
 */
export function getOpenApiServiceManifest(): OpenApiServiceManifestEntry[] {
  return [...manifest]
}

/**
 * Lazily load one self-contained service spec chunk by its manifest id.
 */
export async function loadOpenApiService(id: string): Promise<OpenApiDocument> {
  const loader = loaders[id]
  if (!loader) {
    throw new Error(`Unknown API service: ${id}`)
  }
  const module = await loader()
  const candidate = module?.default ?? module?.spec
  return validateOpenApiDocument(candidate)
}
