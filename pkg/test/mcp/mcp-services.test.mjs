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
const TMP_DIR = path.join(tmpdir(), `b32-mcp-smoke-${process.pid}`)
const BIN = path.join(TMP_DIR, 'server')
const PREFIX = 'test-mcp-b32-'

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
  cognito: 34,
  sesv2: 17,
  kinesis: 15,
  lambda: 12,
  kms: 12,
  elasticache: 12,
  ecr: 11,
  opensearch: 10,
  firehose: 11,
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

const BATCH3_SERVICES = ['cognito', 'sesv2', 'kinesis', 'lambda', 'kms', 'elasticache', 'ecr', 'opensearch']

const BATCH3_READ_ONLY_COUNTS = {
  cognito: 13,
  sesv2: 10,
  kinesis: 6,
  lambda: 5,
  kms: 3,
  elasticache: 8,
  ecr: 7,
  opensearch: 5,
}

const BATCH3_DESTRUCTIVE_COUNTS = {
  cognito: 6,
  sesv2: 2,
  kinesis: 1,
  lambda: 2,
  kms: 2,
  elasticache: 2,
  ecr: 2,
  opensearch: 2,
}

const BATCH4_SERVICES = ['firehose']

const BATCH4_READ_ONLY_COUNTS = {
  firehose: 3,
}

