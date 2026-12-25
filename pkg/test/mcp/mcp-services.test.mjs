import { test, before, after } from 'node:test'
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { spawn, spawnSync } from 'node:child_process'
import { mkdirSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..')
const EMULATOR = process.env.AWS_ENDPOINT || 'http://localhost:4566'
const MAIN_PROXY_PORT = process.env.MCP_B30_PROXY_PORT || '18091'
const MAIN_MCP_HOST = process.env.MCP_B30_MCP_HOST || '127.0.0.1:18092'
const RO_PROXY_PORT = process.env.MCP_B30_RO_PROXY_PORT || '18093'
const RO_MCP_HOST = process.env.MCP_B30_RO_MCP_HOST || '127.0.0.1:18094'
const TMP_DIR = path.join(tmpdir(), `b31-mcp-smoke-${process.pid}`)
const BIN = path.join(TMP_DIR, 'server')
const PREFIX = 'test-mcp-b31-'

const SERVICE_COUNTS = {
  s3: 27,
  apigateway: 53,
  dynamodb: 16,
  dynamodbstreams: 4,
  msk: 5,
  cloudformation: 6,
  rds: 7,
  sns: 8,
  ssm: 9,
  ecs: 17,
  vpc: 32,
  iam: 29,
  ec2: 14,
  cloudfront: 10,
  sqs: 10,
  secretsmanager: 10,
  cloudwatchlogs: 10,
  cloudwatch: 10,
  stepfunctions: 10,
}

const BATCH2_SERVICES = [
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

const BATCH2_READ_ONLY_COUNTS = {
  vpc: 8,
  iam: 14,
  ec2: 4,
  cloudfront: 4,
  sqs: 4,
  secretsmanager: 4,
  cloudwatchlogs: 4,
  cloudwatch: 6,
  stepfunctions: 5,
}

const BATCH2_DESTRUCTIVE_COUNTS = {
  vpc: 11,
  iam: 7,
  ec2: 4,
  cloudfront: 2,
  sqs: 3,
  secretsmanager: 1,
  cloudwatchlogs: 1,
  cloudwatch: 1,
  stepfunctions: 2,
}

const READS = [
  ['apigateway_get_apis', {}, (p) => p.Items],
  ['apigateway_get_rest_apis', {}, (p) => p.Items],
  ['dynamodb_list_tables', {}, (p) => p.tableNames],
  ['dynamodbstreams_dynamodb_streams_list_streams', {}, (p) => p.Streams],
  ['msk_list_clusters_v2', {}, (p) => p.ClusterInfoList],
  ['cloudformation_list_stacks', {}, (p) => p.StackSummaries],
  ['rds_describe_db_instances', {}, (p) => p.DBInstances],
  ['sns_list_topics', {}, (p) => p.Topics],
  ['ssm_describe_parameters_or_batch_get', {}, (p) => p.Parameters],
  ['ecs_list_clusters', {}, (p) => p.ClusterArns],
]

const BATCH2_READS = [
  ['vpc_vpc_describe_vpcs', {}, (p) => p.Vpcs],
  ['iam_list_users', {}, (p) => p.Users],
  ['ec2_describe_instances', {}, (p) => p.Reservations],
  ['cloudfront_list_distributions', { maxItems: 100 }, (p) => p.DistributionList?.Items],
  ['sqs_list_queues', {}, (p) => p.QueueUrls],
  ['secretsmanager_list_secrets', {}, (p) => p.SecretList],
  ['cloudwatchlogs_describe_log_groups', {}, (p) => p.LogGroups],
  ['cloudwatch_describe_alarms', {}, (p) => p.MetricAlarms],
  ['stepfunctions_list_state_machines', {}, (p) => p.StateMachines],
]

const READ_ONLY_HINTS = [
  'apigateway_get_apis',
  'apigateway_get_rest_apis',
  'dynamodb_list_tables',
  'dynamodbstreams_dynamodb_streams_list_streams',
  'msk_list_clusters_v2',
  'cloudformation_list_stacks',
  'rds_describe_db_instances',
  'sns_list_topics',
  'ssm_describe_parameters_or_batch_get',
  'ecs_list_clusters',
  ...BATCH2_READS.map(([name]) => name),
]

const WRITE_HINTS = [
  'apigateway_create_api',
  'apigateway_create_rest_api',
  'dynamodb_create_table',
  'dynamodb_put_item',
  'msk_create_cluster_v2',
  'cloudformation_create_stack',
  'rds_create_db_instance',
  'sns_create_topic',
  'sns_publish',
  'ssm_put_parameter',
  'ecs_create_cluster',
  'vpc_vpc_create_vpc',
  'iam_create_user',
  'ec2_run_instance',
  'cloudfront_create_origin_access_control',
  'sqs_create_queue',
  'secretsmanager_create_secret',
  'cloudwatchlogs_create_log_group',
  'cloudwatch_put_metric_alarm',
  'stepfunctions_start_execution',
]

const DESTRUCTIVE_HINTS = [
  'apigateway_delete_api',
  'apigateway_delete_rest_api',
  'dynamodb_delete_table',
  'dynamodb_delete_item',
  'msk_delete_msk_cluster',
  'cloudformation_delete_stack',
  'rds_delete_db_instance',
  'sns_delete_topic',
  'ssm_delete_parameter',
  'ecs_delete_cluster',
  'vpc_vpc_delete_vpc',
  'vpc_vpc_detach_internet_gateway',
  'vpc_vpc_release_elastic_ip',
  'iam_delete_user',
  'iam_delete_access_key',
  'ec2_stop_instance',
  'ec2_delete_key_pair',
  'cloudfront_delete_distribution',
  'sqs_purge_queue',
  'sqs_delete_queue',
  'secretsmanager_delete_secret',
  'cloudwatchlogs_delete_log_group',
  'cloudwatch_delete_alarms',
  'stepfunctions_delete_state_machine',
  'stepfunctions_stop_execution',
]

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
    const res = await fetch(this.url, { method: 'POST', headers, body: JSON.stringify(body) })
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
    const r = await this.post({
      jsonrpc: '2.0',
      id: ++this.nextId,
      method: 'initialize',
      params: {
        protocolVersion: '2025-03-26',
        capabilities: {},
        clientInfo: { name: 'qa-b31-smoke', version: '1.0.0' },
      },
    })
    if (r.error) throw new Error(`initialize error: ${JSON.stringify(r.error)}`)
    await this.post({ jsonrpc: '2.0', method: 'notifications/initialized' }, true)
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
    return { isError: result.isError === true, text, parsed, structured: result.structuredContent }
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

async function collectAll(client, tool, baseArgs, getItems, getNext, nextKey, maxPages = 30) {
  const out = []
  let args = { ...baseArgs }
  for (let page = 0; page < maxPages; page++) {
    const res = await client.call(tool, args)
    if (res.isError) throw new Error(`${tool} failed while scanning: ${res.text}`)
    const parsed = res.parsed || {}
    out.push(...getItems(parsed))
    const next = getNext(parsed)
    if (!next) break
    args = { ...baseArgs, [nextKey]: next }
  }
  return out
}

async function scanLeftovers(client) {
  const matches = (s) => typeof s === 'string' && s.includes(PREFIX)
  const topics = await collectAll(client, 'sns_list_topics', {}, (p) => p.Topics || [], (p) => p.NextToken, 'nextToken')
  const params = await collectAll(
    client,
    'ssm_describe_parameters_or_batch_get',
    {},
    (p) => p.Parameters || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const tables = await collectAll(
    client,
    'dynamodb_list_tables',
    {},
    (p) => p.tableNames || [],
    (p) => p.LastEvaluatedTableName,
    'exclusiveStartTableName',
  )
  const apis = await collectAll(
    client,
    'apigateway_get_apis',
    { maxResults: 100 },
    (p) => p.Items || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const restApis = await collectAll(
    client,
    'apigateway_get_rest_apis',
    { limit: 500 },
    (p) => p.Items || [],
    (p) => p.Position,
    'position',
  )
  const stacks = await collectAll(
    client,
    'cloudformation_list_stacks',
    {},
    (p) => p.StackSummaries || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const clusters = await collectAll(
    client,
    'ecs_list_clusters',
    { maxResults: 100 },
    (p) => p.ClusterArns || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const rds = await collectAll(
    client,
    'rds_describe_db_instances',
    { maxRecords: 100 },
    (p) => p.DBInstances || [],
    (p) => p.Marker,
    'marker',
  )
  const msk = await collectAll(
    client,
    'msk_list_clusters_v2',
    { maxResults: 100 },
    (p) => p.ClusterInfoList || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const queues = await collectAll(
    client,
    'sqs_list_queues',
    { maxResults: 100 },
    (p) => p.QueueUrls || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const iamUsers = await collectAll(
    client,
    'iam_list_users',
    { maxItems: 100 },
    (p) => p.Users || [],
    (p) => p.Marker,
    'marker',
  )
  const secrets = await collectAll(
    client,
    'secretsmanager_list_secrets',
    { maxResults: 100 },
    (p) => p.SecretList || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const logGroups = await collectAll(
    client,
    'cloudwatchlogs_describe_log_groups',
    { limit: 50 },
    (p) => p.LogGroups || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const keyPairs = await collectAll(
    client,
    'ec2_describe_key_pairs',
    {},
    (p) => p.KeyPairs || [],
    () => null,
    'nextToken',
  )
  const securityGroups = await collectAll(
    client,
    'ec2_describe_security_groups',
    { maxResults: 100 },
    (p) => p.SecurityGroups || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const alarms = await collectAll(
    client,
    'cloudwatch_describe_alarms',
    { maxRecords: 100 },
    (p) => p.MetricAlarms || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const stateMachines = await collectAll(
    client,
    'stepfunctions_list_state_machines',
    { maxResults: 100 },
    (p) => p.StateMachines || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const oacs = await collectAll(
    client,
    'cloudfront_list_origin_access_controls',
    { maxItems: 100 },
    (p) => p.OriginAccessControlList?.Items || [],
    (p) => p.OriginAccessControlList?.NextMarker,
    'marker',
  )
  const vpcs = (await client.call('vpc_vpc_describe_vpcs', {})).parsed?.Vpcs || []
  return {
    snsTopics: topics.map((t) => t.TopicArn).filter(matches),
    ssmParameters: params.map((p) => p.Name).filter(matches),
    dynamodbTables: tables.filter(matches),
    apigatewayApis: apis.filter((a) => matches(a.Name)).map((a) => a.ApiId),
    restApis: restApis.filter((a) => matches(a.Name)).map((a) => a.Id),
    cloudformationStacks: stacks
      .filter((s) => matches(s.StackName) && s.StackStatus !== 'DELETE_COMPLETE')
      .map((s) => s.StackName),
    ecsClusters: clusters.filter(matches).map((arn) => String(arn).split('/').pop()),
    rdsInstances: rds.map((i) => i.DBInstanceIdentifier).filter(matches),
    mskClusters: msk.filter((c) => matches(c.ClusterName)).map((c) => c.ClusterArn),
    sqsQueues: queues.filter(matches),
    iamUsers: iamUsers.filter((u) => matches(u.UserName)).map((u) => u.UserName),
    secrets: secrets.filter((s) => matches(s.Name)).map((s) => s.Name),
    logGroups: logGroups
      .map((g) => g.LogGroupName || g.LogGroupArn || g.Arn)
      .filter(matches),
    keyPairs: keyPairs.filter((k) => matches(k.KeyName)).map((k) => k.KeyName),
    securityGroups: securityGroups.filter((g) => matches(g.GroupName)).map((g) => g.GroupId),
    cloudwatchAlarms: alarms.filter((a) => matches(a.AlarmName)).map((a) => a.AlarmName),
    stateMachines: stateMachines.filter((s) => matches(s.Name)).map((s) => s.StateMachineArn),
    cloudfrontOacs: oacs.filter((o) => matches(o.Name)).map((o) => o.Id),
    vpcs: vpcs
      .filter((v) => typeof v.CidrBlock === 'string' && v.CidrBlock.startsWith('10.231.'))
      .map((v) => v.VpcId),
  }
}

async function purgeLeftovers(client) {
  const l = await scanLeftovers(client)
  const attempt = async (tool, args) => {
    try {
      await client.call(tool, args)
    } catch {
      /* best-effort; final scan asserts emptiness */
    }
  }
  for (const topicArn of l.snsTopics) await attempt('sns_delete_topic', { topicArn })
  for (const parameterName of l.ssmParameters) await attempt('ssm_delete_parameter', { parameterName })
  for (const tableName of l.dynamodbTables) await attempt('dynamodb_delete_table', { tableName })
  for (const apiId of l.apigatewayApis) await attempt('apigateway_delete_api', { apiId })
  for (const restApiId of l.restApis) await attempt('apigateway_delete_rest_api', { restApiId })
  for (const stackName of l.cloudformationStacks) await attempt('cloudformation_delete_stack', { stackName })
  for (const clusterName of l.ecsClusters) await attempt('ecs_delete_cluster', { clusterName })
  for (const dbInstanceIdentifier of l.rdsInstances) {
    await attempt('rds_delete_db_instance', { dbInstanceIdentifier, skipFinalSnapshot: true })
  }
  for (const clusterArn of l.mskClusters) {
    if (typeof clusterArn === 'string' && clusterArn.startsWith('arn:')) {
      await attempt('msk_delete_msk_cluster', { clusterArn })
    }
  }
  for (const queueUrl of l.sqsQueues) await attempt('sqs_delete_queue', { queueUrl })
  for (const userName of l.iamUsers) await attempt('iam_delete_user', { userName })
  for (const secretId of l.secrets) {
    await attempt('secretsmanager_delete_secret', { secretId, forceDeleteWithoutRecovery: true })
  }
  for (const logGroupName of l.logGroups) await attempt('cloudwatchlogs_delete_log_group', { logGroupName })
  for (const keyName of l.keyPairs) await attempt('ec2_delete_key_pair', { keyName })
  for (const groupId of l.securityGroups) await attempt('ec2_delete_security_group', { groupId })
  for (const alarmName of l.cloudwatchAlarms) await attempt('cloudwatch_delete_alarms', { alarmNames: [alarmName] })
  for (const stateMachineArn of l.stateMachines) {
    await attempt('stepfunctions_delete_state_machine', { stateMachineArn })
  }
  for (const id of l.cloudfrontOacs) {
    await attempt('cloudfront_delete_origin_access_control', { originAccessControlId: id })
  }
  for (const vpcId of l.vpcs) await attempt('vpc_vpc_delete_vpc', { vpcId })
}

async function assertNoLeftovers(client, timeoutMs = 5000) {
  const deadline = Date.now() + timeoutMs
  let nonEmpty = {}
  for (;;) {
    const l = await scanLeftovers(client)
    nonEmpty = Object.fromEntries(Object.entries(l).filter(([, v]) => v.length > 0))
    if (Object.keys(nonEmpty).length === 0) return
    if (Date.now() >= deadline) break
    await new Promise((r) => setTimeout(r, 100))
  }
  assert.deepEqual(nonEmpty, {}, `test-mcp-b31 leftovers: ${JSON.stringify(nonEmpty)}`)
}

async function waitFor(fn, predicate, timeoutMs = 5000) {
  const deadline = Date.now() + timeoutMs
  for (;;) {
    const value = await fn()
    if (predicate(value)) return value
    if (Date.now() >= deadline) return value
    await new Promise((r) => setTimeout(r, 100))
  }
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

  mainProc = startProxy({
    proxyPort: MAIN_PROXY_PORT,
    mcpHost: MAIN_MCP_HOST,
    readOnly: false,
    label: 'main proxy',
  })
  main = await waitForMcp(`http://${MAIN_MCP_HOST}/mcp`, mainProc)

  roProc = startProxy({
    proxyPort: RO_PROXY_PORT,
    mcpHost: RO_MCP_HOST,
    readOnly: true,
    label: 'read-only proxy',
  })
  ro = await waitForMcp(`http://${RO_MCP_HOST}/mcp`, roProc)
})

after(async () => {
  try {
    if (main) {
      await purgeLeftovers(main)
      await assertNoLeftovers(main, 5000)
    }
  } finally {
    await stopProxy(mainProc)
    await stopProxy(roProc)
    rmSync(TMP_DIR, { recursive: true, force: true })
  }
})

test('tools/list: 287 unique tools (135 batch 2) with per-service counts, schemas and annotations', { timeout: 15000 }, async () => {
  const tools = await main.listTools()
  const names = tools.map((t) => t.name)
  assert.equal(tools.length, 287, `expected 287 tools, got ${tools.length}`)
  assert.equal(new Set(names).size, 287, 'tool names not unique')

  for (const prefix of Object.keys(SERVICE_COUNTS)) {
    const count = names.filter((n) => n.startsWith(`${prefix}_`)).length
    assert.equal(count, SERVICE_COUNTS[prefix], `${prefix} tool count`)
  }
  for (const prefix of BATCH2_SERVICES) {
    const group = tools.filter((t) => t.name.startsWith(`${prefix}_`))
    assert.equal(
      group.filter((t) => t.annotations.readOnlyHint).length,
      BATCH2_READ_ONLY_COUNTS[prefix],
      `${prefix} read-only count`,
    )
    assert.equal(
      group.filter((t) => t.annotations.destructiveHint).length,
      BATCH2_DESTRUCTIVE_COUNTS[prefix],
      `${prefix} destructive count`,
    )
  }
  const prefixes = Object.keys(SERVICE_COUNTS)
  const unknown = names.filter((n) => !prefixes.some((p) => n.startsWith(`${p}_`)))
  assert.deepEqual(unknown, [], `tools with unknown service prefix: ${unknown.join(', ')}`)

  for (const t of tools) {
    assert.match(t.name, /^[a-z][a-z0-9_]*$/, `invalid tool name ${t.name}`)
    assert.ok(typeof t.description === 'string' && t.description.length > 0, `${t.name} missing description`)
    assert.ok(typeof t.title === 'string' && t.title.length > 0, `${t.name} missing title`)
    assert.equal(t.inputSchema?.type, 'object', `${t.name} inputSchema not object`)
    assert.equal(typeof t.inputSchema?.properties, 'object', `${t.name} inputSchema properties missing`)
    assert.ok(t.annotations && typeof t.annotations === 'object', `${t.name} annotations missing`)
    assert.equal(typeof t.annotations.readOnlyHint, 'boolean', `${t.name} readOnlyHint missing`)
    assert.equal(typeof t.annotations.destructiveHint, 'boolean', `${t.name} destructiveHint missing`)
    assert.equal(
      t.annotations.readOnlyHint && t.annotations.destructiveHint,
      false,
      `${t.name} cannot be both read-only and destructive`,
    )
    if (t.inputSchema.required !== undefined) {
      assert.ok(Array.isArray(t.inputSchema.required), `${t.name} required not array`)
      for (const key of t.inputSchema.required) {
        assert.ok(
          Object.prototype.hasOwnProperty.call(t.inputSchema.properties, key),
          `${t.name} required field ${key} missing from properties`,
        )
      }
    }
  }

  const byName = Object.fromEntries(tools.map((t) => [t.name, t]))
  for (const name of [
    'dynamodbstreams_dynamodb_streams_list_streams',
    'dynamodbstreams_dynamodb_streams_describe_stream',
    'dynamodbstreams_dynamodb_streams_get_shard_iterator',
    'dynamodbstreams_dynamodb_streams_get_records',
  ]) {
    assert.equal(byName[name].annotations.readOnlyHint, true, `${name} readOnlyHint`)
    assert.equal(byName[name].annotations.destructiveHint, false, `${name} destructiveHint`)
  }
  for (const name of READ_ONLY_HINTS) {
    assert.equal(byName[name].annotations.readOnlyHint, true, `${name} readOnlyHint`)
    assert.equal(byName[name].annotations.destructiveHint, false, `${name} destructiveHint`)
  }
  for (const name of WRITE_HINTS) {
    assert.equal(byName[name].annotations.readOnlyHint, false, `${name} readOnlyHint`)
    assert.equal(byName[name].annotations.destructiveHint, false, `${name} destructiveHint`)
  }
  for (const name of DESTRUCTIVE_HINTS) {
    assert.equal(byName[name].annotations.readOnlyHint, false, `${name} readOnlyHint`)
    assert.equal(byName[name].annotations.destructiveHint, true, `${name} destructiveHint`)
  }

  assert.deepEqual(byName.apigateway_get_apis.inputSchema.required ?? [], [])
  assert.equal(byName.apigateway_get_apis.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.apigateway_get_apis.inputSchema.properties.nextToken.type, 'string')
  assert.deepEqual(byName.apigateway_get_rest_apis.inputSchema.required ?? [], [])
  assert.equal(byName.apigateway_get_rest_apis.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.apigateway_get_rest_apis.inputSchema.properties.position.type, 'string')
  assert.deepEqual(byName.apigateway_create_api.inputSchema.required, ['name'])
  assert.equal(byName.apigateway_create_api.inputSchema.properties.protocolType.type, 'string')
  assert.deepEqual([...byName.dynamodb_create_table.inputSchema.required].sort(), [
    'attributeDefinitions',
    'keySchema',
    'tableName',
  ])
  assert.deepEqual([...byName.dynamodb_put_item.inputSchema.required].sort(), ['item', 'tableName'])
  assert.equal(byName.dynamodb_put_item.inputSchema.properties.item.type, 'object')
  assert.equal(byName.dynamodb_list_tables.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.dynamodb_list_tables.inputSchema.properties.exclusiveStartTableName.type, 'string')
  assert.equal(byName.dynamodbstreams_dynamodb_streams_list_streams.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.msk_list_clusters_v2.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.msk_list_clusters_v2.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.cloudformation_list_stacks.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.rds_describe_db_instances.inputSchema.properties.maxRecords.type, 'number')
  assert.equal(byName.rds_describe_db_instances.inputSchema.properties.marker.type, 'string')
  assert.deepEqual(byName.sns_create_topic.inputSchema.required, ['name'])
  assert.equal(byName.sns_list_topics.inputSchema.properties.nextToken.type, 'string')
  assert.deepEqual([...byName.ssm_put_parameter.inputSchema.required].sort(), ['name', 'type', 'value'])
  assert.equal(byName.ssm_describe_parameters_or_batch_get.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.ssm_describe_parameters_or_batch_get.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.ecs_list_clusters.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.ecs_list_clusters.inputSchema.properties.nextToken.type, 'string')

  // Batch 2 naming quirks, schemas and pagination passthrough
  for (const name of [
    'vpc_vpc_describe_vpcs',
    'vpc_vpc_create_vpc',
    'iam_list_policies_or_get_by_arn',
    'ec2_stop_instance',
    'cloudfront_create_origin_access_control',
    'sqs_list_queues',
    'secretsmanager_get_random_password_get',
    'cloudwatchlogs_describe_log_groups',
    'cloudwatch_get_metric_data_legacy',
    'stepfunctions_list_state_machines',
  ]) {
    assert.ok(byName[name], `missing batch-2 tool ${name}`)
  }
  assert.deepEqual(
    Object.keys(byName.vpc_vpc_describe_elastic_ips.inputSchema.properties).sort(),
    ['allocationIds', 'filters', 'publicIps'],
  )
  assert.deepEqual(byName.vpc_vpc_describe_elastic_ips.inputSchema.required ?? [], [])
  assert.equal(byName.vpc_vpc_describe_vpcs.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.vpc_vpc_describe_vpcs.inputSchema.properties.maxResults.type, 'number')
  assert.deepEqual(byName.vpc_vpc_create_vpc.inputSchema.required, ['cidrBlock'])
  assert.equal(byName.iam_list_policies_or_get_by_arn.inputSchema.properties.marker.type, 'string')
  assert.equal(byName.iam_list_policies_or_get_by_arn.inputSchema.properties.maxItems.type, 'number')
  assert.deepEqual(byName.iam_create_user.inputSchema.required, ['userName'])
  assert.deepEqual(byName.ec2_stop_instance.inputSchema.required, ['instanceId'])
  assert.equal(byName.ec2_describe_instances.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.ec2_describe_instances.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.cloudfront_list_distributions.inputSchema.properties.marker.type, 'string')
  assert.equal(byName.cloudfront_list_distributions.inputSchema.properties.maxItems.type, 'number')
  assert.deepEqual(byName.sqs_create_queue.inputSchema.required, ['queueName'])
  assert.equal(byName.sqs_list_queues.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.sqs_list_queues.inputSchema.properties.maxResults.type, 'number')
  assert.deepEqual(byName.secretsmanager_get_random_password_get.inputSchema.required ?? [], [])
  assert.equal(byName.secretsmanager_get_random_password_get.inputSchema.properties.passwordLength.type, 'number')
  assert.equal(byName.secretsmanager_list_secrets.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.secretsmanager_list_secrets.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.cloudwatchlogs_describe_log_groups.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.cloudwatchlogs_describe_log_groups.inputSchema.properties.nextToken.type, 'string')
  assert.deepEqual(byName.cloudwatch_get_metric_data_legacy.inputSchema.required, ['metricDataQueries'])
  assert.equal(byName.cloudwatch_get_metric_data_legacy.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.cloudwatch_describe_alarms.inputSchema.properties.maxRecords.type, 'number')
  assert.equal(byName.cloudwatch_describe_alarms.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.stepfunctions_list_state_machines.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.stepfunctions_list_state_machines.inputSchema.properties.nextToken.type, 'string')
})

test('representative reads work for all 9 covered services plus API Gateway V1 and V2', { timeout: 15000 }, async () => {
  for (const [name, args, pick] of READS) {
    const res = await main.call(name, args)
    assert.equal(res.isError, false, `${name} failed: ${res.text}`)
    assert.ok(res.parsed && typeof res.parsed === 'object', `${name} not JSON: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} expected array in response: ${res.text}`)
    assert.deepEqual(res.structured, res.parsed, `${name} structuredContent != text JSON`)
  }
})

test('representative reads work for all 9 batch-2 services', { timeout: 15000 }, async () => {
  for (const [name, args, pick] of BATCH2_READS) {
    const res = await main.call(name, args)
    assert.equal(res.isError, false, `${name} failed: ${res.text}`)
    assert.ok(res.parsed && typeof res.parsed === 'object', `${name} not JSON: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} expected array in response: ${res.text}`)
    assert.deepEqual(res.structured, res.parsed, `${name} structuredContent != text JSON`)
  }

  const eip = await main.call('vpc_vpc_describe_elastic_ips', {
    allocationIds: ['eipalloc-test-mcp-b31'],
    publicIps: ['192.0.2.1'],
    filters: [{ Name: 'domain', Values: ['vpc'] }],
  })
  assert.equal(eip.isError, false, `vpc_vpc_describe_elastic_ips valid call failed: ${eip.text}`)
  assert.ok(Array.isArray(eip.parsed.Addresses), `Addresses not array: ${eip.text}`)

  const pwd = await main.call('secretsmanager_get_random_password_get', { passwordLength: 20 })
  assert.equal(pwd.isError, false, `get_random_password failed: ${pwd.text}`)
  assert.equal(pwd.parsed.RandomPassword.length, 20)
  assert.equal(typeof pwd.parsed.RandomPassword, 'string')

  const legacy = await main.call('cloudwatch_get_metric_data_legacy', {
    metricDataQueries: [{ id: 'm1', expression: 'm1' }],
  })
  assert.equal(legacy.isError, true, 'legacy get_metric_data without time range unexpectedly succeeded')
  assert.ok(
    legacy.text.startsWith('tool "cloudwatch_get_metric_data_legacy":'),
    `legacy get_metric_data unexpected error: ${legacy.text}`,
  )
  assert.equal(legacy.structured, undefined)
})

test('SNS topic lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const name = `${PREFIX}${ts}-sns`
  const endpoint = `http://127.0.0.1:9/${name}`
  let topicArn = null
  let subscriptionArn = null
  try {
    const create = await main.call('sns_create_topic', { name })
    assert.equal(create.isError, false, create.text)
    topicArn = create.parsed.TopicArn
    assert.match(topicArn, new RegExp(`^arn:aws:sns:[a-z0-9-]+:[0-9]{12}:${name}$`))

    const topicsBefore = await collectAll(
      main,
      'sns_list_topics',
      {},
      (p) => p.Topics || [],
      (p) => p.NextToken,
      'nextToken',
    )
    assert.ok(topicsBefore.some((t) => t.TopicArn === topicArn), 'created topic missing from list')

    const publish = await main.call('sns_publish', { topicArn, message: `hello-${ts}`, subject: 'qa' })
    assert.equal(publish.isError, false, publish.text)
    assert.match(
      publish.parsed.MessageId,
      /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/,
      `unexpected MessageId: ${publish.parsed.MessageId}`,
    )

    const sub = await main.call('sns_subscribe', {
      topicArn,
      protocol: 'http',
      endpoint,
      returnSubscriptionArn: true,
    })
    assert.equal(sub.isError, false, sub.text)
    subscriptionArn = sub.parsed.SubscriptionArn
    assert.ok(subscriptionArn.startsWith(`${topicArn}:`), `unexpected SubscriptionArn: ${subscriptionArn}`)

    const byTopic = await main.call('sns_list_subscriptions_by_topic', { topicArn })
    assert.equal(byTopic.isError, false, byTopic.text)
    const entry = byTopic.parsed.Subscriptions.find((s) => s.SubscriptionArn === subscriptionArn)
    assert.ok(entry, `subscription missing from list: ${byTopic.text}`)
    assert.equal(entry.Endpoint, endpoint)
    assert.equal(entry.Protocol, 'http')
    assert.equal(entry.TopicArn, topicArn)

    const unsub = await main.call('sns_unsubscribe', { subscriptionArn })
    assert.equal(unsub.isError, false, unsub.text)
    subscriptionArn = null

    const del = await main.call('sns_delete_topic', { topicArn })
    assert.equal(del.isError, false, del.text)
    topicArn = null
    const topicsAfter = await collectAll(
      main,
      'sns_list_topics',
      {},
      (p) => p.Topics || [],
      (p) => p.NextToken,
      'nextToken',
    )
    assert.equal(topicsAfter.some((t) => t.TopicArn.includes(name)), false, 'topic still listed after delete')
  } finally {
    if (subscriptionArn) await main.call('sns_unsubscribe', { subscriptionArn }).catch(() => {})
    if (topicArn) await main.call('sns_delete_topic', { topicArn }).catch(() => {})
  }
})

test('SSM parameter lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const base = `/${PREFIX}${ts}-ssm`
  const paramName = `${base}/param`
  const value = `val-${ts}`
  let created = false
  try {
    const put = await main.call('ssm_put_parameter', { name: paramName, value, type: 'String', overwrite: true })
    assert.equal(put.isError, false, put.text)
    assert.equal(put.parsed.Version, 1)
    created = true

    const get = await main.call('ssm_get_parameter', { parameterName: paramName })
    assert.equal(get.isError, false, get.text)
    assert.equal(get.parsed.Parameter.Name, paramName)
    assert.equal(get.parsed.Parameter.Value, value)
    assert.equal(get.parsed.Parameter.Type, 'String')
    assert.equal(get.parsed.Parameter.Version, 1)

    const history = await main.call('ssm_get_parameter_history', { parameterName: paramName })
    assert.equal(history.isError, false, history.text)
    assert.equal(history.parsed.Parameters.length, 1)
    assert.equal(history.parsed.Parameters[0].Name, paramName)
    assert.equal(history.parsed.Parameters[0].Value, value)
    assert.equal(history.parsed.Parameters[0].Version, 1)

    const byPath = await main.call('ssm_get_parameters_by_path', { path: base, recursive: true })
    assert.equal(byPath.isError, false, byPath.text)
    assert.ok(
      byPath.parsed.Parameters.some((p) => p.Name === paramName && p.Value === value),
      `parameter missing from get_parameters_by_path: ${byPath.text}`,
    )

    const del = await main.call('ssm_delete_parameter', { parameterName: paramName })
    assert.equal(del.isError, false, del.text)
    created = false

    const after = await main.call('ssm_get_parameter', { parameterName: paramName })
    assert.equal(after.isError, true, 'deleted parameter still readable')
  } finally {
    if (created) await main.call('ssm_delete_parameter', { parameterName: paramName }).catch(() => {})
  }
})

test('DynamoDB table/item lifecycle through MCP tools', { timeout: 20000 }, async () => {
  const ts = Date.now()
  const tableName = `${PREFIX}${ts}-ddb`
  const pk = `item-${ts}`
  const item = { pk, count: '42', active: true }
  let created = false
  try {
    const create = await main.call('dynamodb_create_table', {
      tableName,
      attributeDefinitions: [{ AttributeName: 'pk', AttributeType: 'S' }],
      keySchema: [{ AttributeName: 'pk', KeyType: 'HASH' }],
      billingMode: 'PAY_PER_REQUEST',
    })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.table.TableName, tableName)
    assert.deepEqual(create.parsed.table.KeySchema, [{ AttributeName: 'pk', KeyType: 'HASH' }])
    created = true

    const tables = await collectAll(
      main,
      'dynamodb_list_tables',
      {},
      (p) => p.tableNames || [],
      (p) => p.LastEvaluatedTableName,
      'exclusiveStartTableName',
    )
    assert.ok(tables.includes(tableName), 'created table missing from list')

    const put = await main.call('dynamodb_put_item', {
      tableName,
      item: { pk, count: 42, active: true },
    })
    assert.equal(put.isError, false, put.text)
    assert.deepEqual(put.parsed, { tableName })

    const get = await main.call('dynamodb_get_item', { tableName, key: { pk } })
    assert.equal(get.isError, false, get.text)
    assert.deepEqual(get.parsed, { tableName, item })

    const scan = await main.call('dynamodb_scan_table', { tableName })
    assert.equal(scan.isError, false, scan.text)
    assert.equal(scan.parsed.tableName, tableName)
    assert.equal(scan.parsed.count, 1)
    assert.equal(scan.parsed.scannedCount, 1)
    assert.deepEqual(scan.parsed.items, [item])

    const query = await main.call('dynamodb_query_table', {
      tableName,
      keyConditionExpression: 'pk = :pk',
      expressionAttributeValues: { ':pk': pk },
    })
    assert.equal(query.isError, false, query.text)
    assert.equal(query.parsed.tableName, tableName)
    assert.equal(query.parsed.count, 1)
    assert.deepEqual(query.parsed.items, [item])

    const delItem = await main.call('dynamodb_delete_item', { tableName, key: { pk } })
    assert.equal(delItem.isError, false, delItem.text)
    assert.deepEqual(delItem.parsed, { deleted: true, tableName })

    const scanAfter = await main.call('dynamodb_scan_table', { tableName })
    assert.equal(scanAfter.isError, false, scanAfter.text)
    assert.equal(scanAfter.parsed.count, 0)
    assert.deepEqual(scanAfter.parsed.items, [])

    const delTable = await main.call('dynamodb_delete_table', { tableName })
    assert.equal(delTable.isError, false, delTable.text)
    created = false
    const tablesAfter = await waitFor(
      () =>
        collectAll(
          main,
          'dynamodb_list_tables',
          {},
          (p) => p.tableNames || [],
          (p) => p.LastEvaluatedTableName,
          'exclusiveStartTableName',
        ),
      (list) => !list.includes(tableName),
      5000,
    )
    assert.equal(tablesAfter.includes(tableName), false, 'table still listed after delete')
  } finally {
    if (created) await main.call('dynamodb_delete_table', { tableName }).catch(() => {})
  }
})

test('API Gateway V2 HTTP API lifecycle and V1/V2 listing split', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const name = `${PREFIX}${ts}-http`
  let apiId = null
  try {
    const create = await main.call('apigateway_create_api', { name, protocolType: 'HTTP' })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.Name, name)
    assert.equal(create.parsed.ProtocolType, 'HTTP')
    assert.match(create.parsed.ApiId, /^[a-z0-9]+$/)
    apiId = create.parsed.ApiId

    const get = await main.call('apigateway_get_api', { apiId })
    assert.equal(get.isError, false, get.text)
    assert.equal(get.parsed.ApiId, apiId)
    assert.equal(get.parsed.Name, name)

    const v2 = await main.call('apigateway_get_apis', { maxResults: 100 })
    assert.equal(v2.isError, false, v2.text)
    assert.ok(v2.parsed.Items.some((i) => i.ApiId === apiId && i.Name === name), 'v2 API missing from get_apis')

    const v1 = await main.call('apigateway_get_rest_apis', { limit: 500 })
    assert.equal(v1.isError, false, v1.text)
    assert.equal(v1.parsed.Items.some((i) => i.Name === name), false, 'v2 API leaked into get_rest_apis')

    const del = await main.call('apigateway_delete_api', { apiId })
    assert.equal(del.isError, false, del.text)
    apiId = null
    const v2After = await waitFor(
      async () => (await main.call('apigateway_get_apis', { maxResults: 100 })).parsed.Items,
      (items) => !items.some((i) => i.Name === name),
      5000,
    )
    assert.equal(v2After.some((i) => i.Name === name), false, 'v2 API still listed after delete')
  } finally {
    if (apiId) await main.call('apigateway_delete_api', { apiId }).catch(() => {})
  }
})

test('API Gateway V1 REST API lifecycle and V1/V2 listing split', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const name = `${PREFIX}${ts}-rest`
  let restApiId = null
  try {
    const create = await main.call('apigateway_create_rest_api', { name })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.Name, name)
    assert.match(create.parsed.Id, /^[a-z0-9]+$/)
    restApiId = create.parsed.Id

    const get = await main.call('apigateway_get_rest_api', { restApiId })
    assert.equal(get.isError, false, get.text)
    assert.equal(get.parsed.Id, restApiId)
    assert.equal(get.parsed.Name, name)

    const v1 = await main.call('apigateway_get_rest_apis', { limit: 500 })
    assert.equal(v1.isError, false, v1.text)
    assert.ok(v1.parsed.Items.some((i) => i.Id === restApiId && i.Name === name), 'REST API missing from list')

    const v2 = await main.call('apigateway_get_apis', { maxResults: 100 })
    assert.equal(v2.isError, false, v2.text)
    assert.equal(v2.parsed.Items.some((i) => i.Name === name), false, 'REST API leaked into get_apis')

    const del = await main.call('apigateway_delete_rest_api', { restApiId })
    assert.equal(del.isError, false, del.text)
    restApiId = null
    const v1After = await waitFor(
      async () => (await main.call('apigateway_get_rest_apis', { limit: 500 })).parsed.Items,
      (items) => !items.some((i) => i.Name === name),
      5000,
    )
    assert.equal(v1After.some((i) => i.Name === name), false, 'REST API still listed after delete')
  } finally {
    if (restApiId) await main.call('apigateway_delete_rest_api', { restApiId }).catch(() => {})
  }
})

test('CloudFormation stack lifecycle through MCP tools', { timeout: 20000 }, async () => {
  const ts = Date.now()
  const stackName = `${PREFIX}${ts}-cfn`
  const templateBody = JSON.stringify({
    Resources: { Wait: { Type: 'AWS::CloudFormation::WaitConditionHandle' } },
  })
  let created = false
  try {
    const create = await main.call('cloudformation_create_stack', { stackName, templateBody })
    assert.equal(create.isError, false, create.text)
    assert.match(
      create.parsed.StackId,
      new RegExp(`:stack/${stackName}/[0-9a-f-]+$`),
      `unexpected StackId: ${create.parsed.StackId}`,
    )
    const stackId = create.parsed.StackId
    created = true

    const describe = await main.call('cloudformation_describe_stacks', { stackName })
    assert.equal(describe.isError, false, describe.text)
    const stack = describe.parsed.Stacks.find((s) => s.StackName === stackName)
    assert.ok(stack, `stack missing from describe_stacks: ${describe.text}`)
    assert.equal(stack.StackId, stackId)

    const list = await main.call('cloudformation_list_stacks', {})
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.StackSummaries.some((s) => s.StackName === stackName), 'stack missing from list')

    const del = await main.call('cloudformation_delete_stack', { stackName })
    assert.equal(del.isError, false, del.text)
    created = false
    const summariesAfter = await waitFor(
      async () => {
        const r = await main.call('cloudformation_list_stacks', {})
        assert.equal(r.isError, false, r.text)
        return r.parsed.StackSummaries
      },
      (summaries) => {
        const remaining = summaries.find((s) => s.StackName === stackName)
        return !remaining || remaining.StackStatus === 'DELETE_COMPLETE'
      },
      5000,
    )
    const activeAfter = summariesAfter.filter(
      (s) => s.StackName === stackName && s.StackStatus !== 'DELETE_COMPLETE',
    )
    assert.deepEqual(activeAfter, [], 'stack still active after delete')
  } finally {
    if (created) await main.call('cloudformation_delete_stack', { stackName }).catch(() => {})
  }
})

test('ECS cluster lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const clusterName = `${PREFIX}${ts}-ecs`
  let created = false
  try {
    const create = await main.call('ecs_create_cluster', { clusterName })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.Cluster.ClusterName, clusterName)
    assert.equal(create.parsed.Cluster.Status, 'ACTIVE')
    const clusterArn = create.parsed.Cluster.ClusterArn
    assert.match(clusterArn, new RegExp(`:cluster/${clusterName}$`))
    created = true

    const describe = await main.call('ecs_describe_cluster', { clusterName })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.Clusters[0].ClusterName, clusterName)
    assert.equal(describe.parsed.Clusters[0].Status, 'ACTIVE')

    const list = await main.call('ecs_list_clusters', { maxResults: 100 })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.ClusterArns.includes(clusterArn), 'cluster missing from list')

    const del = await main.call('ecs_delete_cluster', { clusterName })
    assert.equal(del.isError, false, del.text)
    assert.equal(del.parsed.Cluster.Status, 'INACTIVE')
    created = false
    const arnsAfter = await waitFor(
      async () => {
        const r = await main.call('ecs_list_clusters', { maxResults: 100 })
        assert.equal(r.isError, false, r.text)
        return r.parsed.ClusterArns
      },
      (arns) => !arns.includes(clusterArn),
      5000,
    )
    assert.equal(arnsAfter.includes(clusterArn), false, 'cluster still listed after delete')
  } finally {
    if (created) await main.call('ecs_delete_cluster', { clusterName }).catch(() => {})
  }
})

