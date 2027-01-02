import { test, before, after } from 'node:test'
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { mkdirSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..')
const EMULATOR = process.env.AWS_ENDPOINT || 'http://localhost:4566'
const EXTERNAL_MCP_URL = process.env.MCP_SMOKE_MCP_URL || ''
const MAIN_PROXY_PORT = process.env.MCP_SMOKE_PROXY_PORT || '18081'
const MAIN_MCP_HOST = process.env.MCP_SMOKE_MCP_HOST || '127.0.0.1:18082'
const RO_PROXY_PORT = process.env.MCP_SMOKE_RO_PROXY_PORT || '18083'
const RO_MCP_HOST = process.env.MCP_SMOKE_RO_MCP_HOST || '127.0.0.1:18084'
const TMP_DIR = path.join(tmpdir(), `b29-mcp-smoke-${process.pid}`)
const BIN = path.join(TMP_DIR, 'server')

const READ_ONLY_TOOLS = [
  's3_list_buckets',
  's3_head_bucket',
  's3_list_objects_v2',
  's3_get_object',
  's3_head_object',
  's3_list_object_versions',
  's3_presign_get_object',
  's3_get_bucket_versioning',
  's3_get_bucket_encryption',
  's3_get_bucket_tagging',
  's3_get_bucket_policy',
  's3_get_public_access_block',
  's3_get_bucket_notification_configuration',
  's3_get_bucket_lifecycle_configuration',
]

const MUTATING_TOOLS = [
  's3_create_bucket',
  's3_delete_bucket',
  's3_put_object',
  's3_delete_object',
  's3_presign_put_object',
  's3_put_bucket_versioning',
  's3_put_bucket_encryption',
  's3_put_bucket_tagging',
  's3_put_bucket_policy',
  's3_put_public_access_block',
  's3_put_bucket_notification_configuration',
  's3_put_bucket_lifecycle_configuration',
  's3_delete_bucket_lifecycle_configuration',
]

const DESTRUCTIVE_TOOLS = [
  's3_delete_bucket',
  's3_delete_object',
  's3_delete_bucket_lifecycle_configuration',
  's3_put_bucket_tagging',
  's3_put_bucket_policy',
  's3_put_public_access_block',
  's3_put_bucket_notification_configuration',
  's3_put_bucket_lifecycle_configuration',
]

const ALL_TOOLS = [...READ_ONLY_TOOLS, ...MUTATING_TOOLS]

function assertServerInstructions(result) {
  const instructions = result?.instructions
  assert.equal(typeof instructions, 'string', 'initialize result missing instructions string')
  assert.ok(instructions.length > 0, 'instructions must not be empty')
  assert.ok(instructions.length < 1500, `instructions too long: ${instructions.length} chars`)
  for (const needle of [
    '<service>_<operation>',
    '28 services and 421 tools',
    'tools/list',
    'readOnlyHint',
    'destructiveHint',
    'READ_ONLY_MODE=true',
    'maxResults',
    'nextToken',
    'base64',
    'AWS_ENDPOINT',
    'Never echo or log secrets',
  ]) {
    assert.ok(instructions.includes(needle), `instructions missing guidance: ${needle}`)
  }
}

class McpClient {
  constructor(url) {
    this.url = url
    this.sessionId = null
    this.nextId = 0
  }

  async post(body, notify = false) {
    const headers = {
      'Content-Type': 'application/json',
      Accept: 'application/json, text/event-stream',
    }
    if (this.sessionId) headers['Mcp-Session-Id'] = this.sessionId
    const res = await fetch(this.url, {
      method: 'POST',
      headers,
      body: JSON.stringify(body),
    })
    const sid = res.headers.get('mcp-session-id')
    if (sid) this.sessionId = sid
    const text = await res.text()
    if (notify) return { status: res.status, text }
    if (!res.ok) throw new Error(`MCP HTTP ${res.status} for ${body.method}: ${text}`)
    const ct = res.headers.get('content-type') || ''
    if (ct.includes('text/event-stream')) {
      const msgs = text
        .split('\n')
        .filter((l) => l.startsWith('data:'))
        .map((l) => JSON.parse(l.slice(5).trim()))
      const msg = msgs.find((m) => m.id === body.id)
      if (!msg) throw new Error(`MCP SSE missing response id ${body.id}: ${text}`)
      return msg
    }
    return JSON.parse(text)
  }

  async initialize() {
    const id = ++this.nextId
    const r = await this.post({
      jsonrpc: '2.0',
      id,
      method: 'initialize',
      params: {
        protocolVersion: '2025-03-26',
        capabilities: {},
        clientInfo: { name: 'qa-b32-smoke', version: '1.0.0' },
      },
    })
    if (r.error) throw new Error(`initialize error: ${JSON.stringify(r.error)}`)
    assert.equal(typeof r.result?.protocolVersion, 'string')
    assert.equal(r.result?.serverInfo?.name, 'mydevstack')
    assert.equal(r.result?.serverInfo?.version, '1.20.1')
    assertServerInstructions(r.result)
    this.initializeResult = r.result
    const n = await this.post({ jsonrpc: '2.0', method: 'notifications/initialized' }, true)
    assert.ok(n.status === 202 || n.status === 200, `initialized notification status ${n.status}`)
    return r.result
  }

  async listTools() {
    const r = await this.post({ jsonrpc: '2.0', id: ++this.nextId, method: 'tools/list', params: {} })
    if (r.error) throw new Error(`tools/list error: ${JSON.stringify(r.error)}`)
    return r.result.tools
  }

  async call(name, args = {}) {
    const r = await this.post({
      jsonrpc: '2.0',
      id: ++this.nextId,
      method: 'tools/call',
      params: { name, arguments: args },
    })
    if (r.error) throw new Error(`tools/call ${name} rpc error: ${JSON.stringify(r.error)}`)
    const result = r.result || {}
    const text = (result.content || [])
      .filter((c) => c.type === 'text')
      .map((c) => c.text)
      .join('')
    let parsed = null
    try {
      parsed = JSON.parse(text)
    } catch {
      parsed = null
    }
    return { isError: result.isError === true, text, parsed, structured: result.structuredContent, raw: result }
  }
}

function startProxy({ proxyPort, mcpHost, readOnly, label }) {
  const env = {
    ...process.env,
    AWS_ENDPOINT: EMULATOR,
    PROXY_PORT: String(proxyPort),
    MCP_ENABLED: 'true',
    MCP_HOST: mcpHost,
    READ_ONLY_MODE: readOnly ? 'true' : 'false',
  }
  const child = spawn(BIN, [], { cwd: REPO_ROOT, env, stdio: ['ignore', 'pipe', 'pipe'] })
  let logs = ''
  child.stdout.on('data', (d) => (logs += d))
  child.stderr.on('data', (d) => (logs += d))
  return { child, label, getLogs: () => logs }
}

async function stopProxy(proc) {
  if (!proc || proc.child.exitCode !== null) return
  proc.child.kill('SIGTERM')
  await new Promise((resolve) => {
    const timer = setTimeout(() => {
      proc.child.kill('SIGKILL')
      resolve()
    }, 5000)
    proc.child.once('exit', () => {
      clearTimeout(timer)
      resolve()
    })
  })
}

async function waitForMcp(url, proc, timeoutMs = 10000) {
  const deadline = Date.now() + timeoutMs
  let lastErr
  while (Date.now() < deadline) {
    if (proc && proc.child.exitCode !== null) {
      throw new Error(`${proc.label} exited early code=${proc.child.exitCode}\n${proc.getLogs()}`)
    }
    const client = new McpClient(url)
    try {
      await client.initialize()
      return client
    } catch (err) {
      lastErr = err
    }
    await new Promise((r) => setTimeout(r, 100))
  }
  throw new Error(`MCP not ready at ${url}: ${lastErr?.message}\n${proc?.getLogs() || ''}`)
}

async function listBuckets(client) {
  const res = await client.call('s3_list_buckets', {})
  assert.equal(res.isError, false, `s3_list_buckets failed: ${res.text}`)
  assert.ok(Array.isArray(res.parsed?.buckets), `buckets not array: ${res.text}`)
  return res.parsed.buckets.map((b) => b.name)
}

async function purgeTestBuckets(client) {
  const names = (await listBuckets(client)).filter((n) => n.startsWith('test-mcp'))
  for (const bucket of names) {
    await client.call('s3_delete_bucket', { bucket })
  }
  return names
}

let mainProc = null
let roProc = null
let main = null
let ro = null

before(async () => {
  const ping = await fetch(`${EMULATOR}/`).catch((e) => {
    throw new Error(`emulator not reachable at ${EMULATOR}: ${e.message}`)
  })
  assert.equal(ping.status, 200, `emulator health status ${ping.status}`)

  mkdirSync(TMP_DIR, { recursive: true })
  const build = spawnSync('go', ['build', '-o', BIN, './pkg/proxy/cmd/server'], {
    cwd: REPO_ROOT,
    encoding: 'utf8',
  })
  assert.equal(build.status, 0, `go build failed: ${build.stderr || build.stdout}`)

  if (EXTERNAL_MCP_URL) {
    main = await waitForMcp(EXTERNAL_MCP_URL, null)
  } else {
    mainProc = startProxy({
      proxyPort: MAIN_PROXY_PORT,
      mcpHost: MAIN_MCP_HOST,
      readOnly: false,
      label: 'main proxy',
    })
    main = await waitForMcp(`http://${MAIN_MCP_HOST}/mcp`, mainProc)
  }

  roProc = startProxy({
    proxyPort: RO_PROXY_PORT,
    mcpHost: RO_MCP_HOST,
    readOnly: true,
    label: 'read-only proxy',
  })
  ro = await waitForMcp(`http://${RO_MCP_HOST}/mcp`, roProc)

  const beforeBuckets = await listBuckets(main)
  const stale = beforeBuckets.filter((n) => n.startsWith('test-mcp'))
  assert.deepEqual(stale, [], `clean state violated: stale test-mcp buckets: ${stale.join(', ')}`)
})

after(async () => {
  try {
    if (main) {
      const remaining = await purgeTestBuckets(main)
      const finalBuckets = await listBuckets(main)
      const leftover = finalBuckets.filter((n) => n.startsWith('test-mcp'))
      assert.deepEqual(leftover, [], `test-mcp buckets left after cleanup: ${leftover.join(', ')}`)
      void remaining
    }
  } finally {
    await stopProxy(mainProc)
    await stopProxy(roProc)
    rmSync(TMP_DIR, { recursive: true, force: true })
  }
})

test('initialize exposes serverInfo.version 1.20.1 and server instructions', { timeout: 15000 }, async () => {
  const info = main.initializeResult
  assert.equal(info.serverInfo.version, '1.20.1')
  assertServerInstructions(info)
})

test('initialize + tools/list: 421 unique tools (27 S3 + 125 batch 1 + 135 batch 2 + 123 batch 3 + 11 firehose) with typed schemas and annotations', { timeout: 15000 }, async () => {
  const tools = await main.listTools()
  assert.equal(tools.length, 421, `expected 421 tools, got ${tools.length}`)
  assert.equal(new Set(tools.map((t) => t.name)).size, 421, 'tool names not unique')
  const batch2Prefixes = [
    'vpc',
    'iam',
    'ec2',
    'cloudfront',
    'sqs',
    'secretsmanager',
    'cloudwatchlogs',
    'cloudwatch',
    'stepfunctions',
  ]
  for (const prefix of batch2Prefixes) {
    assert.ok(tools.some((t) => t.name.startsWith(`${prefix}_`)), `missing batch-2 tools for ${prefix}`)
  }
  const batch3Prefixes = ['cognito', 'sesv2', 'kinesis', 'lambda', 'kms', 'elasticache', 'ecr', 'opensearch']
  for (const prefix of batch3Prefixes) {
    assert.ok(tools.some((t) => t.name.startsWith(`${prefix}_`)), `missing batch-3 tools for ${prefix}`)
  }
  const batch3Count = tools.filter((t) => batch3Prefixes.some((p) => t.name.startsWith(`${p}_`))).length
  assert.equal(batch3Count, 123, `expected 123 batch-3 tools, got ${batch3Count}`)
  const s3Tools = tools.filter((t) => t.name.startsWith('s3_'))
  const names = s3Tools.map((t) => t.name)
  assert.equal(s3Tools.length, 27, `expected 27 S3 tools, got ${s3Tools.length} of ${tools.length}`)
  assert.equal(new Set(names).size, 27, 'S3 tool names not unique')
  assert.deepEqual([...names].sort(), [...ALL_TOOLS].sort())

  for (const t of s3Tools) {
    assert.ok(t.description && t.description.length > 0, `${t.name} missing description`)
    assert.ok(t.title && t.title.length > 0, `${t.name} missing title`)
    assert.equal(t.inputSchema?.type, 'object', `${t.name} inputSchema not object`)
    assert.equal(typeof t.inputSchema?.properties, 'object', `${t.name} inputSchema properties missing`)
    const isReadOnly = READ_ONLY_TOOLS.includes(t.name)
    assert.equal(t.annotations?.readOnlyHint, isReadOnly, `${t.name} readOnlyHint wrong`)
    assert.equal(
      t.annotations?.destructiveHint,
      DESTRUCTIVE_TOOLS.includes(t.name),
      `${t.name} destructiveHint wrong`,
    )
  }

  const byName = Object.fromEntries(tools.map((t) => [t.name, t]))
  assert.deepEqual(byName.s3_create_bucket.inputSchema.required, ['bucket'])
  assert.equal(byName.s3_create_bucket.inputSchema.properties.bucket.type, 'string')
  assert.deepEqual([...byName.s3_get_object.inputSchema.required].sort(), ['bucket', 'key'])
  assert.deepEqual(byName.s3_list_objects_v2.inputSchema.required, ['bucket'])
  assert.ok(
    ['number', 'integer'].includes(byName.s3_list_objects_v2.inputSchema.properties.maxKeys.type),
    `maxKeys not numeric schema: ${JSON.stringify(byName.s3_list_objects_v2.inputSchema.properties.maxKeys)}`,
  )
  assert.deepEqual(byName.s3_list_buckets.inputSchema.required ?? [], [])
})

test('s3_list_buckets returns structured JSON matching text content', { timeout: 10000 }, async () => {
  const res = await main.call('s3_list_buckets', {})
  assert.equal(res.isError, false, res.text)
  assert.ok(Array.isArray(res.parsed.buckets), res.text)
  assert.ok(res.parsed.owner && typeof res.parsed.owner.id === 'string', res.text)
  assert.deepEqual(res.structured, res.parsed)
})

test('S3 bucket/object lifecycle through MCP tools', { timeout: 20000 }, async () => {
  const ts = Date.now()
  const bucket = `test-mcp-${ts}`
  const key = 'qa/file.txt'
  const body = `hello-mcp-${ts}-PAYLOADMARKER`
  let created = false

  try {
    const create = await main.call('s3_create_bucket', { bucket })
    assert.equal(create.isError, false, create.text)
    assert.deepEqual(create.parsed, { bucket, location: `/${bucket}` })
    assert.deepEqual(create.structured, create.parsed)
    created = true
    assert.ok((await listBuckets(main)).includes(bucket), 'bucket missing after create')

    const put = await main.call('s3_put_object', { bucket, key, body, contentType: 'text/plain' })
    assert.equal(put.isError, false, put.text)
    assert.equal(put.parsed.bucket, bucket)
    assert.equal(put.parsed.key, key)
    assert.match(put.parsed.etag, /^".+"$/)

    const list = await main.call('s3_list_objects_v2', { bucket })
    assert.equal(list.isError, false, list.text)
    assert.equal(list.parsed.name, bucket)
    assert.equal(list.parsed.keyCount, 1)
    assert.equal(list.parsed.isTruncated, false)
    assert.deepEqual(list.parsed.commonPrefixes, [])
    assert.equal(list.parsed.contents.length, 1)
    assert.equal(list.parsed.contents[0].key, key)
    assert.equal(list.parsed.contents[0].size, Buffer.byteLength(body))
    assert.equal(list.parsed.contents[0].etag, put.parsed.etag)

    const get = await main.call('s3_get_object', { bucket, key })
    assert.equal(get.isError, false, get.text)
    assert.deepEqual(Object.keys(get.parsed).sort(), [
      'bodyOmitted',
      'bucket',
      'contentLength',
      'contentType',
      'etag',
      'expiresInSeconds',
      'key',
      'lastModified',
      'metadata',
      'presignedUrl',
    ])
    assert.equal(get.parsed.bucket, bucket)
    assert.equal(get.parsed.key, key)
    assert.equal(get.parsed.contentType, 'text/plain')
    assert.equal(get.parsed.contentLength, Buffer.byteLength(body))
    assert.equal(get.parsed.etag, put.parsed.etag)
    assert.equal(typeof get.parsed.lastModified, 'string')
    assert.deepEqual(get.parsed.metadata, {})
    assert.equal(get.parsed.expiresInSeconds, 3600)
    assert.equal(get.parsed.bodyOmitted, true)
    assert.ok(
      get.parsed.presignedUrl.startsWith(`${EMULATOR}/${bucket}/`),
      `unexpected presignedUrl: ${get.parsed.presignedUrl}`,
    )
    assert.equal(get.text.includes(body), false, 'raw object bytes leaked in text content')
    assert.equal(JSON.stringify(get.raw).includes(body), false, 'raw object bytes leaked in result')

    const head = await main.call('s3_head_object', { bucket, key })
    assert.equal(head.isError, false, head.text)
    assert.equal(head.parsed.bucket, bucket)
    assert.equal(head.parsed.key, key)
    assert.equal(head.parsed.contentType, 'text/plain')
    assert.equal(head.parsed.contentLength, Buffer.byteLength(body))
    assert.equal(head.parsed.etag, put.parsed.etag)

    const delObj = await main.call('s3_delete_object', { bucket, key })
    assert.equal(delObj.isError, false, delObj.text)
    assert.deepEqual(delObj.parsed, { bucket, key, deleteMarker: false, deleted: true })

    const listAfter = await main.call('s3_list_objects_v2', { bucket })
    assert.equal(listAfter.isError, false, listAfter.text)
    assert.equal(listAfter.parsed.keyCount, 0)
    assert.deepEqual(listAfter.parsed.contents, [])

    const delBucket = await main.call('s3_delete_bucket', { bucket })
    assert.equal(delBucket.isError, false, delBucket.text)
    assert.deepEqual(delBucket.parsed, { bucket, deleted: true })
    created = false
    assert.equal((await listBuckets(main)).includes(bucket), false, 'bucket still listed after delete')
  } finally {
    if (created) {
      await main.call('s3_delete_bucket', { bucket })
      const left = await listBuckets(main)
      assert.equal(left.includes(bucket), false, `finally cleanup failed for ${bucket}`)
    }
  }
})

test('argument errors return MCP tool errors with exact messages', { timeout: 10000 }, async () => {
  const missing = await main.call('s3_get_object', { bucket: 'test-mcp-nope' })
  assert.equal(missing.isError, true)
  assert.equal(missing.text, 'tool "s3_get_object": invalid arguments: key is required')
  assert.equal(missing.structured, undefined)

  const unknown = await main.call('s3_list_buckets', { bogus: 1 })
  assert.equal(unknown.isError, true)
  assert.equal(unknown.text, 'tool "s3_list_buckets": invalid arguments: json: unknown field "bogus"')
})

test('READ_ONLY_MODE=true blocks mutating tools and allows reads', { timeout: 15000 }, async () => {
  const bucket = `test-mcp-ro-${Date.now()}`
  const create = await ro.call('s3_create_bucket', { bucket })
  assert.equal(create.isError, true)
  assert.equal(
    create.text,
    'tool "s3_create_bucket": blocked: server is in read-only mode (READ_ONLY_MODE=true)',
  )

  const presignPut = await ro.call('s3_presign_put_object', { bucket, key: 'x' })
  assert.equal(presignPut.isError, true)
  assert.equal(
    presignPut.text,
    'tool "s3_presign_put_object": blocked: server is in read-only mode (READ_ONLY_MODE=true)',
  )

  const put = await ro.call('s3_put_object', { bucket, key: 'x', body: 'y' })
  assert.equal(put.isError, true)
  assert.equal(
    put.text,
    'tool "s3_put_object": blocked: server is in read-only mode (READ_ONLY_MODE=true)',
  )

  const list = await ro.call('s3_list_buckets', {})
  assert.equal(list.isError, false, list.text)
  assert.ok(Array.isArray(list.parsed.buckets))
  assert.equal(list.parsed.buckets.some((b) => b.name === bucket), false, 'blocked create persisted bucket')
})

test('MCP disabled by default: unset MCP_ENABLED starts healthy proxy, no MCP listener, disabled log', { timeout: 15000 }, async () => {
  const proxyPort = '18085'
  const mcpHost = '127.0.0.1:18086'
  const env = {
    ...process.env,
    AWS_ENDPOINT: EMULATOR,
    PROXY_PORT: proxyPort,
    MCP_HOST: mcpHost,
  }
  delete env.MCP_ENABLED
  const child = spawn(BIN, [], { cwd: REPO_ROOT, env, stdio: ['ignore', 'pipe', 'pipe'] })
  let logs = ''
  child.stdout.on('data', (d) => (logs += d))
  child.stderr.on('data', (d) => (logs += d))
  const proc = { child, label: 'default-off proxy', getLogs: () => logs }
  try {
    let healthy = false
    const deadline = Date.now() + 8000
    while (Date.now() < deadline) {
      if (child.exitCode !== null) throw new Error(`default-off proxy exited code=${child.exitCode}\n${logs}`)
      try {
        const res = await fetch(`http://127.0.0.1:${proxyPort}/health`)
        if (res.status === 200) {
          healthy = true
          break
        }
      } catch {
        /* retry */
      }
      await new Promise((r) => setTimeout(r, 100))
    }
    assert.ok(healthy, `default-off proxy not healthy: ${logs}`)
    assert.match(logs, /MCP server disabled \(set MCP_ENABLED=true to enable\)/)
    const reachable = await fetch(`http://${mcpHost}/mcp`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
    }).then(
      (r) => `status:${r.status}`,
      () => 'refused',
    )
    assert.equal(reachable, 'refused', `MCP endpoint reachable while disabled: ${reachable}`)
  } finally {
    await stopProxy(proc)
  }
})