const BATCH4_DESTRUCTIVE_COUNTS = {
  firehose: 2,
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

const BATCH3_READS = [
  ['cognito_list_user_pools', { maxResults: 10 }, (p) => p.UserPools],
  ['sesv2_list_email_identities', {}, (p) => p.EmailIdentities],
  ['kinesis_list_streams', {}, (p) => p.StreamNames],
  ['lambda_list_functions', {}, (p) => p.Functions],
  ['kms_list_keys', {}, (p) => p.Keys],
  ['elasticache_describe_cache_clusters', { maxRecords: 20 }, (p) => p.CacheClusters],
  ['ecr_describe_repositories', {}, (p) => p.Repositories],
  ['opensearch_list_domain_names', {}, (p) => p.DomainNames],
]

const BATCH4_READS = [['firehose_list_delivery_streams', {}, (p) => p.DeliveryStreamNames]]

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
  ...BATCH3_READS.map(([name]) => name),
  ...BATCH4_READS.map(([name]) => name),
  'firehose_describe_delivery_stream',
  'firehose_list_tags_for_delivery_stream',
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
  'cognito_create_user_pool',
  'cognito_initiate_auth',
  'cognito_admin_initiate_auth',
  'cognito_respond_to_auth_challenge',
  'sesv2_create_email_identity',
  'sesv2_send_email',
  'kinesis_create_stream',
  'kinesis_put_record',
  'lambda_create_function',
  'lambda_invoke_function',
  'kms_create_key',
  'kms_encrypt',
  'kms_decrypt',
  'elasticache_create_cache_cluster',
  'ecr_create_repository',
  'opensearch_create_domain',
  'firehose_create_delivery_stream',
  'firehose_update_destination',
  'firehose_start_delivery_stream_encryption',
  'firehose_stop_delivery_stream_encryption',
  'firehose_tag_delivery_stream',
  'firehose_put_delivery_stream_record',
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
  'cognito_cognito_delete_group',
  'cognito_delete_user_pool',
  'sesv2_delete_email_identity',
  'sesv2_delete_email_template',
  'kinesis_delete_stream',
  'lambda_delete_function',
  'kms_schedule_key_deletion',
  'kms_delete_alias',
  'elasticache_delete_cache_cluster',
  'ecr_delete_repository',
  'ecr_batch_delete_image',
  'opensearch_delete_domain',
  'opensearch_remove_tags',
  'firehose_delete_delivery_stream',
  'firehose_untag_delivery_stream',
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
        clientInfo: { name: 'qa-b32-smoke', version: '1.0.0' },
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
  const cognitoPools = await collectAll(
    client,
    'cognito_list_user_pools',
    { maxResults: 60 },
    (p) => p.UserPools || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const sesv2Identities = await collectAll(
    client,
    'sesv2_list_email_identities',
    { pageSize: 100 },
    (p) => p.EmailIdentities || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const sesv2Templates = await collectAll(
    client,
    'sesv2_list_email_templates',
    { pageSize: 100 },
    (p) => p.TemplatesMetadata || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const kinesisStreams = await collectAll(
    client,
    'kinesis_list_streams',
    { limit: 100 },
    (p) => p.StreamNames || [],
    () => null,
    'exclusiveStartStreamName',
  )
  const lambdaFunctions = (await client.call('lambda_list_functions', { maxItems: 50 })).parsed?.Functions || []
  const elasticacheClusters =
    (await client.call('elasticache_describe_cache_clusters', { maxRecords: 20 })).parsed?.CacheClusters || []
  const ecrRepositories = await collectAll(
    client,
    'ecr_describe_repositories',
    { maxResults: 100 },
    (p) => p.Repositories || [],
    (p) => p.NextToken,
    'nextToken',
  )
  const opensearchDomains =
    (await client.call('opensearch_list_domain_names', {})).parsed?.DomainNames || []
  const firehoseStreams = await collectAll(
    client,
    'firehose_list_delivery_streams',
    { limit: 100 },
    (p) => p.DeliveryStreamNames || [],
    (p) => {
      const streams = p.DeliveryStreamNames || []
      return p.HasMoreDeliveryStreams === true && streams.length > 0 ? streams[streams.length - 1] : null
    },
    'exclusiveStartDeliveryStreamName',
  )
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
    cognitoPools: cognitoPools.filter((p) => matches(p.Name)).map((p) => p.Id),
    sesv2Identities: sesv2Identities.filter((i) => matches(i.IdentityName)).map((i) => i.IdentityName),
    sesv2Templates: sesv2Templates.filter((t) => matches(t.TemplateName)).map((t) => t.TemplateName),
    kinesisStreams: kinesisStreams.filter(matches),
    lambdaFunctions: lambdaFunctions.filter((f) => matches(f.FunctionName)).map((f) => f.FunctionName),
    elasticacheClusters: elasticacheClusters
      .filter((c) => matches(c.CacheClusterId))
      .map((c) => c.CacheClusterId),
    ecrRepositories: ecrRepositories.filter((r) => matches(r.RepositoryName)).map((r) => r.RepositoryName),
    opensearchDomains: opensearchDomains.filter((d) => matches(d.DomainName)).map((d) => d.DomainName),
    firehoseStreams: firehoseStreams.filter(matches),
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
  for (const userPoolId of l.cognitoPools) await attempt('cognito_delete_user_pool', { userPoolId })
  for (const emailIdentity of l.sesv2Identities) await attempt('sesv2_delete_email_identity', { emailIdentity })
  for (const templateName of l.sesv2Templates) await attempt('sesv2_delete_email_template', { templateName })
  for (const streamName of l.kinesisStreams) await attempt('kinesis_delete_stream', { streamName })
  for (const functionName of l.lambdaFunctions) await attempt('lambda_delete_function', { functionName })
  for (const cacheClusterId of l.elasticacheClusters) {
    await attempt('elasticache_delete_cache_cluster', { cacheClusterId })
  }
  for (const repositoryName of l.ecrRepositories) {
    await attempt('ecr_delete_repository', { repositoryName, force: true })
  }
  for (const domainName of l.opensearchDomains) await attempt('opensearch_delete_domain', { domainName })
  for (const deliveryStreamName of l.firehoseStreams) {
    await attempt('firehose_delete_delivery_stream', { deliveryStreamName, allowForceDelete: true })
  }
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
  assert.deepEqual(nonEmpty, {}, `test-mcp-b32 leftovers: ${JSON.stringify(nonEmpty)}`)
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

  // Self-heal stale test-mcp-b32-* state from a previous interrupted/failed run, then require clean state.
  await purgeLeftovers(main)
  await assertNoLeftovers(main, 5000)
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

test('tools/list: 421 unique tools (123 batch 3 + 11 batch 4) with per-service counts, schemas and annotations', { timeout: 15000 }, async () => {
  const tools = await main.listTools()
  const names = tools.map((t) => t.name)
  assert.equal(tools.length, 421, `expected 421 tools, got ${tools.length}`)
  assert.equal(new Set(names).size, 421, 'tool names not unique')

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
  for (const prefix of BATCH3_SERVICES) {
    const group = tools.filter((t) => t.name.startsWith(`${prefix}_`))
    assert.equal(
      group.filter((t) => t.annotations.readOnlyHint).length,
      BATCH3_READ_ONLY_COUNTS[prefix],
      `${prefix} read-only count`,
    )
    assert.equal(
      group.filter((t) => t.annotations.destructiveHint).length,
      BATCH3_DESTRUCTIVE_COUNTS[prefix],
      `${prefix} destructive count`,
    )
  }
  for (const prefix of BATCH4_SERVICES) {
    const group = tools.filter((t) => t.name.startsWith(`${prefix}_`))
    assert.equal(
      group.filter((t) => t.annotations.readOnlyHint).length,
      BATCH4_READ_ONLY_COUNTS[prefix],
      `${prefix} read-only count`,
    )
    assert.equal(
      group.filter((t) => t.annotations.destructiveHint).length,
      BATCH4_DESTRUCTIVE_COUNTS[prefix],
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

  // Batch 3 naming quirks, schemas and pagination passthrough
  for (const name of [
    'cognito_cognito_list_users',
    'cognito_cognito_update_tags',
    'cognito_cognito_delete_group',
    'cognito_initiate_auth',
    'cognito_admin_initiate_auth',
    'cognito_respond_to_auth_challenge',
    'sesv2_list_dedicated_ip_pools',
    'sesv2_get_custom_verification_email_template',
    'kinesis_describe_stream',
    'kinesis_get_records',
    'kinesis_update_shard_count',
    'lambda_invoke_function',
    'kms_decrypt',
    'elasticache_create_cache_cluster',
    'ecr_describe_repository',
    'ecr_update_tags',
    'opensearch_create_domain',
  ]) {
    assert.ok(byName[name], `missing batch-3 tool ${name}`)
  }
  for (const name of ['cognito_initiate_auth', 'cognito_admin_initiate_auth', 'cognito_respond_to_auth_challenge']) {
    assert.equal(byName[name].annotations.readOnlyHint, false, `${name} readOnlyHint`)
    assert.equal(byName[name].annotations.destructiveHint, false, `${name} destructiveHint`)
  }
  assert.deepEqual(byName.cognito_cognito_list_users.inputSchema.required, ['userPoolId'])
  assert.equal(byName.cognito_cognito_list_users.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.cognito_cognito_list_users.inputSchema.properties.paginationToken.type, 'string')
  assert.equal(byName.cognito_list_user_pools.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.cognito_list_user_pools.inputSchema.properties.nextToken.type, 'string')
  assert.deepEqual(byName.cognito_cognito_delete_group.inputSchema.required.sort(), ['groupName', 'userPoolId'])
  assert.deepEqual(Object.keys(byName.sesv2_list_dedicated_ip_pools.inputSchema.properties), [])
  assert.equal(byName.sesv2_list_email_identities.inputSchema.properties.pageSize.type, 'number')
  assert.equal(byName.sesv2_list_email_identities.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.sesv2_list_email_templates.inputSchema.properties.pageSize.type, 'number')
  assert.equal(byName.sesv2_list_email_templates.inputSchema.properties.nextToken.type, 'string')
  assert.deepEqual(byName.kinesis_get_records.inputSchema.required, ['shardIterator'])
  assert.deepEqual([...byName.kinesis_update_shard_count.inputSchema.required].sort(), [
    'scalingType',
    'streamName',
    'targetShardCount',
  ])
  assert.equal(byName.kinesis_put_record.inputSchema.properties.data.type, 'string')
  assert.equal(byName.kinesis_list_streams.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.kinesis_list_streams.inputSchema.properties.exclusiveStartStreamName.type, 'string')
  assert.equal(byName.kinesis_list_shards.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.kinesis_list_shards.inputSchema.properties.nextToken.type, 'string')
  assert.deepEqual([...byName.lambda_create_function.inputSchema.required].sort(), [
    'code',
    'functionName',
    'handler',
    'role',
    'runtime',
  ])
  assert.equal(byName.lambda_invoke_function.inputSchema.properties.payload.type, 'string')
  assert.equal(byName.lambda_list_functions.inputSchema.properties.marker.type, 'string')
  assert.equal(byName.lambda_list_functions.inputSchema.properties.maxItems.type, 'number')
  assert.equal(byName.lambda_list_event_source_mappings.inputSchema.properties.marker.type, 'string')
  assert.equal(byName.lambda_list_event_source_mappings.inputSchema.properties.maxItems.type, 'number')
  assert.deepEqual(byName.kms_decrypt.inputSchema.required, ['ciphertextBlob'])
  assert.equal(byName.kms_encrypt.inputSchema.properties.plaintext.type, 'string')
  assert.equal(byName.kms_list_keys.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.kms_list_keys.inputSchema.properties.marker.type, 'string')
  assert.equal(byName.elasticache_describe_cache_clusters.inputSchema.properties.maxRecords.type, 'number')
  assert.equal(byName.elasticache_describe_cache_clusters.inputSchema.properties.marker.type, 'string')
  assert.deepEqual(byName.ecr_describe_repository.inputSchema.required, ['repositoryName'])
  assert.equal(byName.ecr_describe_repositories.inputSchema.properties.nextToken.type, 'string')
  assert.equal(byName.ecr_describe_repositories.inputSchema.properties.maxResults.type, 'number')
  assert.equal(byName.ecr_update_tags.inputSchema.properties.tags.type, 'object')
  assert.equal(byName.ecr_update_tags.inputSchema.properties.tags.additionalProperties.type, 'string')
  assert.deepEqual(byName.opensearch_create_domain.inputSchema.required, ['domainName'])

  // Batch 4 (firehose) schemas, required args and pagination passthrough
  for (const name of [
    'firehose_list_delivery_streams',
    'firehose_create_delivery_stream',
    'firehose_describe_delivery_stream',
    'firehose_delete_delivery_stream',
    'firehose_update_destination',
    'firehose_start_delivery_stream_encryption',
    'firehose_stop_delivery_stream_encryption',
    'firehose_list_tags_for_delivery_stream',
    'firehose_tag_delivery_stream',
    'firehose_untag_delivery_stream',
    'firehose_put_delivery_stream_record',
  ]) {
    assert.ok(byName[name], `missing batch-4 tool ${name}`)
  }
  assert.deepEqual(byName.firehose_list_delivery_streams.inputSchema.required ?? [], [])
  assert.equal(byName.firehose_list_delivery_streams.inputSchema.properties.limit.type, 'number')
  assert.equal(byName.firehose_list_delivery_streams.inputSchema.properties.deliveryStreamType.type, 'string')
  assert.equal(
    byName.firehose_list_delivery_streams.inputSchema.properties.exclusiveStartDeliveryStreamName.type,
    'string',
  )
  assert.deepEqual(byName.firehose_create_delivery_stream.inputSchema.required, ['deliveryStreamName'])
  assert.equal(byName.firehose_create_delivery_stream.inputSchema.properties.deliveryStreamName.type, 'string')
  assert.equal(
    byName.firehose_create_delivery_stream.inputSchema.properties.extendedS3DestinationConfiguration.type,
    'object',
  )
  assert.deepEqual(byName.firehose_describe_delivery_stream.inputSchema.required, ['deliveryStreamName'])
  assert.deepEqual(byName.firehose_delete_delivery_stream.inputSchema.required, ['deliveryStreamName'])
  assert.deepEqual([...byName.firehose_update_destination.inputSchema.required].sort(), [
    'currentDeliveryStreamVersionId',
    'deliveryStreamName',
    'destinationId',
  ])
  assert.deepEqual(byName.firehose_start_delivery_stream_encryption.inputSchema.required, ['deliveryStreamName'])
  assert.deepEqual(byName.firehose_stop_delivery_stream_encryption.inputSchema.required, ['deliveryStreamName'])
  assert.deepEqual(byName.firehose_list_tags_for_delivery_stream.inputSchema.required, ['deliveryStreamName'])
  assert.equal(byName.firehose_list_tags_for_delivery_stream.inputSchema.properties.limit.type, 'number')
  assert.deepEqual([...byName.firehose_tag_delivery_stream.inputSchema.required].sort(), [
    'deliveryStreamName',
    'tags',
  ])
  assert.deepEqual([...byName.firehose_untag_delivery_stream.inputSchema.required].sort(), [
    'deliveryStreamName',
    'tagKeys',
  ])
  assert.deepEqual([...byName.firehose_put_delivery_stream_record.inputSchema.required].sort(), [
    'deliveryStreamName',
    'record',
  ])
  assert.equal(byName.firehose_put_delivery_stream_record.inputSchema.properties.record.type, 'object')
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
    allocationIds: ['eipalloc-test-mcp-b32'],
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

test('representative reads and validation work for all 8 batch-3 services', { timeout: 15000 }, async () => {
  for (const [name, args, pick] of BATCH3_READS) {
    const res = await main.call(name, args)
    assert.equal(res.isError, false, `${name} failed: ${res.text}`)
    assert.ok(res.parsed && typeof res.parsed === 'object', `${name} not JSON: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} expected array in response: ${res.text}`)
    assert.deepEqual(res.structured, res.parsed, `${name} structuredContent != text JSON`)
  }

  const requiredShardIterator = await main.call('kinesis_get_records', {})
  assert.equal(requiredShardIterator.isError, true)
  assert.equal(
    requiredShardIterator.text,
    'tool "kinesis_get_records": invalid arguments: shardIterator is required',
  )

  const missingScalingType = await main.call('kinesis_update_shard_count', { streamName: 'x', targetShardCount: 2 })
  assert.equal(missingScalingType.isError, true)
  assert.equal(
    missingScalingType.text,
    'tool "kinesis_update_shard_count": invalid arguments: scalingType is required',
  )

  const unknown = await main.call('kinesis_describe_stream', { streamName: 'x', bogus: 1 })
  assert.equal(unknown.isError, true)
  assert.equal(unknown.text, 'tool "kinesis_describe_stream": invalid arguments: json: unknown field "bogus"')
  assert.equal(unknown.structured, undefined)

  const negatives = [
    ['kinesis_list_streams', { limit: -1 }, 'limit must be positive'],
    ['lambda_list_functions', { maxItems: -1 }, 'maxItems must be positive'],
    ['lambda_list_event_source_mappings', { maxItems: -1 }, 'maxItems must be positive'],
    ['kms_list_keys', { limit: -1 }, 'limit must be positive'],
    ['ecr_describe_repositories', { maxResults: -1 }, 'maxResults must be positive'],
    ['cognito_cognito_list_users', { userPoolId: 'x', limit: -1 }, 'limit must be positive'],
    ['cognito_list_user_pools', { maxResults: -1 }, 'maxResults must be positive'],
    ['sesv2_list_email_identities', { pageSize: -1 }, 'pageSize must be positive'],
    ['elasticache_describe_cache_clusters', { maxRecords: -1 }, 'maxRecords must be positive'],
  ]
  for (const [name, args, message] of negatives) {
    const res = await main.call(name, args)
    assert.equal(res.isError, true, `${name} accepted negative pagination`)
    assert.equal(res.text, `tool "${name}": invalid arguments: ${message}`)
    assert.equal(res.structured, undefined)
  }

  const upstreams = [
    [
      'kinesis_describe_stream',
      { streamName: 'test-mcp-b32-missing' },
      /^tool "kinesis_describe_stream": ResourceNotFoundException: Stream test-mcp-b32-missing(?: under account \d+)? not found\.?$/,
    ],
    ['kms_decrypt', { ciphertextBlob: Buffer.from('x').toString('base64') }, 'tool "kms_decrypt": InvalidCiphertextException'],
    [
      'lambda_invoke_function',
      { functionName: 'test-mcp-b32-missing', payload: Buffer.from('{}').toString('base64') },
      'tool "lambda_invoke_function": ResourceNotFoundException: Function not found: test-mcp-b32-missing',
    ],
    [
      'cognito_admin_initiate_auth',
      { userPoolId: 'us-east-1_x', clientId: 'cid', authFlow: 'ADMIN_NO_SRP_AUTH' },
      'tool "cognito_admin_initiate_auth": ResourceNotFoundException: User pool us-east-1_x does not exist.',
    ],
  ]
  for (const [name, args, expected] of upstreams) {
    const res = await main.call(name, args)
    assert.equal(res.isError, true, `${name} missing resource unexpectedly succeeded`)
    if (expected instanceof RegExp) {
      assert.match(res.text, expected)
    } else {
      assert.equal(res.text, expected)
    }
    assert.equal(res.structured, undefined)
  }

  const pools = await main.call('sesv2_list_dedicated_ip_pools', {})
  assert.equal(pools.isError, false, pools.text)
  assert.deepEqual(pools.parsed, { pools: [] })

  for (const [name, args] of [
    ['sesv2_get_dedicated_ip_pool', { poolName: 'b32-pool' }],
    ['sesv2_get_dedicated_ip_pool_warmup_attributes', { poolName: 'b32-pool' }],
    ['sesv2_get_custom_verification_email_template', { templateName: 'b32-tpl' }],
  ]) {
    const res = await main.call(name, args)
    assert.equal(res.isError, false, `${name} stub returned error: ${res.text}`)
    assert.match(res.parsed?.message || '', /not yet implemented/, `${name} unexpected stub body: ${res.text}`)
  }
  for (const [name, pick] of [
    ['sesv2_list_custom_verification_email_templates', (p) => p.CustomVerificationEmailTemplates],
    ['sesv2_list_suppressed_destinations', (p) => p.SuppressedDestinationSummaries],
  ]) {
    const res = await main.call(name, {})
    assert.equal(res.isError, false, `${name} failed: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} not array: ${res.text}`)
  }
})

test('representative reads and validation work for firehose (batch 4)', { timeout: 15000 }, async () => {
  for (const [name, args, pick] of BATCH4_READS) {
    const res = await main.call(name, args)
    assert.equal(res.isError, false, `${name} failed: ${res.text}`)
    assert.ok(res.parsed && typeof res.parsed === 'object', `${name} not JSON: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} expected array in response: ${res.text}`)
    assert.deepEqual(res.structured, res.parsed, `${name} structuredContent != text JSON`)
  }

  const missing = await main.call('firehose_describe_delivery_stream', {})
  assert.equal(missing.isError, true)
  assert.equal(
    missing.text,
    'tool "firehose_describe_delivery_stream": invalid arguments: deliveryStreamName is required',
  )
  assert.equal(missing.structured, undefined)

  const missingVersion = await main.call('firehose_update_destination', { deliveryStreamName: 'x' })
  assert.equal(missingVersion.isError, true)
  assert.equal(
    missingVersion.text,
    'tool "firehose_update_destination": invalid arguments: currentDeliveryStreamVersionId is required',
  )

  const unknown = await main.call('firehose_list_delivery_streams', { bogus: 1 })
  assert.equal(unknown.isError, true)
  assert.equal(
    unknown.text,
    'tool "firehose_list_delivery_streams": invalid arguments: json: unknown field "bogus"',
  )
  assert.equal(unknown.structured, undefined)

  const negative = await main.call('firehose_list_delivery_streams', { limit: -1 })
  assert.equal(negative.isError, true, 'firehose_list_delivery_streams accepted negative limit')
  assert.equal(negative.text, 'tool "firehose_list_delivery_streams": invalid arguments: limit must be positive')
  assert.equal(negative.structured, undefined)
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
  const body = `b32-body-${ts}`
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

    const update = await main.call('secretsmanager_update_secret', { secretId: name, description: 'b32-desc' })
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
  const message = `b32-log-${ts}`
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

    const sg = await main.call('ec2_create_security_group', { groupName, description: 'b32 test sg' })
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
  const namespace = `b32-${ts}`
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
      stateReason: 'b32 manual',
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
  const roleArn = 'arn:aws:iam::000000000000:role/b32'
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

test('Cognito user pool lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const poolName = `${PREFIX}${ts}-pool`
  let poolId = null
  let clientId = null
  try {
    const create = await main.call('cognito_create_user_pool', { poolName })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.UserPool.Name, poolName)
    poolId = create.parsed.UserPool.Id
    assert.ok(poolId.startsWith('us-east-1_'), `unexpected pool Id: ${poolId}`)

    const pools = await collectAll(
      main,
      'cognito_list_user_pools',
      { maxResults: 10 },
      (p) => p.UserPools || [],
      (p) => p.NextToken,
      'nextToken',
    )
    assert.ok(pools.some((p) => p.Name === poolName), 'created pool missing from list')

    const describe = await main.call('cognito_describe_user_pool', { userPoolId: poolId })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.UserPool.Name, poolName)

    const createClient = await main.call('cognito_create_user_pool_client', {
      userPoolId: poolId,
      clientName: `${PREFIX}${ts}-client`,
    })
    assert.equal(createClient.isError, false, createClient.text)
    clientId = createClient.parsed.UserPoolClient.ClientId
    assert.equal(createClient.parsed.UserPoolClient.ClientName, `${PREFIX}${ts}-client`)

    const clients = await main.call('cognito_list_user_pool_clients', { userPoolId: poolId, maxResults: 10 })
    assert.equal(clients.isError, false, clients.text)
    assert.ok(clients.parsed.UserPoolClients.some((c) => c.ClientId === clientId))

    const clientDescribe = await main.call('cognito_describe_user_pool_client', { userPoolId: poolId, clientId })
    assert.equal(clientDescribe.isError, false, clientDescribe.text)
    assert.equal(clientDescribe.parsed.UserPoolClient.ClientName, `${PREFIX}${ts}-client`)

    const username = `${PREFIX}${ts}-user`
    const createUser = await main.call('cognito_admin_create_user', {
      userPoolId: poolId,
      username,
      temporaryPassword: 'Temp12345!',
      messageAction: 'SUPPRESS',
    })
    assert.equal(createUser.isError, false, createUser.text)
    assert.equal(createUser.parsed.User.Username, username)

    const getUser = await main.call('cognito_admin_get_user', { userPoolId: poolId, username })
    assert.equal(getUser.isError, false, getUser.text)
    assert.equal(getUser.parsed.Username, username)

    const listedUsers = await main.call('cognito_cognito_list_users', { userPoolId: poolId, limit: 10 })
    assert.equal(listedUsers.isError, false, listedUsers.text)
    assert.ok(listedUsers.parsed.Users.some((u) => u.Username === username), 'user missing from list')

    const userGroupsBefore = await main.call('cognito_admin_list_groups_for_user', { userPoolId: poolId, username })
    assert.equal(userGroupsBefore.isError, false, userGroupsBefore.text)
    assert.deepEqual(userGroupsBefore.parsed.Groups, [])

    const groupName = `${PREFIX}${ts}-grp`
    const createGroup = await main.call('cognito_cognito_create_group', { userPoolId: poolId, groupName })
    assert.equal(createGroup.isError, false, createGroup.text)
    assert.equal(createGroup.parsed.Group.GroupName, groupName)

    const groups = await main.call('cognito_cognito_list_groups', { userPoolId: poolId, limit: 10 })
    assert.equal(groups.isError, false, groups.text)
    assert.ok(groups.parsed.Groups.some((g) => g.GroupName === groupName))

    const getGroup = await main.call('cognito_cognito_get_group', { userPoolId: poolId, groupName })
    assert.equal(getGroup.isError, false, getGroup.text)
    assert.equal(getGroup.parsed.Group.GroupName, groupName)

    const updatedGroup = await main.call('cognito_update_group', {
      userPoolId: poolId,
      groupName,
      description: 'b32',
    })
    assert.equal(updatedGroup.isError, false, updatedGroup.text)
    assert.equal(updatedGroup.parsed.Group.Description, 'b32')

    const addUser = await main.call('cognito_admin_add_user_to_group', { userPoolId: poolId, username, groupName })
    assert.equal(addUser.isError, false, addUser.text)

    const inGroup = await main.call('cognito_cognito_list_users_in_group', { userPoolId: poolId, groupName })
    assert.equal(inGroup.isError, false, inGroup.text)
    assert.ok(inGroup.parsed.Users.some((u) => u.Username === username), 'user missing from group')

    const removeUser = await main.call('cognito_admin_remove_user_from_group', {
      userPoolId: poolId,
      username,
      groupName,
    })
    assert.equal(removeUser.isError, false, removeUser.text)

    const deleteGroup = await main.call('cognito_cognito_delete_group', { userPoolId: poolId, groupName })
    assert.equal(deleteGroup.isError, false, deleteGroup.text)

    const groupsAfter = await main.call('cognito_cognito_list_groups', { userPoolId: poolId, limit: 10 })
    assert.equal(groupsAfter.isError, false, groupsAfter.text)
    assert.equal(groupsAfter.parsed.Groups.some((g) => g.GroupName === groupName), false)

    const rsId = `${PREFIX}${ts}-rs`
    const createRs = await main.call('cognito_create_resource_server', {
      userPoolId: poolId,
      identifier: rsId,
      name: 'b32',
    })
    assert.equal(createRs.isError, false, createRs.text)
    assert.equal(createRs.parsed.ResourceServer.Identifier, rsId)

    const listRs = await main.call('cognito_list_resource_servers', { userPoolId: poolId })
    assert.equal(listRs.isError, false, listRs.text)
    assert.ok(listRs.parsed.ResourceServers.some((r) => r.Identifier === rsId))

    const describeRs = await main.call('cognito_describe_resource_server', { userPoolId: poolId, identifier: rsId })
    assert.equal(describeRs.isError, false, describeRs.text)
    assert.equal(describeRs.parsed.ResourceServer.Identifier, rsId)

    const deleteRs = await main.call('cognito_delete_resource_server', { userPoolId: poolId, identifier: rsId })
    assert.equal(deleteRs.isError, false, deleteRs.text)

    const deleteUser = await main.call('cognito_admin_delete_user', { userPoolId: poolId, username })
    assert.equal(deleteUser.isError, false, deleteUser.text)

    const deleteClient = await main.call('cognito_delete_user_pool_client', { userPoolId: poolId, clientId })
    assert.equal(deleteClient.isError, false, deleteClient.text)
    clientId = null

    const deletePool = await main.call('cognito_delete_user_pool', { userPoolId: poolId })
    assert.equal(deletePool.isError, false, deletePool.text)
    poolId = null

    const poolsAfter = await collectAll(
      main,
      'cognito_list_user_pools',
      { maxResults: 10 },
      (p) => p.UserPools || [],
      (p) => p.NextToken,
      'nextToken',
    )
    assert.equal(poolsAfter.some((p) => p.Name === poolName), false, 'user pool still listed after delete')
  } finally {
    if (clientId && poolId) {
      await main.call('cognito_delete_user_pool_client', { userPoolId: poolId, clientId }).catch(() => {})
    }
    if (poolId) await main.call('cognito_delete_user_pool', { userPoolId: poolId }).catch(() => {})
  }
})

test('SESv2 identity, template and stub lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const emailIdentity = `${PREFIX}${ts}@example.com`
  const templateName = `${PREFIX}${ts}-tpl`
  let identityCreated = false
  let templateCreated = false
  try {
    const createIdentity = await main.call('sesv2_create_email_identity', { emailIdentity })
    assert.equal(createIdentity.isError, false, createIdentity.text)
    identityCreated = true

    const identities = await collectAll(
      main,
      'sesv2_list_email_identities',
      { pageSize: 100 },
      (p) => p.EmailIdentities || [],
      (p) => p.NextToken,
      'nextToken',
    )
    assert.ok(identities.some((i) => i.IdentityName === emailIdentity), 'identity missing from list')

    const getIdentity = await main.call('sesv2_get_email_identity', { emailIdentity })
    assert.equal(getIdentity.isError, false, getIdentity.text)
    assert.equal(typeof getIdentity.parsed.VerificationStatus, 'string')

    const deleteIdentity = await main.call('sesv2_delete_email_identity', { emailIdentity })
    assert.equal(deleteIdentity.isError, false, deleteIdentity.text)
    identityCreated = false
    const identitiesAfter = await main.call('sesv2_list_email_identities', { pageSize: 100 })
    assert.equal(identitiesAfter.isError, false, identitiesAfter.text)
    assert.equal(identitiesAfter.parsed.EmailIdentities.some((i) => i.IdentityName === emailIdentity), false)

    const createTemplate = await main.call('sesv2_create_email_template', {
      templateName,
      templateContent: { Subject: 'b32', Html: '<p>b32</p>' },
    })
    assert.equal(createTemplate.isError, false, createTemplate.text)
    templateCreated = true

    const templates = await main.call('sesv2_list_email_templates', { pageSize: 100 })
    assert.equal(templates.isError, false, templates.text)
    assert.ok(templates.parsed.TemplatesMetadata.some((t) => t.TemplateName === templateName))

    const getTemplate = await main.call('sesv2_get_email_template', { templateName })
    assert.equal(getTemplate.isError, false, getTemplate.text)
    assert.equal(getTemplate.parsed.TemplateName, templateName)
    assert.equal(getTemplate.parsed.TemplateContent.Subject, 'b32')

    const updateTemplate = await main.call('sesv2_update_email_template', {
      templateName,
      templateContent: { Subject: 'b32b', Html: '<p>b32b</p>' },
    })
    assert.equal(updateTemplate.isError, false, updateTemplate.text)

    const getUpdated = await main.call('sesv2_get_email_template', { templateName })
    assert.equal(getUpdated.isError, false, getUpdated.text)
    assert.equal(getUpdated.parsed.TemplateContent.Subject, 'b32b')
    assert.equal(getUpdated.parsed.TemplateContent.Html, '<p>b32b</p>')

    const deleteTemplate = await main.call('sesv2_delete_email_template', { templateName })
    assert.equal(deleteTemplate.isError, false, deleteTemplate.text)
    templateCreated = false
    const templatesAfter = await main.call('sesv2_list_email_templates', { pageSize: 100 })
    assert.equal(templatesAfter.isError, false, templatesAfter.text)
    assert.equal(templatesAfter.parsed.TemplatesMetadata.some((t) => t.TemplateName === templateName), false)

    const send = await main.call('sesv2_send_email', {
      destination: { ToAddresses: ['qa@example.com'] },
      content: { Simple: { Subject: { Data: 'b32' }, Body: { Text: { Data: 'hi' } } } },
      fromEmailAddress: 'qa@example.com',
    })
    assert.equal(send.isError, true, 'sesv2_send_email for unverified sender unexpectedly succeeded')
    assert.ok(send.text.startsWith('tool "sesv2_send_email":'), `unexpected send error: ${send.text}`)
  } finally {
    if (templateCreated) await main.call('sesv2_delete_email_template', { templateName }).catch(() => {})
    if (identityCreated) await main.call('sesv2_delete_email_identity', { emailIdentity }).catch(() => {})
  }
})

test('Kinesis stream lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const streamName = `${PREFIX}${ts}-stream`
  const bodies = [`b32-data-${ts}`, `b32-a-${ts}`, `b32-b-${ts}`]
  let created = false
  try {
    const create = await main.call('kinesis_create_stream', { streamName, shardCount: 1 })
    assert.equal(create.isError, false, create.text)
    created = true

    const describe = await main.call('kinesis_describe_stream', { streamName })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.StreamDescription.StreamStatus, 'ACTIVE')
    assert.equal(describe.parsed.StreamDescription.Shards.length, 1)
    const shardId = describe.parsed.StreamDescription.Shards[0].ShardId
    assert.match(shardId, /^shardId-/)

    const summary = await main.call('kinesis_describe_stream_summary', { streamName })
    assert.equal(summary.isError, false, summary.text)
    assert.equal(summary.parsed.StreamDescriptionSummary.StreamStatus, 'ACTIVE')

    const list = await main.call('kinesis_list_streams', { limit: 100 })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.StreamNames.includes(streamName))

    const put = await main.call('kinesis_put_record', {
      streamName,
      data: Buffer.from(bodies[0]).toString('base64'),
      partitionKey: 'pk1',
    })
    assert.equal(put.isError, false, put.text)
    assert.match(put.parsed.ShardId, /^shardId-/)
    assert.equal(typeof put.parsed.SequenceNumber, 'string')
    assert.ok(put.parsed.SequenceNumber.length > 0)

    const putMany = await main.call('kinesis_put_records', {
      streamName,
      records: [
        { Data: Buffer.from(bodies[1]).toString('base64'), PartitionKey: 'pk1' },
        { Data: Buffer.from(bodies[2]).toString('base64'), PartitionKey: 'pk1' },
      ],
    })
    assert.equal(putMany.isError, false, putMany.text)
    assert.equal(putMany.parsed.FailedRecordCount, 0)
    assert.equal(putMany.parsed.Records.length, 2)

    const iterator = await main.call('kinesis_get_shard_iterator', {
      streamName,
      shardId,
      shardIteratorType: 'TRIM_HORIZON',
    })
    assert.equal(iterator.isError, false, iterator.text)
    assert.equal(typeof iterator.parsed.ShardIterator, 'string')

    const records = await main.call('kinesis_get_records', {
      shardIterator: iterator.parsed.ShardIterator,
      limit: 10,
    })
    assert.equal(records.isError, false, records.text)
    const decoded = records.parsed.Records.map((r) => Buffer.from(r.Data, 'base64').toString())
    assert.deepEqual([...decoded].sort(), [...bodies].sort())

    const shards = await main.call('kinesis_list_shards', { streamName, maxResults: 10 })
    assert.equal(shards.isError, false, shards.text)
    assert.ok(Array.isArray(shards.parsed.Shards) && shards.parsed.Shards.length === 1)

    const update = await main.call('kinesis_update_shard_count', {
      streamName,
      targetShardCount: 2,
      scalingType: 'UNIFORM_SCALING',
    })
    assert.equal(update.isError, false, update.text)
    assert.equal(update.parsed.TargetShardCount, 2)

    const enable = await main.call('kinesis_enable_enhanced_monitoring', {
      streamName,
      shardLevelMetrics: ['IncomingBytes'],
    })
    assert.equal(enable.isError, false, enable.text)
    assert.deepEqual(enable.parsed.DesiredShardLevelMetrics, ['IncomingBytes'])

    const disable = await main.call('kinesis_disable_enhanced_monitoring', {
      streamName,
      shardLevelMetrics: ['IncomingBytes'],
    })
    assert.equal(disable.isError, false, disable.text)
    assert.deepEqual(disable.parsed.DesiredShardLevelMetrics, [])

    const del = await main.call('kinesis_delete_stream', { streamName })
    assert.equal(del.isError, false, del.text)
    created = false

    const after = await main.call('kinesis_describe_stream', { streamName })
    assert.equal(after.isError, true, 'deleted stream still describable')
    const listAfter = await main.call('kinesis_list_streams', { limit: 100 })
    assert.equal(listAfter.isError, false, listAfter.text)
    assert.equal(listAfter.parsed.StreamNames.includes(streamName), false, 'stream still listed')
  } finally {
    if (created) await main.call('kinesis_delete_stream', { streamName }).catch(() => {})
  }
})

test('Lambda function lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const functionName = `${PREFIX}${ts}-fn`
  const zip = 'UEsDBBQAAAAAAHSimV08wrNvLQAAAC0AAAAIAAAAaW5kZXguanNleHBvcnRzLmhhbmRsZXIgPSBhc3luYyAoKSA9PiAoeyBvazogdHJ1ZSB9KTtQSwECFAMUAAAAAAB0opldPMKzby0AAAAtAAAACAAAAAAAAAAAAAAAgAEAAAAAaW5kZXguanNQSwUGAAAAAAEAAQA2AAAAUwAAAAAA'
  let created = false
  try {
    const create = await main.call('lambda_create_function', {
      functionName,
      runtime: 'nodejs20.x',
      role: 'arn:aws:iam::000000000000:role/b32',
      handler: 'index.handler',
      code: { ZipFile: zip },
    })
    assert.equal(create.isError, false, create.text)
    created = true

    const get = await main.call('lambda_get_function', { functionName })
    assert.equal(get.isError, false, get.text)
    assert.equal(get.parsed.Configuration.FunctionName, functionName)
    assert.equal(get.parsed.Configuration.Runtime, 'nodejs20.x')

    const config = await main.call('lambda_get_function_configuration', { functionName })
    assert.equal(config.isError, false, config.text)
    assert.equal(config.parsed.FunctionName, functionName)
    assert.equal(config.parsed.Runtime, 'nodejs20.x')

    const list = await main.call('lambda_list_functions', { maxItems: 10 })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.Functions.some((f) => f.FunctionName === functionName))

    const update = await main.call('lambda_update_function_configuration', { functionName, timeout: 5 })
    assert.equal(update.isError, false, update.text)
    assert.equal(update.parsed.Timeout, 5)

    const invoke = await main.call('lambda_invoke_function', {
      functionName,
      payload: Buffer.from('{}').toString('base64'),
    })
    assert.equal(invoke.isError, false, invoke.text)
    assert.equal(invoke.parsed.StatusCode, 200)
    assert.equal(Buffer.from(invoke.parsed.Payload, 'base64').toString(), '{"ok":true}')

    const sources = await main.call('lambda_list_event_source_mappings', { maxItems: 10 })
    assert.equal(sources.isError, false, sources.text)
    assert.ok(Array.isArray(sources.parsed.EventSourceMappings))

    const del = await main.call('lambda_delete_function', { functionName })
    assert.equal(del.isError, false, del.text)
    created = false

    const gone = await main.call('lambda_get_function', { functionName })
    assert.equal(gone.isError, true, 'deleted function still readable')
  } finally {
    if (created) await main.call('lambda_delete_function', { functionName }).catch(() => {})
    await main
      .call('cloudwatchlogs_delete_log_group', { logGroupName: `/aws/lambda/${functionName}` })
      .catch(() => {})
  }
})

test('KMS key encrypt/decrypt lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  let keyId = null
  try {
    const create = await main.call('kms_create_key', { description: `${PREFIX}${ts}-key` })
    assert.equal(create.isError, false, create.text)
    keyId = create.parsed.KeyMetadata.KeyId
    assert.equal(typeof keyId, 'string')

    const describe = await main.call('kms_describe_key', { keyId })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.KeyMetadata.Enabled, true)

    const keys = await collectAll(
      main,
      'kms_list_keys',
      { limit: 20 },
      (p) => p.Keys || [],
      (p) => p.NextMarker,
      'marker',
    )
    assert.ok(keys.some((k) => k.KeyId === keyId), 'created key missing from list')

    const plaintext = Buffer.from(`b32-secret-${ts}`).toString('base64')
    const encrypt = await main.call('kms_encrypt', { keyId, plaintext })
    assert.equal(encrypt.isError, false, encrypt.text)
    assert.equal(typeof encrypt.parsed.CiphertextBlob, 'string')

    const decrypt = await main.call('kms_decrypt', { ciphertextBlob: encrypt.parsed.CiphertextBlob })
    assert.equal(decrypt.isError, false, decrypt.text)
    assert.equal(decrypt.parsed.Plaintext, plaintext)

    const dataKey = await main.call('kms_generate_data_key', { keyId, keySpec: 'AES_256' })
    assert.equal(dataKey.isError, false, dataKey.text)
    assert.equal(Buffer.from(dataKey.parsed.Plaintext, 'base64').length, 32)
    assert.equal(typeof dataKey.parsed.CiphertextBlob, 'string')

    const random = await main.call('kms_generate_random', { numberOfBytes: 16 })
    assert.equal(random.isError, false, random.text)
    assert.equal(Buffer.from(random.parsed.Plaintext, 'base64').length, 16)

    const disable = await main.call('kms_disable_key', { keyId })
    assert.equal(disable.isError, false, disable.text)
    const enable = await main.call('kms_enable_key', { keyId })
    assert.equal(enable.isError, false, enable.text)

    const policy = await main.call('kms_get_key_policy', { keyId })
    assert.equal(policy.isError, false, policy.text)
    assert.ok(typeof policy.parsed.Policy === 'string' && policy.parsed.Policy.includes('kms:*'))

    const schedule = await main.call('kms_schedule_key_deletion', { keyId, pendingWindowInDays: 7 })
    assert.equal(schedule.isError, false, schedule.text)
    assert.equal(schedule.parsed.KeyState, 'PendingDeletion')
    assert.ok(schedule.parsed.KeyId.includes(keyId))

    const pending = await main.call('kms_describe_key', { keyId })
    assert.equal(pending.isError, false, pending.text)
    assert.equal(pending.parsed.KeyMetadata.KeyState, 'PendingDeletion')
    // Scheduled deletion is terminal in KMS (no cancel tool); key is excluded from leftover scan by design.
    keyId = null
  } finally {
    if (keyId) await main.call('kms_schedule_key_deletion', { keyId, pendingWindowInDays: 7 }).catch(() => {})
  }
})