test('RDS DB instance lifecycle through MCP tools', { timeout: 20000 }, async () => {
  const ts = Date.now()
  const dbInstanceIdentifier = `${PREFIX}${ts}-rds`
  let created = false
  try {
    const create = await main.call('rds_create_db_instance', {
      dbInstanceIdentifier,
      dbInstanceClass: 'db.t3.micro',
      engine: 'postgres',
    })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.DBInstance.DBInstanceIdentifier, dbInstanceIdentifier)
    assert.equal(create.parsed.DBInstance.DBInstanceClass, 'db.t3.micro')
    assert.equal(create.parsed.DBInstance.Engine, 'postgres')
    created = true

    const describe = await main.call('rds_describe_db_instances', { dbInstanceIdentifier })
    assert.equal(describe.isError, false, describe.text)
    const instance = describe.parsed.DBInstances.find((i) => i.DBInstanceIdentifier === dbInstanceIdentifier)
    assert.ok(instance, `instance missing from describe: ${describe.text}`)
    assert.equal(instance.DBInstanceClass, 'db.t3.micro')
    assert.equal(instance.Engine, 'postgres')

    const list = await main.call('rds_describe_db_instances', {})
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.DBInstances.some((i) => i.DBInstanceIdentifier === dbInstanceIdentifier))

    const del = await main.call('rds_delete_db_instance', { dbInstanceIdentifier, skipFinalSnapshot: true })
    assert.equal(del.isError, false, del.text)
    assert.equal(del.parsed.DBInstance.DBInstanceIdentifier, dbInstanceIdentifier)
    created = false
    const after = await waitFor(
      async () => {
        const r = await main.call('rds_describe_db_instances', {})
        assert.equal(r.isError, false, r.text)
        return r.parsed.DBInstances
      },
      (instances) => !instances.some((i) => i.DBInstanceIdentifier === dbInstanceIdentifier),
      10000,
    )
    assert.equal(
      after.some((i) => i.DBInstanceIdentifier === dbInstanceIdentifier),
      false,
      'RDS instance still listed after delete',
    )
  } finally {
    if (created) {
      await main
        .call('rds_delete_db_instance', { dbInstanceIdentifier, skipFinalSnapshot: true })
        .catch(() => {})
    }
    await main
      .call('cloudwatchlogs_delete_log_group', { logGroupName: `/aws/rds/instance/${dbInstanceIdentifier}/error` })
      .catch(() => {})
  }
})

