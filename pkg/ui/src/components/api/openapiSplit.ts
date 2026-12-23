import type { OpenApiDocument, OpenApiTag } from './openapiSpec'

export interface OpenApiServiceManifestEntry {
  id: string
  name: string
  description?: string
  operationCount: number
}

export interface OpenApiSplitResult {
  manifest: OpenApiServiceManifestEntry[]
  specs: Record<string, OpenApiDocument>
}

const HTTP_METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'] as const
const OTHER_TAG_NAME = 'Other'

type HttpMethod = (typeof HTTP_METHODS)[number]
type TagGroups = Map<string, Map<string, Set<HttpMethod>>>

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isHttpMethod(key: string): key is HttpMethod {
  return (HTTP_METHODS as readonly string[]).includes(key)
}

function cloneValue<T>(value: T): T {
  if (Array.isArray(value)) {
    return value.map((item) => cloneValue(item)) as T
  }
  if (isRecord(value)) {
    const copy: Record<string, unknown> = {}
    for (const [key, item] of Object.entries(value)) {
      copy[key] = cloneValue(item)
    }
    return copy as T
  }
  return value
}

function escapePointerToken(token: string): string {
  return token.replace(/~/g, '~0').replace(/\//g, '~1')
}

function decodePointerToken(token: string): string {
  return token.replace(/~1/g, '/').replace(/~0/g, '~')
}

/**
 * Resolve a local JSON pointer (`#/...`) against an OpenAPI document.
 * Throws a readable error when the pointer does not resolve.
 */
export function resolveJsonPointer(doc: unknown, pointer: string): unknown {
  if (!pointer.startsWith('#/')) {
    throw new Error(`Unsupported $ref "${pointer}": only local JSON pointers are supported.`)
  }

  const tokens = pointer.slice(2).split('/').map(decodePointerToken)
  let current: unknown = doc

  for (const token of tokens) {
    if (Array.isArray(current)) {
      const index = Number(token)
      if (!Number.isInteger(index) || index < 0 || index >= current.length) {
        throw new Error(`Unresolved $ref "${pointer}" in OpenAPI bundle.`)
      }
      current = current[index]
      continue
    }
    if (isRecord(current) && Object.prototype.hasOwnProperty.call(current, token)) {
      current = current[token]
      continue
    }
    throw new Error(`Unresolved $ref "${pointer}" in OpenAPI bundle.`)
  }

  if (current === undefined) {
    throw new Error(`Unresolved $ref "${pointer}" in OpenAPI bundle.`)
  }
  return current
}

/**
 * Deterministically slug a tag/service name into a stable chunk id.
 */
export function slugifyServiceName(name: string): string {
  const slug = name
    .normalize('NFKD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return slug || 'service'
}

function createUniqueSlug(name: string, used: Set<string>): string {
  const base = slugifyServiceName(name)
  let slug = base
  let suffix = 2
  while (used.has(slug)) {
    slug = `${base}-${suffix}`
    suffix += 1
  }
  used.add(slug)
  return slug
}

function collectSecurityNames(security: unknown, target: Set<string>): void {
  if (!Array.isArray(security)) return
  for (const requirement of security) {
    if (!isRecord(requirement)) continue
    for (const name of Object.keys(requirement)) {
      target.add(name)
    }
  }
}

interface ComponentCollector {
  components: Record<string, Record<string, unknown>>
}

/**
 * Collect the transitive `#/components/...` reference closure for a set of values,
 * throwing when any `$ref` cannot be resolved in the source document.
 */
function collectComponentClosure(
  roots: unknown[],
  doc: OpenApiDocument,
  securitySchemeNames: Set<string>,
): ComponentCollector {
  const components: Record<string, Record<string, unknown>> = {}
  const visited = new Set<string>()
  const queue: Array<[string, string]> = []

  const enqueueComponent = (type: string, name: string, sourceRef: string) => {
    const sourceComponents = isRecord(doc.components) ? doc.components : undefined
    const sourceGroup = sourceComponents && isRecord(sourceComponents[type])
      ? sourceComponents[type] as Record<string, unknown>
      : undefined
    if (!sourceGroup || !Object.prototype.hasOwnProperty.call(sourceGroup, name)) {
      throw new Error(`Unresolved $ref "${sourceRef}" in OpenAPI bundle.`)
    }
    const key = `${type}\u0000${name}`
    if (visited.has(key)) return
    visited.add(key)
    if (!components[type]) components[type] = {}
    components[type][name] = cloneValue(sourceGroup[name])
    queue.push([type, name])
  }

  const collectRef = (ref: string) => {
    // Validate the full pointer (including deep pointers such as /properties/X).
    resolveJsonPointer(doc, ref)
    const tokens = ref.slice(2).split('/').map(decodePointerToken)
    if (tokens[0] !== 'components' || tokens.length < 3) {
      throw new Error(`Unsupported $ref "${ref}": only #/components/... references are supported.`)
    }
    enqueueComponent(tokens[1], tokens[2], ref)
  }

  const scan = (value: unknown): void => {
    if (Array.isArray(value)) {
      for (const item of value) scan(item)
      return
    }
    if (!isRecord(value)) return
    if (typeof value.$ref === 'string') {
      collectRef(value.$ref)
    }
    for (const [key, item] of Object.entries(value)) {
      if (key === '$ref' && typeof item === 'string') continue
      scan(item)
    }
  }

  for (const root of roots) scan(root)

  for (const name of securitySchemeNames) {
    const ref = `#/components/securitySchemes/${escapePointerToken(name)}`
    resolveJsonPointer(doc, ref)
    enqueueComponent('securitySchemes', name, ref)
  }

  while (queue.length > 0) {
    const [type, name] = queue.shift() as [string, string]
    scan(components[type][name])
  }

  return { components }
}

function buildChunk(
  doc: OpenApiDocument,
  tagName: string,
  tagMeta: OpenApiTag,
  group: Map<string, Set<HttpMethod>> | undefined,
): OpenApiDocument {
  const paths: Record<string, unknown> = {}
  const sourcePaths = isRecord(doc.paths) ? doc.paths : {}

  for (const [pathKey, pathItem] of Object.entries(sourcePaths)) {
    if (!isRecord(pathItem)) continue
    const tagMethods = group?.get(pathKey)
    const builtItem: Record<string, unknown> = {}
    let included = false

    for (const [key, value] of Object.entries(pathItem)) {
      if (isHttpMethod(key)) {
        if (!tagMethods?.has(key) || !isRecord(value)) continue
        const operation = cloneValue(value)
        operation.tags = [tagName]
        builtItem[key] = operation
        included = true
        continue
      }
      // Preserve path-level fields (parameters, summary, description, servers, ...).
      builtItem[key] = cloneValue(value)
    }

    if (included) {
      paths[pathKey] = builtItem
    }
  }

  const securitySchemeNames = new Set<string>()
  collectSecurityNames(doc.security, securitySchemeNames)
  for (const pathItem of Object.values(paths)) {
    if (!isRecord(pathItem)) continue
    for (const [key, value] of Object.entries(pathItem)) {
      if (isHttpMethod(key) && isRecord(value)) {
        collectSecurityNames(value.security, securitySchemeNames)
      }
    }
  }

  const { components } = collectComponentClosure([paths], doc, securitySchemeNames)

  const chunk: OpenApiDocument = {}
  if (doc.openapi !== undefined) chunk.openapi = doc.openapi
  if (doc.swagger !== undefined) chunk.swagger = doc.swagger
  if (doc.info !== undefined) chunk.info = cloneValue(doc.info)
  if (doc.servers !== undefined) chunk.servers = cloneValue(doc.servers)
  if (doc.security !== undefined) chunk.security = cloneValue(doc.security)
  if (doc.externalDocs !== undefined) chunk.externalDocs = cloneValue(doc.externalDocs)
  chunk.tags = [cloneValue(tagMeta)]
  chunk.paths = paths
  if (Object.keys(components).length > 0) {
    chunk.components = components
  }
  return chunk
}

/**
 * Split a parsed OpenAPI document into one self-contained sub-spec per top-level tag.
 *
 * - Pure: never mutates the input document.
 * - Deterministic: tag order follows `doc.tags`, then first-seen operation tags, then `Other`.
 * - Operations with no tags are grouped under `Other`.
 * - Every chunk carries the transitive `$ref` closure it needs and throws on unresolved refs.
 */
export function splitOpenApiSpec(doc: OpenApiDocument): OpenApiSplitResult {
  const tagOrder: string[] = []
  const tagMetaByName = new Map<string, OpenApiTag>()
  const groups: TagGroups = new Map()
  let hasUntaggedOperations = false

  const ensureTag = (name: string, meta?: OpenApiTag) => {
    if (!tagOrder.includes(name)) {
      tagOrder.push(name)
      if (meta) tagMetaByName.set(name, meta)
    }
    if (!groups.has(name)) {
      groups.set(name, new Map())
    }
  }

  if (Array.isArray(doc.tags)) {
    for (const tag of doc.tags) {
      if (!isRecord(tag) || typeof tag.name !== 'string' || tag.name.trim() === '') continue
      ensureTag(tag.name, tag as OpenApiTag)
    }
  }

  const addOperation = (tagName: string, pathKey: string, method: HttpMethod) => {
    const group = groups.get(tagName)
    if (!group) return
    let methods = group.get(pathKey)
    if (!methods) {
      methods = new Set<HttpMethod>()
      group.set(pathKey, methods)
    }
    methods.add(method)
  }

  const sourcePaths = isRecord(doc.paths) ? doc.paths : {}
  for (const [pathKey, pathItem] of Object.entries(sourcePaths)) {
    if (!isRecord(pathItem)) continue
    for (const [key, value] of Object.entries(pathItem)) {
      if (!isHttpMethod(key) || !isRecord(value)) continue
      const rawTags = Array.isArray(value.tags)
        ? value.tags.filter((tag): tag is string => typeof tag === 'string' && tag.trim() !== '')
        : []
      if (rawTags.length === 0) {
        hasUntaggedOperations = true
        ensureTag(OTHER_TAG_NAME)
        addOperation(OTHER_TAG_NAME, pathKey, key)
        continue
      }
      for (const tagName of rawTags) {
        ensureTag(tagName)
        addOperation(tagName, pathKey, key)
      }
    }
  }

  if (hasUntaggedOperations && !groups.has(OTHER_TAG_NAME)) {
    ensureTag(OTHER_TAG_NAME)
  }

  const usedSlugs = new Set<string>()
  const manifest: OpenApiServiceManifestEntry[] = []
  const specs: Record<string, OpenApiDocument> = {}

  for (const tagName of tagOrder) {
    const id = createUniqueSlug(tagName, usedSlugs)
    const group = groups.get(tagName)
    let operationCount = 0
    if (group) {
      for (const methods of group.values()) operationCount += methods.size
    }
    const sourceMeta = tagMetaByName.get(tagName)
    const tagMeta: OpenApiTag = sourceMeta
      ? cloneValue(sourceMeta)
      : { name: tagName }
    if (typeof tagMeta.name !== 'string') tagMeta.name = tagName

    const entry: OpenApiServiceManifestEntry = {
      id,
      name: tagName,
      operationCount,
    }
    if (typeof tagMeta.description === 'string') {
      entry.description = tagMeta.description
    }
    manifest.push(entry)
    specs[id] = buildChunk(doc, tagName, tagMeta, group)
  }

  return { manifest, specs }
}