test('ElastiCache cluster lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const cacheClusterId = `${PREFIX}${ts}-cc`
  let created = false
  try {
    const create = await main.call('elasticache_create_cache_cluster', {
      cacheClusterId,
      numCacheNodes: 1,
      cacheNodeType: 'cache.t3.micro',
      engine: 'redis',
    })
    assert.equal(create.isError, false, create.text)
    assert.equal(create.parsed.CacheCluster.CacheClusterId, cacheClusterId)
    assert.equal(create.parsed.CacheCluster.CacheNodeType, 'cache.t3.micro')
    created = true

    const describe = await main.call('elasticache_describe_cache_clusters', {
      cacheClusterId,
      maxRecords: 20,
    })
    assert.equal(describe.isError, false, describe.text)
    const cluster = describe.parsed.CacheClusters.find((c) => c.CacheClusterId === cacheClusterId)
    assert.ok(cluster, `cluster missing from describe: ${describe.text}`)
    assert.equal(cluster.CacheClusterStatus, 'available')
    assert.equal(cluster.Engine, 'redis')

    const deleteCluster = await main.call('elasticache_delete_cache_cluster', { cacheClusterId })
    assert.equal(deleteCluster.isError, false, deleteCluster.text)
    assert.equal(deleteCluster.parsed.CacheCluster.CacheClusterId, cacheClusterId)
    created = false

    const after = await waitFor(
      async () => {
        const r = await main.call('elasticache_describe_cache_clusters', { maxRecords: 20 })
        assert.equal(r.isError, false, r.text)
        return r.parsed.CacheClusters
      },
      (clusters) => !clusters.some((c) => c.CacheClusterId === cacheClusterId),
      3000,
    )
    assert.equal(after.some((c) => c.CacheClusterId === cacheClusterId), false, 'cluster still listed')

    const paramGroups = await main.call('elasticache_describe_cache_parameter_groups', { maxRecords: 20 })
    assert.equal(paramGroups.isError, false, paramGroups.text)
    assert.ok(Array.isArray(paramGroups.parsed.CacheParameterGroups))

    const subnetGroups = await main.call('elasticache_describe_cache_subnet_groups', { maxRecords: 20 })
    assert.equal(subnetGroups.isError, false, subnetGroups.text)
    assert.ok(Array.isArray(subnetGroups.parsed.CacheSubnetGroups))

    const snapshots = await main.call('elasticache_describe_snapshots', { maxRecords: 20 })
    assert.equal(snapshots.isError, false, snapshots.text)
    assert.ok(Array.isArray(snapshots.parsed.Snapshots))

    const updateActions = await main.call('elasticache_describe_update_actions', { maxRecords: 20 })
    if (updateActions.isError) {
      assert.ok(
        updateActions.text.startsWith('tool "elasticache_describe_update_actions":') &&
          updateActions.text.includes('UnsupportedOperation'),
        `unexpected describe_update_actions error: ${updateActions.text}`,
      )
    } else {
      assert.ok(Array.isArray(updateActions.parsed.UpdateActions))
    }
  } finally {
    if (created) await main.call('elasticache_delete_cache_cluster', { cacheClusterId }).catch(() => {})
    await main
      .call('cloudwatchlogs_delete_log_group', { logGroupName: `/aws/elasticache/cluster/${cacheClusterId}/engine-log` })
      .catch(() => {})
  }
})