test('SQS queue/message lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const queueName = `${PREFIX}${ts}-sqs`
  const body = `b31-body-${ts}`
  const bodyMd5 = createHash('md5').update(body).digest('hex')
  let queueUrl = null
  try {
    const create = await main.call('sqs_create_queue', { queueName })
    assert.equal(create.isError, false, create.text)
    queueUrl = create.parsed.QueueUrl
    assert.ok(queueUrl.endsWith(`/000000000000/${queueName}`), `unexpected QueueUrl: ${queueUrl}`)
    assert.deepEqual(create.structured, create.parsed)

    const url = await main.call('sqs_get_queue_url', { queueName })
    assert.equal(url.isError, false, url.text)
    assert.equal(url.parsed.QueueUrl, queueUrl)

    const attrs = await main.call('sqs_get_queue_attributes', { queueUrl })
    assert.equal(attrs.isError, false, attrs.text)
    assert.equal(attrs.parsed.Attributes.ApproximateNumberOfMessages, '0')

    const setAttrs = await main.call('sqs_set_queue_attributes', {
      queueUrl,
      attributes: { VisibilityTimeout: '30' },
    })
    assert.equal(setAttrs.isError, false, setAttrs.text)

    const send = await main.call('sqs_send_message', { queueUrl, messageBody: body })
    assert.equal(send.isError, false, send.text)
    assert.equal(send.parsed.MD5OfMessageBody, bodyMd5)
    assert.match(send.parsed.MessageId, /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)

    const receive = await main.call('sqs_receive_message', { queueUrl, maxNumberOfMessages: 1 })
    assert.equal(receive.isError, false, receive.text)
    assert.equal(receive.parsed.Messages.length, 1)
    assert.equal(receive.parsed.Messages[0].Body, body)
    assert.equal(receive.parsed.Messages[0].MD5OfBody, bodyMd5)
    assert.equal(receive.parsed.Messages[0].MessageId, send.parsed.MessageId)

    const delMsg = await main.call('sqs_delete_message', {
      queueUrl,
      receiptHandle: receive.parsed.Messages[0].ReceiptHandle,
    })
    assert.equal(delMsg.isError, false, delMsg.text)

    const purge = await main.call('sqs_purge_queue', { queueUrl })
    assert.equal(purge.isError, false, purge.text)

    const listed = await main.call('sqs_list_queues', { maxResults: 100 })
    assert.equal(listed.isError, false, listed.text)
    assert.ok(listed.parsed.QueueUrls.includes(queueUrl), 'queue missing from list')

    const del = await main.call('sqs_delete_queue', { queueUrl })
    assert.equal(del.isError, false, del.text)
    queueUrl = null

    const listAfter = await main.call('sqs_list_queues', { maxResults: 100 })
    assert.equal(listAfter.isError, false, listAfter.text)
    assert.equal(listAfter.parsed.QueueUrls.includes(create.parsed.QueueUrl), false, 'queue still listed')

    const gone = await main.call('sqs_get_queue_url', { queueName })
    assert.equal(gone.isError, true, 'deleted queue URL still resolvable')
  } finally {
    if (queueUrl) await main.call('sqs_delete_queue', { queueUrl }).catch(() => {})
  }
})

