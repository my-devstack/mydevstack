import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import type { Plugin } from 'vite'
import { parseOpenApiSpec } from '../src/components/api/openapiSpec'
import { splitOpenApiSpec, type OpenApiSplitResult } from '../src/components/api/openapiSplit'

export const OPENAPI_MANIFEST_ID = 'virtual:openapi-manifest'
export const OPENAPI_SERVICE_PREFIX = 'virtual:openapi-service/'

const RESOLVED_MANIFEST_ID = `\0${OPENAPI_MANIFEST_ID}`
const RESOLVED_SERVICE_PREFIX = `\0${OPENAPI_SERVICE_PREFIX}`

export interface OpenApiSpecChunksOptions {
  /** Path to the committed OpenAPI bundle. Defaults to ../api/openapi.yaml from pkg/ui. */
  specPath?: string
}

/**
 * Build-time splitter for the committed OpenAPI bundle.
 *
 * Exposes:
 * - `virtual:openapi-manifest` — lightweight tag/service manifest + static dynamic-import map.
 * - `virtual:openapi-service/<id>` — one self-contained spec per service/tag.
 *
 * The static dynamic-import map lets Rollup emit one lazy chunk per service, so the
 * `/api-docs` route does not eagerly bundle the full `openapi.yaml`.
 */
export default function openapiSpecChunks(options: OpenApiSpecChunksOptions = {}): Plugin {
  const specPath = options.specPath ?? resolve(process.cwd(), '../api/openapi.yaml')
  let cached: OpenApiSplitResult | null = null

  const getSplit = (): OpenApiSplitResult => {
    if (!cached) {
      const raw = readFileSync(specPath, 'utf8')
      cached = splitOpenApiSpec(parseOpenApiSpec(raw))
    }
    return cached
  }

  return {
    name: 'openapi-spec-chunks',
    enforce: 'pre',
    buildStart() {
      this.addWatchFile(specPath)
    },
    resolveId(id) {
      if (id === OPENAPI_MANIFEST_ID) {
        return RESOLVED_MANIFEST_ID
      }
      if (id.startsWith(OPENAPI_SERVICE_PREFIX)) {
        const serviceId = id.slice(OPENAPI_SERVICE_PREFIX.length)
        const { specs } = getSplit()
        if (!Object.prototype.hasOwnProperty.call(specs, serviceId)) {
          this.error(`Unknown OpenAPI service chunk "${serviceId}".`)
        }
        return `\0${id}`
      }
      return null
    },
    load(id) {
      if (id === RESOLVED_MANIFEST_ID) {
        this.addWatchFile(specPath)
        const { manifest } = getSplit()
        const loaderLines = manifest.map((entry) =>
          `  ${JSON.stringify(entry.id)}: () => import(${JSON.stringify(`${OPENAPI_SERVICE_PREFIX}${entry.id}`)})`
        )
        return [
          `export const manifest = ${JSON.stringify(manifest)};`,
          `export const loaders = {\n${loaderLines.join(',\n')}\n};`,
          'export default manifest;',
        ].join('\n')
      }

      if (id.startsWith(RESOLVED_SERVICE_PREFIX)) {
        this.addWatchFile(specPath)
        const serviceId = id.slice(RESOLVED_SERVICE_PREFIX.length)
        const spec = getSplit().specs[serviceId]
        if (!spec) {
          this.error(`Unknown OpenAPI service chunk "${serviceId}".`)
        }
        return `const spec = ${JSON.stringify(spec)};\nexport default spec;\nexport { spec };`
      }

      return null
    },
  }
}