test('ECR repository, tags and auth token lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const repositoryName = `${PREFIX}${ts}-repo`
  let created = false
  try {
    const create = await main.call('ecr_create_repository', { repositoryName })
    assert.equal(create.isError, false, create.text)
    created = true
    assert.equal(create.parsed.Repository.RepositoryName, repositoryName)

    const list = await main.call('ecr_describe_repositories', { maxResults: 100 })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.Repositories.some((r) => r.RepositoryName === repositoryName))

    const describe = await main.call('ecr_describe_repository', { repositoryName })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.Repositories.length, 1)
    assert.equal(describe.parsed.Repositories[0].RepositoryName, repositoryName)

    const images = await main.call('ecr_list_images', { repositoryName })
    assert.equal(images.isError, false, images.text)
    assert.deepEqual(images.parsed.ImageIds, [])

    const imageDetails = await main.call('ecr_describe_images', { repositoryName })
    assert.equal(imageDetails.isError, false, imageDetails.text)
    assert.deepEqual(imageDetails.parsed.ImageDetails, [])

    const tagsBefore = await main.call('ecr_list_tags_for_resource', { repositoryName })
    assert.equal(tagsBefore.isError, false, tagsBefore.text)
    assert.deepEqual(tagsBefore.parsed.Tags, [])

    const updateTags = await main.call('ecr_update_tags', { repositoryName, tags: { k: 'v' } })
    assert.equal(updateTags.isError, false, updateTags.text)

    const tagsAfter = await main.call('ecr_list_tags_for_resource', { repositoryName })
    assert.equal(tagsAfter.isError, false, tagsAfter.text)
    assert.deepEqual(tagsAfter.parsed.Tags, [{ Key: 'k', Value: 'v' }])

    const token = await main.call('ecr_get_authorization_token', {})
    assert.equal(token.isError, false, token.text)
    assert.equal(token.parsed.AuthorizationData.length, 1)
    assert.equal(typeof token.parsed.AuthorizationData[0].AuthorizationToken, 'string')

    const del = await main.call('ecr_delete_repository', { repositoryName, force: true })
    assert.equal(del.isError, false, del.text)
    assert.equal(del.parsed.Repository.RepositoryName, repositoryName)
    created = false

    const gone = await main.call('ecr_describe_repository', { repositoryName })
    assert.equal(gone.isError, true, 'deleted repository still describable')
    assert.ok(gone.text.includes('RepositoryNotFoundException'), `unexpected error: ${gone.text}`)
  } finally {
    if (created) await main.call('ecr_delete_repository', { repositoryName, force: true }).catch(() => {})
  }
})