test('Secrets Manager secret lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const name = `${PREFIX}${ts}-sec`
  const value = `val-${ts}`
  const nextValue = `val2-${ts}`
  let created = false
  try {
    const create = await main.call('secretsmanager_create_secret', { name, secretString: value })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.Name, name)
    assert.match(create.parsed.ARN, new RegExp(`^arn:aws:secretsmanager:us-east-1:[0-9]{12}:secret:${name}-[A-Za-z0-9]{6}$`))
    created = true

    const describe = await main.call('secretsmanager_describe_secret', { secretId: name })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.Name, name)

    const get = await main.call('secretsmanager_get_secret_value', { secretId: name })
    assert.equal(get.isError, false, get.text)
    assert.equal(get.parsed.SecretString, value)

    const put = await main.call('secretsmanager_put_secret_value', { secretId: name, secretString: nextValue })
    assert.equal(put.isError, false, put.text)
    assert.equal(typeof put.parsed.VersionId, 'string')

    const get2 = await main.call('secretsmanager_get_secret_value', { secretId: name })
    assert.equal(get2.isError, false, get2.text)
    assert.equal(get2.parsed.SecretString, nextValue)

    const update = await main.call('secretsmanager_update_secret', { secretId: name, description: 'b31-desc' })
    assert.equal(update.isError, false, update.text)
    assert.equal(update.parsed.Name, name)

    const list = await main.call('secretsmanager_list_secrets', {
      filters: [{ Key: 'name', Values: [name] }],
      maxResults: 100,
    })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.SecretList.some((s) => s.Name === name), `secret missing from list: ${list.text}`)

    const del = await main.call('secretsmanager_delete_secret', { secretId: name, forceDeleteWithoutRecovery: true })
    assert.equal(del.isError, false, del.text)
    assert.equal(del.parsed.Name, name)
    created = false

    const listAfter = await main.call('secretsmanager_list_secrets', {
      filters: [{ Key: 'name', Values: [name] }],
      maxResults: 100,
    })
    assert.equal(listAfter.isError, false, listAfter.text)
    assert.equal(listAfter.parsed.SecretList.some((s) => s.Name === name), false, 'secret still listed')
  } finally {
    if (created) {
      await main
        .call('secretsmanager_delete_secret', { secretId: name, forceDeleteWithoutRecovery: true })
        .catch(() => {})
    }
  }
})

