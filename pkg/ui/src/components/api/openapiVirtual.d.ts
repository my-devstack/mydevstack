declare module 'virtual:openapi-manifest' {
  import type { OpenApiDocument } from './openapiSpec'
  import type { OpenApiServiceManifestEntry } from './openapiSplit'

  export interface OpenApiServiceModule {
    default: OpenApiDocument
    spec?: OpenApiDocument
  }

  export const manifest: OpenApiServiceManifestEntry[]
  export const loaders: Record<string, () => Promise<OpenApiServiceModule>>
  const defaultManifest: OpenApiServiceManifestEntry[]
  export default defaultManifest
}