test('OpenSearch domain lifecycle through MCP tools', { timeout: 15000 }, async () => {
  const ts = Date.now()
  const domainName = `${PREFIX}${String(ts).slice(-8)}-os`
  assert.ok(domainName.length <= 28, `domain name too long: ${domainName}`)
  let created = false
  try {
    const create = await main.call('opensearch_create_domain', {
      domainName,
      engineVersion: 'OpenSearch_2.11',
    })
    assert.equal(create.isError, false, create.text)
    const arn = create.parsed.DomainStatus.ARN
    assert.match(arn, new RegExp(`:domain/${domainName}$`))
    created = true

    const list = await main.call('opensearch_list_domain_names', {})
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.DomainNames.some((d) => d.DomainName === domainName))

    const describe = await main.call('opensearch_describe_domain', { domainName })
    assert.equal(describe.isError, false, describe.text)
    assert.equal(describe.parsed.DomainStatus.ARN, arn)

    const config = await main.call('opensearch_describe_domain_config', { domainName })
    assert.equal(config.isError, false, config.text)
    assert.equal(typeof config.parsed.DomainConfig, 'object')

    const versions = await main.call('opensearch_get_compatible_versions', {})
    assert.equal(versions.isError, false, versions.text)
    assert.ok(Array.isArray(versions.parsed.CompatibleVersions))

    const addTags = await main.call('opensearch_add_tags', { arn, tagList: [{ Key: 'k', Value: 'v' }] })
    assert.equal(addTags.isError, false, addTags.text)

    const tags = await main.call('opensearch_list_tags', { arn })
    assert.equal(tags.isError, false, tags.text)
    assert.deepEqual(tags.parsed.TagList, [{ Key: 'k', Value: 'v' }])

    const removeTags = await main.call('opensearch_remove_tags', { arn, tagKeys: ['k'] })
    assert.equal(removeTags.isError, false, removeTags.text)

    const del = await main.call('opensearch_delete_domain', { domainName })
    assert.equal(del.isError, false, del.text)
    created = false

    const listAfter = await waitFor(
      async () => {
        const r = await main.call('opensearch_list_domain_names', {})
        assert.equal(r.isError, false, r.text)
        return r.parsed.DomainNames
      },
      (domains) => !domains.some((d) => d.DomainName === domainName),
      3000,
    )
    assert.equal(listAfter.some((d) => d.DomainName === domainName), false, 'domain still listed')
  } finally {
    if (created) await main.call('opensearch_delete_domain', { domainName }).catch(() => {})
  }
})