test('CloudWatch Logs group/stream/events lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const logGroupName = `/aws/${PREFIX}${ts}-lg`
  const logStreamName = `stream-${ts}`
  const filterName = `filter-${ts}`
  const message = `b31-log-${ts}`
  let created = false
  try {
    const create = await main.call('cloudwatchlogs_create_log_group', { logGroupName })
    assert.equal(create.isError, false, create.text)
    created = true

    const describe = await main.call('cloudwatchlogs_describe_log_groups', {
      logGroupNamePrefix: logGroupName,
      limit: 10,
    })
    assert.equal(describe.isError, false, describe.text)
    const group = describe.parsed.LogGroups.find((g) => g.LogGroupName === logGroupName)
    assert.ok(group, `log group missing from describe: ${describe.text}`)

    const retention = await main.call('cloudwatchlogs_put_retention_policy', {
      logGroupName,
      retentionInDays: 7,
    })
    assert.equal(retention.isError, false, retention.text)

    const stream = await main.call('cloudwatchlogs_create_log_stream', { logGroupName, logStreamName })
    assert.equal(stream.isError, false, stream.text)

    const streams = await main.call('cloudwatchlogs_describe_log_streams', { logGroupName })
    assert.equal(streams.isError, false, streams.text)
    assert.ok(
      streams.parsed.LogStreams.some((s) => s.LogStreamName === logStreamName),
      `log stream missing from describe: ${streams.text}`,
    )

    const put = await main.call('cloudwatchlogs_put_log_events', {
      logGroupName,
      logStreamName,
      logEvents: [{ timestamp: ts, message }],
    })
    assert.equal(put.isError, false, put.text)

    const events = await waitFor(
      async () => (await main.call('cloudwatchlogs_get_log_events', { logGroupName, logStreamName })).parsed?.Events || [],
      (evts) => evts.some((e) => e.Message === message),
      3000,
    )
    assert.ok(events.some((e) => e.Message === message), 'written log event missing from get_log_events')

    const filter = await main.call('cloudwatchlogs_put_metric_filter', {
      logGroupName,
      filterName,
      filterPattern: 'ERROR',
      metricTransformations: [{ metricName: 'm', metricNamespace: 'ns', metricValue: '1' }],
    })
    assert.equal(filter.isError, false, filter.text)

    const filters = await main.call('cloudwatchlogs_describe_metric_filters', { logGroupName })
    assert.equal(filters.isError, false, filters.text)
    assert.ok(
      filters.parsed.MetricFilters.some((f) => f.FilterName === filterName),
      `metric filter missing from describe: ${filters.text}`,
    )

    const del = await main.call('cloudwatchlogs_delete_log_group', { logGroupName })
    assert.equal(del.isError, false, del.text)
    created = false

    const after = await main.call('cloudwatchlogs_describe_log_groups', { logGroupNamePrefix: logGroupName })
    assert.equal(after.isError, false, after.text)
    assert.equal(
      after.parsed.LogGroups.some((g) => g.LogGroupName === logGroupName),
      false,
      'log group still listed after delete',
    )
  } finally {
    if (created) await main.call('cloudwatchlogs_delete_log_group', { logGroupName }).catch(() => {})
  }
})

test('IAM user lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const userName = `${PREFIX}${ts}-u`
  let created = false
  try {
    const create = await main.call('iam_create_user', { userName })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.User.UserName, userName)
    assert.ok(create.parsed.User.Arn.endsWith(`:user/${userName}`), `unexpected Arn: ${create.parsed.User.Arn}`)
    created = true

    const get = await main.call('iam_get_user', { userName })
    assert.equal(get.isError, false, get.text)
    assert.equal(get.parsed.User.UserName, userName)

    const users = await collectAll(
      main,
      'iam_list_users',
      { maxItems: 100 },
      (p) => p.Users || [],
      (p) => p.Marker,
      'marker',
    )
    assert.ok(users.some((u) => u.UserName === userName), 'created user missing from list')

    const del = await main.call('iam_delete_user', { userName })
    assert.equal(del.isError, false, del.text)
    created = false

    const gone = await main.call('iam_get_user', { userName })
    assert.equal(gone.isError, true, 'deleted user still readable')
  } finally {
    if (created) await main.call('iam_delete_user', { userName }).catch(() => {})
  }
})

test('VPC lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const cidrBlock = '10.231.0.0/16'
  let vpcId = null
  try {
    const create = await main.call('vpc_vpc_create_vpc', { cidrBlock })
    assert.equal(create.isError, false, create.text)
    assert.match(create.parsed.Vpc.VpcId, /^vpc-[0-9a-f]+$/)
    assert.match(create.parsed.Vpc.CidrBlock, /^10\.231\.\d+\.\d+\/\d+$/)
    vpcId = create.parsed.Vpc.VpcId

    const describe = await main.call('vpc_vpc_describe_vpcs', { vpcIds: [vpcId], maxResults: 5 })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.Vpcs.length, 1)
    assert.equal(describe.parsed.Vpcs[0].VpcId, vpcId)
    assert.equal(describe.parsed.Vpcs[0].CidrBlock, create.parsed.Vpc.CidrBlock)

    const del = await main.call('vpc_vpc_delete_vpc', { vpcId })
    assert.equal(del.isError, false, del.text)
    vpcId = null

    const after = await main.call('vpc_vpc_describe_vpcs', { vpcIds: [create.parsed.Vpc.VpcId] })
    const remaining = after.isError ? [] : after.parsed.Vpcs
    assert.equal(remaining.some((v) => v.VpcId === create.parsed.Vpc.VpcId), false, 'VPC still listed')
  } finally {
    if (vpcId) await main.call('vpc_vpc_delete_vpc', { vpcId }).catch(() => {})
  }
})