test('Firehose delivery stream lifecycle through MCP tools', { timeout: 20000 }, async () => {
  const ts = Date.now()
  const bucket = `${PREFIX}${ts}-fh-bucket`
  const streamName = `${PREFIX}${ts}-fh`
  const bucketArn = `arn:aws:s3:::${bucket}`
  const roleArn = 'arn:aws:iam::000000000000:role/test-mcp-b32-firehose'
  const prefix = `fh/${ts}/`
  const recordData = Buffer.from(`b32-firehose-${ts}-PAYLOADMARKER`).toString('base64')
  let streamCreated = false
  let bucketCreated = false
  try {
    const mkBucket = await main.call('s3_create_bucket', { bucket })
    assert.equal(mkBucket.isError, false, mkBucket.text)
    bucketCreated = true

    const create = await main.call('firehose_create_delivery_stream', {
      deliveryStreamName: streamName,
      deliveryStreamType: 'DirectPut',
      extendedS3DestinationConfiguration: {
        RoleARN: roleArn,
        BucketARN: bucketArn,
        Prefix: prefix,
        BufferingHints: { SizeInMBs: 5, IntervalInSeconds: 300 },
        CompressionFormat: 'UNCOMPRESSED',
      },
    })
    assert.equal(create.isError, false, create.text)
    assert.match(
      create.parsed.DeliveryStreamARN,
      new RegExp(`^arn:[^:]+:firehose:[^:]+:[0-9]{12}:deliverystream/${streamName}$`),
    )
    streamCreated = true

    const list = await main.call('firehose_list_delivery_streams', { limit: 100 })
    assert.equal(list.isError, false, list.text)
    assert.ok(list.parsed.DeliveryStreamNames.includes(streamName), 'created stream missing from list')

    const describe = await main.call('firehose_describe_delivery_stream', { deliveryStreamName: streamName })
    assert.equal(describe.isError, false, describe.text)
    const desc = describe.parsed.DeliveryStreamDescription
    assert.equal(desc.DeliveryStreamName, streamName)
    assert.equal(desc.DeliveryStreamStatus, 'ACTIVE')
    assert.equal(desc.DeliveryStreamType, 'DirectPut')
    assert.equal(typeof desc.VersionId, 'string')
    assert.ok(desc.VersionId.length > 0, 'empty VersionId')
    assert.equal(desc.Destinations.length, 1)
    const destination = desc.Destinations[0]
    assert.equal(typeof destination.DestinationId, 'string')
    assert.ok(destination.DestinationId.length > 0, 'empty DestinationId')
    const s3Dest = destination.ExtendedS3DestinationDescription
    assert.equal(s3Dest.BucketARN, bucketArn)
    assert.equal(s3Dest.RoleARN, roleArn)
    assert.equal(s3Dest.Prefix, prefix)
    assert.equal(s3Dest.CompressionFormat, 'UNCOMPRESSED')

    const tag = await main.call('firehose_tag_delivery_stream', {
      deliveryStreamName: streamName,
      tags: [
        { Key: 'team', Value: 'qa' },
        { Key: 'env', Value: 'dev' },
      ],
    })
    assert.equal(tag.isError, false, tag.text)

    const tagUpdate = await main.call('firehose_tag_delivery_stream', {
      deliveryStreamName: streamName,
      tags: [{ Key: 'env', Value: 'prod' }],
    })
    assert.equal(tagUpdate.isError, false, tagUpdate.text)

    const tags = await main.call('firehose_list_tags_for_delivery_stream', { deliveryStreamName: streamName })
    assert.equal(tags.isError, false, tags.text)
    const tagMap = Object.fromEntries((tags.parsed.Tags || []).map((t) => [t.Key, t.Value]))
    assert.deepEqual(tagMap, { env: 'prod', team: 'qa' })

    const untag = await main.call('firehose_untag_delivery_stream', {
      deliveryStreamName: streamName,
      tagKeys: ['team'],
    })
    assert.equal(untag.isError, false, untag.text)
    const tagsAfter = await main.call('firehose_list_tags_for_delivery_stream', { deliveryStreamName: streamName })
    assert.equal(tagsAfter.isError, false, tagsAfter.text)
    const tagMapAfter = Object.fromEntries((tagsAfter.parsed.Tags || []).map((t) => [t.Key, t.Value]))
    assert.deepEqual(tagMapAfter, { env: 'prod' })

    const put = await main.call('firehose_put_delivery_stream_record', {
      deliveryStreamName: streamName,
      record: { Data: recordData },
    })
    assert.equal(put.isError, false, put.text)
    assert.equal(typeof put.parsed.RecordId, 'string')
    assert.ok(put.parsed.RecordId.length > 0, 'empty RecordId')

    const updated = await main.call('firehose_update_destination', {
      deliveryStreamName: streamName,
      currentDeliveryStreamVersionId: desc.VersionId,
      destinationId: destination.DestinationId,
      extendedS3DestinationUpdate: { Prefix: `${prefix}updated/` },
    })
    assert.equal(updated.isError, false, updated.text)
    const afterUpdate = await main.call('firehose_describe_delivery_stream', { deliveryStreamName: streamName })
    assert.equal(afterUpdate.isError, false, afterUpdate.text)
    assert.equal(
      afterUpdate.parsed.DeliveryStreamDescription.Destinations[0].ExtendedS3DestinationDescription.Prefix,
      `${prefix}updated/`,
    )

    const startEnc = await main.call('firehose_start_delivery_stream_encryption', {
      deliveryStreamName: streamName,
    })
    assert.equal(startEnc.isError, false, startEnc.text)
    const stopEnc = await main.call('firehose_stop_delivery_stream_encryption', {
      deliveryStreamName: streamName,
    })
    assert.equal(stopEnc.isError, false, stopEnc.text)

    const del = await main.call('firehose_delete_delivery_stream', { deliveryStreamName: streamName })
    assert.equal(del.isError, false, del.text)
    streamCreated = false

    const after = await main.call('firehose_describe_delivery_stream', { deliveryStreamName: streamName })
    assert.equal(after.isError, true, 'deleted stream still describable')
    const listAfter = await main.call('firehose_list_delivery_streams', { limit: 100 })
    assert.equal(listAfter.isError, false, listAfter.text)
    assert.equal(listAfter.parsed.DeliveryStreamNames.includes(streamName), false, 'stream still listed')
  } finally {
    if (streamCreated) {
      await main
        .call('firehose_delete_delivery_stream', { deliveryStreamName: streamName, allowForceDelete: true })
        .catch(() => {})
    }
    if (bucketCreated) {
      await main.call('s3_delete_bucket', { bucket }).catch(() => {})
    }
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
    ['cognito_list_user_pools', { maxResults: 10 }, (p) => p.UserPools],
    ['sesv2_list_email_identities', { pageSize: 10 }, (p) => p.EmailIdentities],
    ['sesv2_list_email_templates', { pageSize: 10 }, (p) => p.TemplatesMetadata],
    ['kinesis_list_streams', { limit: 10 }, (p) => p.StreamNames],
    ['lambda_list_functions', { maxItems: 10 }, (p) => p.Functions],
    ['lambda_list_event_source_mappings', { maxItems: 10 }, (p) => p.EventSourceMappings],
    ['kms_list_keys', { limit: 10 }, (p) => p.Keys],
    ['elasticache_describe_cache_clusters', { maxRecords: 20 }, (p) => p.CacheClusters],
    ['ecr_describe_repositories', { maxResults: 10 }, (p) => p.Repositories],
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
    ['cognito_create_user_pool', { poolName: `${roName}-pool` }],
    ['cognito_initiate_auth', { clientId: 'cid', authFlow: 'USER_SRP_AUTH' }],
    ['cognito_admin_initiate_auth', { userPoolId: 'us-east-1_x', clientId: 'cid', authFlow: 'ADMIN_NO_SRP_AUTH' }],
    ['cognito_respond_to_auth_challenge', { clientId: 'cid', challengeName: 'NEW_PASSWORD_REQUIRED' }],
    ['sesv2_create_email_identity', { emailIdentity: `${roName}-ro@example.com` }],
    ['sesv2_send_email', { destination: {}, content: {} }],
    ['kinesis_create_stream', { streamName: `${roName}-kinesis`, shardCount: 1 }],
    ['kinesis_delete_stream', { streamName: 'x' }],
    [
      'lambda_create_function',
      {
        functionName: `${roName}-fn`,
        runtime: 'nodejs20.x',
        role: 'arn:aws:iam::000000000000:role/x',
        handler: 'index.handler',
        code: {},
      },
    ],
    ['lambda_delete_function', { functionName: 'x' }],
    ['kms_create_key', {}],
    ['kms_decrypt', { ciphertextBlob: Buffer.from('x').toString('base64') }],
    ['elasticache_create_cache_cluster', { cacheClusterId: `${roName}-cc` }],
    ['elasticache_delete_cache_cluster', { cacheClusterId: 'x' }],
    ['ecr_create_repository', { repositoryName: `${roName}-repo` }],
    ['ecr_delete_repository', { repositoryName: 'x' }],
    ['opensearch_create_domain', { domainName: `${roName}-os` }],
    ['opensearch_delete_domain', { domainName: 'x' }],
    ['firehose_create_delivery_stream', { deliveryStreamName: `${roName}-fh` }],
    ['firehose_delete_delivery_stream', { deliveryStreamName: `${roName}-fh` }],
    ['firehose_untag_delivery_stream', { deliveryStreamName: `${roName}-fh`, tagKeys: ['k'] }],
    [
      'firehose_put_delivery_stream_record',
      { deliveryStreamName: `${roName}-fh`, record: { Data: Buffer.from('x').toString('base64') } },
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
      `${name} shows test-mcp-b32 resource after blocked writes: ${res.text}`,
    )
  }

  for (const [name, args, pick] of BATCH3_READS) {
    const res = await ro.call(name, args)
    assert.equal(res.isError, false, `${name} failed in read-only mode: ${res.text}`)
    assert.ok(Array.isArray(pick(res.parsed)), `${name} bad read-only response: ${res.text}`)
    assert.equal(
      JSON.stringify(pick(res.parsed)).includes(PREFIX),
      false,
      `${name} shows test-mcp-b32 resource after blocked writes: ${res.text}`,
    )
  }
})

test('cleanup leaves no test-mcp-b32-* resources', { timeout: 15000 }, async () => {
  await purgeLeftovers(main)
  await assertNoLeftovers(main, 5000)
})