test('EC2 key pair and security group lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const keyName = `${PREFIX}${ts}-key`
  const groupName = `${PREFIX}${ts}-sg`
  let keyCreated = false
  let groupId = null
  try {
    const key = await main.call('ec2_create_key_pair', { keyName })
    assert.equal(key.isError, false, key.text)
    assert.equal(key.parsed.KeyName, keyName)
    assert.match(key.parsed.KeyPairId, /^key-[0-9a-f]+$/)
    assert.ok(key.parsed.KeyMaterial.startsWith('-----BEGIN RSA PRIVATE KEY-----'))
    keyCreated = true

    const keys = await main.call('ec2_describe_key_pairs', { keyNames: [keyName] })
    assert.equal(keys.isError, false, keys.text)
    assert.equal(keys.parsed.KeyPairs.length, 1)
    assert.equal(keys.parsed.KeyPairs[0].KeyName, keyName)

    const sg = await main.call('ec2_create_security_group', { groupName, description: 'b31 test sg' })
    assert.equal(sg.isError, false, sg.text)
    assert.match(sg.parsed.GroupId, /^sg-[0-9a-f]+$/)
    groupId = sg.parsed.GroupId

    const sgs = await main.call('ec2_describe_security_groups', { groupIds: [groupId], maxResults: 100 })
    assert.equal(sgs.isError, false, sgs.text)
    assert.equal(sgs.parsed.SecurityGroups.length, 1)
    assert.equal(sgs.parsed.SecurityGroups[0].GroupName, groupName)
    assert.equal(sgs.parsed.SecurityGroups[0].GroupId, groupId)

    const delKey = await main.call('ec2_delete_key_pair', { keyName })
    assert.equal(delKey.isError, false, delKey.text)
    assert.equal(delKey.parsed.Return, true)
    keyCreated = false

    const delSg = await main.call('ec2_delete_security_group', { groupId })
    assert.equal(delSg.isError, false, delSg.text)
    assert.equal(delSg.parsed.Return, true)
    groupId = null

    const keysAfter = await main.call('ec2_describe_key_pairs', {})
    assert.equal(keysAfter.isError, false, keysAfter.text)
    assert.equal(keysAfter.parsed.KeyPairs.some((k) => k.KeyName === keyName), false, 'key pair still listed')
  } finally {
    if (keyCreated) await main.call('ec2_delete_key_pair', { keyName }).catch(() => {})
    if (groupId) await main.call('ec2_delete_security_group', { groupId }).catch(() => {})
  }
})

test('CloudWatch metrics/alarm lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const namespace = `b31-${ts}`
  const alarmName = `${PREFIX}${ts}-alarm`
  let alarmCreated = false
  try {
    const put = await main.call('cloudwatch_put_metric_data', {
      namespace,
      metricData: [{ MetricName: 'm1', Value: 1, Unit: 'Count' }],
    })
    assert.equal(put.isError, false, put.text)

    const metrics = await main.call('cloudwatch_list_metrics', { namespace })
    assert.equal(metrics.isError, false, metrics.text)
    assert.ok(metrics.parsed.Metrics.some((m) => m.MetricName === 'm1'), 'metric missing from list')

    const alarm = await main.call('cloudwatch_put_metric_alarm', {
      alarmName,
      namespace,
      metricName: 'm1',
      evaluationPeriods: 1,
      comparisonOperator: 'GreaterThanThreshold',
      threshold: 5,
      period: 60,
      statistic: 'Sum',
    })
    assert.equal(alarm.isError, false, alarm.text)
    alarmCreated = true

    const describe = await main.call('cloudwatch_describe_alarms', { alarmNames: [alarmName], maxRecords: 100 })
    assert.equal(describe.isError, false, describe.text)
    const found = describe.parsed.MetricAlarms.find((a) => a.AlarmName === alarmName)
    assert.ok(found, `alarm missing from describe: ${describe.text}`)
    assert.equal(found.Namespace, namespace)

    const setState = await main.call('cloudwatch_set_alarm_state', {
      alarmName,
      stateValue: 'ALARM',
      stateReason: 'b31 manual',
    })
    assert.equal(setState.isError, false, setState.text)

    const del = await main.call('cloudwatch_delete_alarms', { alarmNames: [alarmName] })
    assert.equal(del.isError, false, del.text)
    alarmCreated = false

    const after = await main.call('cloudwatch_describe_alarms', { alarmNames: [alarmName], maxRecords: 100 })
    assert.equal(after.isError, false, after.text)
    assert.equal(after.parsed.MetricAlarms.some((a) => a.AlarmName === alarmName), false, 'alarm still listed')
  } finally {
    if (alarmCreated) await main.call('cloudwatch_delete_alarms', { alarmNames: [alarmName] }).catch(() => {})
  }
})

test('Step Functions state machine lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const name = `${PREFIX}${ts}-sm`
  const definition = JSON.stringify({ StartAt: 'Pass', States: { Pass: { Type: 'Pass', End: true } } })
  const roleArn = 'arn:aws:iam::000000000000:role/b31'
  let arn = null
  try {
    const create = await main.call('stepfunctions_create_state_machine', { name, definition, roleArn })
    assert.equal(create.isError, false, create.text)
    assert.ok(create.parsed.StateMachineArn.endsWith(`:stateMachine:${name}`), `unexpected arn: ${create.parsed.StateMachineArn}`)
    arn = create.parsed.StateMachineArn

    const describe = await main.call('stepfunctions_describe_state_machine', { stateMachineArn: arn })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.Name, name)
    assert.equal(describe.parsed.StateMachineArn, arn)

    const list = await main.call('stepfunctions_list_state_machines', { maxResults: 100 })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.StateMachines.some((s) => s.StateMachineArn === arn), 'state machine missing from list')

    const start = await main.call('stepfunctions_start_execution', { stateMachineArn: arn, input: '{}' })
    assert.equal(start.isError, false, start.text)
    const executionArn = start.parsed.ExecutionArn
    assert.ok(executionArn.startsWith(`${arn.replace(':stateMachine:', ':execution:')}:`), `unexpected executionArn: ${executionArn}`)

    const exec = await waitFor(
      async () => (await main.call('stepfunctions_describe_execution', { executionArn })).parsed,
      (p) => p && p.Status === 'SUCCEEDED',
      3000,
    )
    assert.equal(exec.Status, 'SUCCEEDED', `execution did not succeed: ${JSON.stringify(exec)}`)

    const history = await main.call('stepfunctions_get_execution_history', { executionArn })
    assert.equal(history.isError, false, history.text)
    assert.ok(Array.isArray(history.parsed.Events) && history.parsed.Events.length > 0, 'empty history')

    const executions = await main.call('stepfunctions_list_executions', { stateMachineArn: arn })
    assert.equal(executions.isError, false, executions.text)
    assert.ok(executions.parsed.Executions.some((e) => e.ExecutionArn === executionArn), 'execution missing')

    const del = await main.call('stepfunctions_delete_state_machine', { stateMachineArn: arn })
    assert.equal(del.isError, false, del.text)
    arn = null

    const listAfter = await main.call('stepfunctions_list_state_machines', { maxResults: 100 })
    assert.equal(listAfter.isError, false, listAfter.text)
    assert.equal(listAfter.parsed.StateMachines.some((s) => s.StateMachineArn === create.parsed.StateMachineArn), false, 'state machine still listed')
  } finally {
    if (arn) await main.call('stepfunctions_delete_state_machine', { stateMachineArn: arn }).catch(() => {})
  }
})

test('CloudFront origin access control lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const name = `${PREFIX}${ts}-oac`
  let id = null
  try {
    const create = await main.call('cloudfront_create_origin_access_control', {
      originAccessControlConfig: {
        Name: name,
        SigningProtocol: 'sigv4',
        SigningBehavior: 'always',
        OriginAccessControlOriginType: 's3',
      },
    })
    assert.equal(create.isError, false, create.text)

    const list = await main.call('cloudfront_list_origin_access_controls', { maxItems: 100 })
    assert.equal(list.isError, false, list.text)
    const item = (list.parsed.OriginAccessControlList?.Items || []).find((i) => i.Name === name)
    assert.ok(item, `OAC missing from list: ${list.text}`)
    assert.equal(item.SigningProtocol, 'sigv4')
    assert.equal(item.SigningBehavior, 'always')
    assert.equal(item.OriginAccessControlOriginType, 's3')
    id = item.Id

    const del = await main.call('cloudfront_delete_origin_access_control', { originAccessControlId: id })
    assert.equal(del.isError, false, del.text)
    assert.equal(del.parsed.deleted, true)
    assert.equal(del.parsed.originAccessControlId, id)
    id = null

    const after = await main.call('cloudfront_list_origin_access_controls', { maxItems: 100 })
    assert.equal(after.isError, false, after.text)
    assert.equal(after.parsed.OriginAccessControlList.Items.some((i) => i.Name === name), false, 'OAC still listed')
  } finally {
    if (id) await main.call('cloudfront_delete_origin_access_control', { originAccessControlId: id }).catch(() => {})
  }
})

test('pagination arguments are accepted and invalid token returns MCP error', { timeout: 15000 }, async () => {
  const calls = [
    ['apigateway_get_apis', { maxResults: 10 }, (p) => p.Items],
    ['apigateway_get_rest_apis', { limit: 10 }, (p) => p.Items],
    ['dynamodb_list_tables', { limit: 10 }, (p) => p.tableNames],
    ['dynamodbstreams_dynamodb_streams_list_streams', { limit: 10 }, (p) => p.Streams],
    ['msk_list_clusters_v2', { maxResults: 10 }, (p) => p.ClusterInfoList],
    ['cloudformation_list_stacks', {}, (p) => p.StackSummaries],
    ['rds_describe_db_instances', { maxRecords: 10 }, (p) => p.DBInstances],
    ['ssm_describe_parameters_or_batch_get', { maxResults: 10 }, (p) => p.Parameters],
    ['ecs_list_clusters', { maxResults: 10 }, (p) => p.ClusterArns],
    ['vpc_vpc_describe_vpcs', { maxResults: 5 }, (p) => p.Vpcs],
    ['vpc_vpc_describe_subnets', { maxResults: 5 }, (p) => p.Subnets],
    ['ec2_describe_instances', { maxResults: 10 }, (p) => p.Reservations],
    ['secretsmanager_list_secrets', { maxResults: 10 }, (p) => p.SecretList],
    ['stepfunctions_list_state_machines', { maxResults: 10 }, (p) => p.StateMachines],
    ['cloudwatchlogs_describe_log_groups', { limit: 10 }, (p) => p.LogGroups],
    ['iam_list_users', { maxItems: 10 }, (p) => p.Users],
    ['iam_list_policies_or_get_by_arn', { maxItems: 10 }, (p) => p.Policies],
    ['cloudfront_list_distributions', { maxItems: 10 }, (p) => p.DistributionList?.Items],
    ['cloudwatch_describe_alarms', { maxRecords: 10 }, (p) => p.MetricAlarms],
    ['sqs_list_queues', { maxResults: 10 }, (p) => p.QueueUrls],
  ]
  for (const [name, args, pick] of calls) {
    const res = await main.call(name, args)
    assert.equal(res.isError, false, `${name} rejected pagination args: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} bad paginated response: ${res.text}`)
  }

  const badToken = await main.call('sns_list_topics', { nextToken: 'bogus-token' })
  assert.equal(badToken.isError, true, 'invalid token unexpectedly accepted')
  assert.equal(badToken.text, 'tool "sns_list_topics": InvalidParameter: Invalid parameter: NextToken')

  for (const field of ['nextToken', 'maxResults']) {
    const rejected = await main.call('vpc_vpc_describe_elastic_ips', {
      [field]: field === 'nextToken' ? 'tok' : 5,
    })
    assert.equal(rejected.isError, true, `vpc_vpc_describe_elastic_ips accepted ${field}`)
    assert.equal(
      rejected.text,
      `tool "vpc_vpc_describe_elastic_ips": invalid arguments: json: unknown field "${field}"`,
    )
    assert.equal(rejected.structured, undefined)
  }
})

test('READ_ONLY_MODE=true blocks all covered mutating services with exact error and allows reads', { timeout: 20000 }, async () => {
  for (const [name, args, pick] of READS) {
    const res = await ro.call(name, args)
    assert.equal(res.isError, false, `${name} read failed in read-only mode: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} bad read-only response: ${res.text}`)
  }

  const roName = `${PREFIX}ro-${Date.now()}`
  const denials = [
    ['apigateway_create_api', { name: `${roName}-http`, protocolType: 'HTTP' }],
    ['apigateway_create_rest_api', { name: `${roName}-rest` }],
    [
      'dynamodb_create_table',
      {
        tableName: `${roName}-ddb`,
        attributeDefinitions: [{ AttributeName: 'pk', AttributeType: 'S' }],
        keySchema: [{ AttributeName: 'pk', KeyType: 'HASH' }],
      },
    ],
    ['msk_delete_msk_cluster', { clusterArn: `arn:aws:kafka:us-east-1:000000000000:cluster/${roName}/x` }],
    [
      'cloudformation_create_stack',
      {
        stackName: `${roName}-cfn`,
        templateBody: JSON.stringify({ Resources: { Wait: { Type: 'AWS::CloudFormation::WaitConditionHandle' } } }),
      },
    ],
    [
      'rds_create_db_instance',
      { dbInstanceIdentifier: `${roName}-rds`, dbInstanceClass: 'db.t3.micro', engine: 'postgres' },
    ],
    ['sns_create_topic', { name: `${roName}-sns` }],
    ['ssm_put_parameter', { name: `/${roName}-ssm`, value: 'x', type: 'String' }],
    ['ecs_create_cluster', { clusterName: `${roName}-ecs` }],
    ['vpc_vpc_create_vpc', { cidrBlock: '10.231.0.0/16' }],
    ['vpc_vpc_detach_internet_gateway', { internetGatewayId: 'igw-x', vpcId: 'vpc-x' }],
    ['iam_create_user', { userName: `${roName}-iam` }],
    ['ec2_stop_instance', { instanceId: 'i-x' }],
    ['ec2_run_instance', { imageId: 'ami-x', instanceType: 't3.micro' }],
    ['cloudfront_create_origin_access_control', { originAccessControlConfig: {} }],
    ['sqs_create_queue', { queueName: `${roName}-q` }],
    ['secretsmanager_create_secret', { name: `${roName}-s` }],
    ['cloudwatchlogs_create_log_group', { logGroupName: `/${roName}-lg` }],
    ['cloudwatch_put_metric_alarm', { alarmName: `${roName}-a`, evaluationPeriods: 1 }],
    [
      'stepfunctions_create_state_machine',
      { name: `${roName}-sm`, definition: '{}', roleArn: 'arn:aws:iam::000000000000:role/x' },
    ],
  ]
  for (const [name, args] of denials) {
    const res = await ro.call(name, args)
    assert.equal(res.isError, true, `${name} was not blocked in read-only mode: ${res.text}`)
    assert.equal(
      res.text,
      `tool "${name}": blocked: server is in read-only mode (READ_ONLY_MODE=true)`,
      `${name} wrong read-only message`,
    )
    assert.equal(res.structured, undefined, `${name} returned structured content on denial`)
  }

  for (const [name, args, pick] of READS) {
    const res = await ro.call(name, args)
    assert.equal(res.isError, false, `${name} failed after denials: ${res.text}`)
    let items = pick(res.parsed) || []
    if (name === 'cloudformation_list_stacks') {
      items = items.filter((s) => s.StackStatus !== 'DELETE_COMPLETE')
    }
    assert.equal(
      JSON.stringify(items).includes(PREFIX),
      false,
      `${name} shows test-mcp-b30 resource after blocked writes: ${res.text}`,
    )
  }

  for (const [name, args, pick] of BATCH2_READS) {
    const res = await ro.call(name, args)
    assert.equal(res.isError, false, `${name} failed in read-only mode: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} bad read-only response: ${res.text}`)
    assert.equal(
      JSON.stringify(pick(res.parsed)).includes(PREFIX),
      false,
      `${name} shows test-mcp-b31 resource after blocked writes: ${res.text}`,
    )
  }
})

test('cleanup leaves no test-mcp-b31-* resources', { timeout: 15000 }, async () => {
  await purgeLeftovers(main)
  await assertNoLeftovers(main, 5000)
})
