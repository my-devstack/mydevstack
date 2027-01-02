# MCP Server

MyDevStack proxy exposes its AWS-emulator operations as **MCP (Model Context Protocol) tools** over **Streamable HTTP**.

## Endpoint

| Setting | Default | Notes |
|---|---|---|
| `MCP_ENABLED` | `false` | Opt-in: set `MCP_ENABLED=1` (env) or `mcp.enabled: true` (config file) to start the MCP server; the HTTP proxy keeps running when disabled. |
| `MCP_HOST` | `127.0.0.1:8082` | Single `host:port` string (no `MCP_PORT`). |
| Endpoint path | `/mcp` | Full URL: `http://127.0.0.1:8082/mcp` (only when enabled). |

MCP is disabled by default: with `MCP_ENABLED` unset (or `false`), no listener binds on `MCP_HOST`, and startup logs `MCP server disabled (set MCP_ENABLED=true to enable)`.

Bind address follows `MCP_HOST`; `127.0.0.1:8082` and `0.0.0.0:8082` are both valid. Invalid values (missing port, non-numeric port, out-of-range port, empty host) fail startup with `invalid mcp.host "<value>": ...`.

If the bind fails, the proxy aborts with `mcp server: listen on <host:port>: ...` (fail-fast, not a half-started process). Graceful shutdown closes MCP sessions and the HTTP server on SIGTERM/SIGINT.

### Health status

`GET http://localhost:8081/health` reports the live MCP runtime state in `mcp_enabled`, `mcp_status` and `mcp_endpoint` (on both 200 and 503 responses; 200/503 remains emulator-driven):

| `mcp_status` | Meaning |
|---|---|
| `disabled` | `MCP_ENABLED=false`; no listener, `mcp_endpoint` is `""`. |
| `running` | Listener bound and serving `/mcp`; `mcp_endpoint` is `http://<MCP_HOST>/mcp`. |
| `error` | MCP bind or serve failed. |
| `stopped` | MCP enabled but no listener active (initial/pre-bind, after shutdown, or never started). |

Full `/health` contract: [Configuration](./configuration.md#health-contract).

### Docker / external access

The default binds to loopback only. For containers or remote clients:

```yaml
# docker-compose.yml
environment:
  MCP_ENABLED: "true"
  MCP_HOST: 0.0.0.0:8082
ports:
  - "8082:8082"
```

## Transport and client setup

Transport: **Streamable HTTP** (JSON-RPC over HTTP POST with optional SSE responses).

Any MCP client that supports Streamable HTTP works (MCP Inspector, Claude Desktop with an `mcpServers` HTTP entry). Example client configuration:

```json
{
  "mcpServers": {
    "mydevstack": {
      "type": "http",
      "url": "http://127.0.0.1:8082/mcp"
    }
  }
}
```

note: Some clients use the `"type": "remote"` instead `"type": "http"`

Startup log line prints the endpoint: `MCP server: http://127.0.0.1:8082/mcp (Streamable HTTP)` and `MCP server listening on http://127.0.0.1:8082/mcp`.

## Server instructions and discovery

`ServerInstructions` in `pkg/proxy/internal/adapters/mcp/server.go` (passed via `WithInstructions`) is sent automatically as `InitializeResult.instructions`; the newer `server/discover` protocol also returns it in `DiscoverResult.instructions`. It is a concise cross-tool manual covering:

- **Purpose and scale**: local AWS emulator proxy with 28 services / 421 tools.
- **Naming**: `<service>_<operation>` (for example `s3_list_buckets`, `cognito_cognito_list_users`).
- **Discovery**: call MCP `tools/list` to get every operation, its JSON schema, description and annotations; never assume a tool exists. There is no separate `list_services` tool — discovery uses `tools/list` plus the per-service tables below.
- **Workflow and safety**: prefer read/list/describe before create/update/delete; inspect `readOnlyHint` and `destructiveHint` annotations (`read` / `write` / `destructive` in the tables below). With `READ_ONLY_MODE=true`, mutating tools are blocked with a read-only tool error while read-only tools still work.
- **Shared conventions**: paginate with operation-specific arguments (`maxResults`, `limit`, `maxItems`, `pageSize`) plus continuation tokens (`nextToken`, `marker`, `position`, and similar); binary/bytes fields are base64 strings (KMS plaintext/ciphertext, Kinesis data, Lambda payload/zip); failed calls return structured, self-correctable tool errors; never echo or log secrets, tokens, plaintext or credentials; the emulator must be running at the configured `AWS_ENDPOINT`.

Instructions are advisory context; clients may ignore or fail to inject them into prompts, so enforcement stays server-side (strict argument validation, read-only guard, structured error mapping). Always call `tools/list` before invoking tools.

## Tool naming

Deterministic namespaced names: `<service>_<normalized_operation_id>`, where `operationId` comes from the OpenAPI spec and is converted from camelCase/PascalCase to snake_case.

- `listBuckets` → `s3_list_buckets`
- `listObjectsV2` → `s3_list_objects_v2`
- `getBucketLifecycleConfiguration` → `s3_get_bucket_lifecycle_configuration`
- `getApis` (API Gateway v2) → `apigateway_get_apis`
- `getRestApis` (API Gateway v1) → `apigateway_get_rest_apis`
- `listTables` (DynamoDB) → `dynamodb_list_tables`

Registered services and prefixes:

| Service | Prefix | Tools |
|---|---|---|
| S3 | `s3_` | 27 |
| API Gateway (REST v1 + HTTP v2) | `apigateway_` | 53 |
| DynamoDB | `dynamodb_` | 16 |
| DynamoDB Streams | `dynamodbstreams_` | 4 |
| MSK | `msk_` | 5 |
| CloudFormation | `cloudformation_` | 6 |
| RDS | `rds_` | 7 |
| SNS | `sns_` | 8 |
| SSM | `ssm_` | 9 |
| ECS | `ecs_` | 17 |
| VPC | `vpc_` | 32 |
| IAM | `iam_` | 29 |
| EC2 | `ec2_` | 14 |
| CloudFront | `cloudfront_` | 10 |
| SQS | `sqs_` | 10 |
| Secrets Manager | `secretsmanager_` | 10 |
| CloudWatch Logs | `cloudwatchlogs_` | 10 |
| CloudWatch | `cloudwatch_` | 10 |
| Step Functions | `stepfunctions_` | 10 |
| Cognito | `cognito_` | 34 |
| SESv2 | `sesv2_` | 17 |
| Kinesis | `kinesis_` | 15 |
| Lambda | `lambda_` | 12 |
| KMS | `kms_` | 12 |
| ElastiCache | `elasticache_` | 12 |
| ECR | `ecr_` | 11 |
| OpenSearch | `opensearch_` | 10 |
| Firehose | `firehose_` | 11 |
| **Total** | | **421** (27 S3 + 125 batch 1 + 135 batch 2 + 123 batch 3 + 11 Firehose) across 28 service registrations |

MCP `serverInfo.version` is **1.20.1**, aligned with the OpenAPI `info.version` and release version (`pkg/proxy/internal/adapters/mcp/server.go` `ServerVersion`).

### DynamoDB Streams long tool names

The `dynamodb-streams.yaml` spec already prefixes its operationIds with `dynamodbStreams` (`dynamodbStreamsListStreams`, `dynamodbStreamsDescribeStream`, `dynamodbStreamsGetShardIterator`, `dynamodbStreamsGetRecords`). The service prefix `dynamodbstreams` is prepended, so the tool names repeat the word and are long by design:

- `dynamodbstreams_dynamodb_streams_list_streams`
- `dynamodbstreams_dynamodb_streams_describe_stream`
- `dynamodbstreams_dynamodb_streams_get_shard_iterator`
- `dynamodbstreams_dynamodb_streams_get_records`

All 4 DynamoDB Streams tools are read-only (`readOnlyHint: true`); the service has no write or destructive tools.

### Batch 2 naming and behavior quirks

- **VPC duplicated prefix**: `vpc.yaml` operationIds already start with `vpc` (`vpcDescribeVpcs`, ...). With the `vpc_` service prefix, tool names repeat it by design — e.g. `vpc_vpc_describe_vpcs`, `vpc_vpc_create_vpc`, `vpc_vpc_delete_vpc`.
- **Secrets Manager GET-style operation**: `getRandomPasswordGET` normalizes to `secretsmanager_get_random_password_get`.
- **CloudWatch legacy variant**: `cloudwatch_get_metric_data` (metric data queries) and `cloudwatch_get_metric_data_legacy` (POST-style `metricDataQueries` body) are distinct tools.
- **IAM combined operations**: `iam_list_policies_or_get_by_arn` lists managed policies or fetches one when `policyArn` is supplied (same pattern as `ssm_describe_parameters_or_batch_get`); `iam_update_access_key_status` activates or deactivates an access key.
- **IAM `iam_list_users_for_group`**: backed by `GetGroup` output and returns `{Users, IsTruncated, Marker}` (not `GetGroupUsers`).
- **Secrets Manager values**: `secretsmanager_get_secret_value` and `secretsmanager_create_secret` / `secretsmanager_put_secret_value` intentionally return/accept secret values; values are never written to logs or error text.

### Batch 3 naming and behavior quirks

- **Cognito mixed operationIds**: `cognito.yaml` combines `cognito*`-prefixed and bare operationIds. Prefixing with `cognito_` yields repeated names by design — `cognito_cognito_list_users`, `cognito_cognito_list_groups`, `cognito_cognito_create_group`, `cognito_cognito_get_group`, `cognito_cognito_delete_group`, `cognito_cognito_list_users_in_group`, `cognito_cognito_list_tags_for_resource`, `cognito_cognito_update_tags`.
- **Cognito auth ops mutating**: `cognito_initiate_auth`, `cognito_admin_initiate_auth`, and `cognito_respond_to_auth_challenge` are marked `write` (`readOnlyHint: false`), so `READ_ONLY_MODE=true` blocks them. Auth tokens and challenge responses are returned as structured JSON only, never logged.
- **ElastiCache port methods**: all 12 ElastiCache tools call real `ports.ElastiCachePort` methods (no stubs). Delete tools accept a generic `id` alias plus the specific `cacheClusterId` / `replicationGroupId` field — supply `id`, or the specific id field directly.
- **SESv2 stubs**: 4 operations return static HTTP-consistent results rather than calling the emulator: `sesv2_get_custom_verification_email_template`, `sesv2_list_dedicated_ip_pools` (`{"pools": []}`), `sesv2_get_dedicated_ip_pool`, `sesv2_get_dedicated_ip_pool_warmup_attributes`.
- **Base64 fields**: KMS (`plaintext`, `ciphertextBlob`, `generateDataKey`/`generateRandom` outputs), Kinesis (`data`, `records` payloads) and Lambda (`payload`, `zipFile`, invoke response) use base64 strings for binary data. Plaintext/secret values are never logged.
- **ECR tags and wildcards**: `ecr_list_tags_for_resource` and `ecr_update_tags` derive the resource ARN from `repositoryName` (`arn:aws:ecr:<region>:000000000000:repository/<name>`); `repositoryName` supports wildcard path semantics from the HTTP spec.
- **Kinesis getRecords**: `kinesis_get_records` requires a `shardIterator` from `kinesis_get_shard_iterator` (or a previous `getRecords` call).
- **OpenSearch tags**: `opensearch_list_tags`, `opensearch_add_tags`, `opensearch_remove_tags` take a resource `arn` (plus `tagList` / `tagKeys` where applicable), not a `domainName`.
- **Batch 3 pagination arguments**: Cognito `nextToken`/`maxResults` (plus `limit`/`paginationToken` on `cognito_cognito_list_users`); SESv2 `nextToken`/`pageSize`; Kinesis `limit`/`exclusiveStartStreamName`/`maxResults`/`nextToken`; Lambda `marker`/`maxItems`; KMS `limit`/`marker`; ElastiCache `marker`/`maxRecords`; ECR `nextToken`/`maxResults`; Firehose `limit`/`exclusiveStartDeliveryStreamName`/`exclusiveStartTagKey`. Negative limits/max items are rejected with `invalid arguments`.

### DynamoDB serialization

DynamoDB tools accept and return **plain JSON** values, not AWS `AttributeValue` maps, wherever an item, key, expression-attribute-values or exclusive-start-key is used:

| JSON input | DynamoDB attribute value |
|---|---|
| `"text"` | `S` |
| `42` / `1.5` | `N` (number literal; returned as string to preserve precision) |
| `true` / `false` | `BOOL` |
| `null` | `NULL` |
| `[1, 2]` | `L` |
| `{"a": "b"}` | `M` |

Tagged forms are also accepted for explicit types: `{"S": "text"}`, `{"N": "42"}`, `{"B": "<base64>"}`, `{"BOOL": true}`, `{"NULL": true}`, `{"SS": [...]}`, `{"NS": [...]}`, `{"BS": [...]}`, `{"L": [...]}`, `{"M": {...}}`.

Results return `item` / `items` / `attributes` decoded the same way: `S` → string, `N` → string, `B` → base64 string, `BOOL` → bool, `NULL` → `null`, sets → arrays, `L` → array, `M` → object.

### API Gateway v1 / v2 split

The 53 API Gateway tools cover both APIs. REST operations route to `ports.ProxyService.APIGateway()`; `/v2/apis` HTTP/WebSocket operations route to `ports.ProxyService.APIGatewayV2()`. Tool names disambiguate where the spec uses the same operationId twice (suffix `_v1` for REST, unsuffixed or `_v2` for HTTP):

| API | Prefix/pattern | Port |
|---|---|---|
| HTTP API v2 (`/v2/apis`, `apigatewayv2`) | `apigateway_get_apis`, `apigateway_create_api`, `apigateway_*_route*`, `apigateway_*_integration*`, `apigateway_*_stage*`, `apigateway_get_invoke_url_v2_get` | `ports.ProxyService.APIGatewayV2()` |
| REST API v1 (`/restapis`, `apigateway`) | `apigateway_get_rest_apis`, `apigateway_create_rest_api`, `apigateway_*_resource*`, `apigateway_put_method`, `apigateway_get_invoke_url_v1_get`, ... `*_v1` variants | `ports.ProxyService.APIGateway()` |

v1-only tools: `apigateway_get_rest_apis`, `apigateway_create_rest_api`, `apigateway_get_rest_api`, `apigateway_update_rest_api`, `apigateway_delete_rest_api`, `apigateway_get_resources`, `apigateway_create_resource`, `apigateway_get_resource`, `apigateway_delete_resource`, `apigateway_get_method`, `apigateway_put_method`, `apigateway_delete_method`, `apigateway_get_integration`, `apigateway_put_integration`, `apigateway_delete_integration_v1`, `apigateway_get_deployments`, `apigateway_create_deployment`, `apigateway_delete_deployment`, `apigateway_get_stages_v1`, `apigateway_create_stage_v1`, `apigateway_update_stage_v1`, `apigateway_delete_stage_v1`, `apigateway_list_authorizers_v1`, `apigateway_create_authorizer_v1`, `apigateway_get_authorizer_v1`, `apigateway_update_authorizer_v1`, `apigateway_delete_authorizer_v1`, `apigateway_import_rest_api`, `apigateway_get_invoke_url_v1_get`.

v2-only tools: `apigateway_get_apis`, `apigateway_create_api`, `apigateway_get_api`, `apigateway_delete_api`, `apigateway_get_routes`, `apigateway_create_route`, `apigateway_get_route`, `apigateway_update_route`, `apigateway_delete_route`, `apigateway_get_integrations`, `apigateway_create_integration`, `apigateway_update_integration`, `apigateway_delete_integration`, `apigateway_get_stages`, `apigateway_create_stage`, `apigateway_get_stage`, `apigateway_update_stage`, `apigateway_delete_stage`, `apigateway_list_authorizers`, `apigateway_create_authorizer`, `apigateway_get_authorizer`, `apigateway_update_authorizer`, `apigateway_delete_authorizer`, `apigateway_get_invoke_url_v2_get`.

Each tool has a typed JSON input schema (`type: "object"`, camelCase argument names), a description, an MCP title, and annotations:

- `readOnlyHint: true` for read operations (`read` in tool tables), `false` for mutating operations.
- `destructiveHint: true` for destructive operations (`destructive` in tool tables): every `delete`/`remove`/`unsubscribe`/`deregister`/`stop`/`updateTimeToLive` delete-or-replace tool across S3 and the 9 other services (for example `s3_delete_bucket`, `s3_put_bucket_policy`, `apigateway_delete_api`, `dynamodb_delete_item`, `ecs_stop_task`). Non-destructive mutating tools are marked `write`.

Call results are structured JSON (MCP `structuredContent` plus a JSON text content fallback). Errors are returned as MCP tool errors (`isError: true`).

Tool classification legend used below: `read` = `readOnlyHint: true`, `write` = mutating, `destructive` = mutating with `destructiveHint: true`.

## S3 tools (27)

All `operationId` values from `pkg/api/services/s3.yaml` are exposed:

### Read-only

| Tool | Operation | Required arguments |
|---|---|---|
| `s3_list_buckets` | `listBuckets` | none |
| `s3_head_bucket` | `headBucket` | `bucket` |
| `s3_list_objects_v2` | `listObjectsV2` | `bucket` (optional `prefix`, `delimiter`, `maxKeys`, `continuationToken`, `startAfter`, `encodingType`) |
| `s3_get_object` | `getObject` | `bucket`, `key` (optional `versionId`) |
| `s3_head_object` | `headObject` | `bucket`, `key` (optional `versionId`) |
| `s3_list_object_versions` | `listObjectVersions` | `bucket` (optional `prefix`, `delimiter`, `keyMarker`, `versionIdMarker`, `maxKeys`) |
| `s3_presign_get_object` | `presignGetObject` | `bucket`, `key` (optional `expiresSeconds`, default 3600) |
| `s3_get_bucket_versioning` | `getBucketVersioning` | `bucket` |
| `s3_get_bucket_encryption` | `getBucketEncryption` | `bucket` |
| `s3_get_bucket_tagging` | `getBucketTagging` | `bucket` |
| `s3_get_bucket_policy` | `getBucketPolicy` | `bucket` |
| `s3_get_public_access_block` | `getPublicAccessBlock` | `bucket` |
| `s3_get_bucket_notification_configuration` | `getBucketNotificationConfiguration` | `bucket` |
| `s3_get_bucket_lifecycle_configuration` | `getBucketLifecycleConfiguration` | `bucket` |

### Mutating

| Tool | Operation | Required arguments |
|---|---|---|
| `s3_create_bucket` | `createBucket` | `bucket` (optional `acl`, `region`) |
| `s3_delete_bucket` | `deleteBucket` | `bucket` (purges objects + versions first; optional `expectedBucketOwner`) |
| `s3_put_object` | `putObject` | `bucket`, `key`, `body` (optional `contentType`, `metadata`) |
| `s3_delete_object` | `deleteObject` | `bucket`, `key` (optional `versionId`) |
| `s3_presign_put_object` | `presignPutObject` | `bucket`, `key` (optional `expiresSeconds`) |
| `s3_put_bucket_versioning` | `putBucketVersioning` | `bucket`, `status` (`Enabled`/`Suspended`, optional `mfaDelete`) |
| `s3_put_bucket_encryption` | `putBucketEncryption` | `bucket`, `sseAlgorithm` (optional `kmsKeyId`, `bucketKeyEnabled`) |
| `s3_put_bucket_tagging` | `putBucketTagging` | `bucket`, `tags` (`[{key,value}]`) |
| `s3_put_bucket_policy` | `putBucketPolicy` | `bucket`, `policy` (JSON string) |
| `s3_put_public_access_block` | `putPublicAccessBlock` | `bucket` (optional `blockPublicAcls`, `ignorePublicAcls`, `blockPublicPolicy`, `restrictPublicBuckets`) |
| `s3_put_bucket_notification_configuration` | `putBucketNotificationConfiguration` | `bucket`, `configuration` (AWS `NotificationConfiguration` object) |
| `s3_put_bucket_lifecycle_configuration` | `putBucketLifecycleConfiguration` | `bucket`, `configuration` (AWS `BucketLifecycleConfiguration` object with `Rules`) |
| `s3_delete_bucket_lifecycle_configuration` | `deleteBucketLifecycleConfiguration` | `bucket` |

## API Gateway tools (53)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `apigateway_get_apis` | read | List API Gateway v2 HTTP/WebSocket APIs with pagination. |
| `apigateway_create_api` | write | Create an API Gateway v2 HTTP or WebSocket API. |
| `apigateway_get_api` | read | Get an API Gateway v2 API by ID. |
| `apigateway_delete_api` | destructive | Delete an API Gateway v2 API by ID. |
| `apigateway_get_routes` | read | List routes for an API Gateway v2 API. |
| `apigateway_create_route` | write | Create a route on an API Gateway v2 API. |
| `apigateway_get_route` | read | Get a route on an API Gateway v2 API. |
| `apigateway_update_route` | write | Update a route on an API Gateway v2 API. |
| `apigateway_delete_route` | destructive | Delete a route from an API Gateway v2 API. |
| `apigateway_get_integrations` | read | List integrations for an API Gateway v2 API. |
| `apigateway_create_integration` | write | Create an integration on an API Gateway v2 API. |
| `apigateway_update_integration` | write | Update an integration on an API Gateway v2 API. |
| `apigateway_delete_integration` | destructive | Delete an integration from an API Gateway v2 API. |
| `apigateway_get_stages` | read | List stages for an API Gateway v2 API. |
| `apigateway_create_stage` | write | Create a stage on an API Gateway v2 API. |
| `apigateway_get_stage` | read | Get a stage on an API Gateway v2 API. |
| `apigateway_update_stage` | write | Update a stage on an API Gateway v2 API. |
| `apigateway_delete_stage` | destructive | Delete a stage from an API Gateway v2 API. |
| `apigateway_list_authorizers` | read | List authorizers for an API Gateway v2 API. |
| `apigateway_create_authorizer` | write | Create an authorizer on an API Gateway v2 API. |
| `apigateway_get_authorizer` | read | Get an authorizer on an API Gateway v2 API. |
| `apigateway_update_authorizer` | write | Update an authorizer on an API Gateway v2 API. |
| `apigateway_delete_authorizer` | destructive | Delete an authorizer from an API Gateway v2 API. |
| `apigateway_get_invoke_url_v2_get` | read | Build the invoke URL for an API Gateway v2 API stage. |
| `apigateway_get_rest_apis` | read | List API Gateway REST APIs with optional limit and position. |
| `apigateway_create_rest_api` | write | Create an API Gateway REST API. |
| `apigateway_update_rest_api` | write | Update an API Gateway REST API name/description or patch operations. |
| `apigateway_get_rest_api` | read | Get an API Gateway REST API by ID. |
| `apigateway_delete_rest_api` | destructive | Delete an API Gateway REST API by ID. |
| `apigateway_import_rest_api` | write | Import a REST API from an OpenAPI definition body. |
| `apigateway_get_resources` | read | List resources for an API Gateway REST API. |
| `apigateway_create_resource` | write | Create a resource under an API Gateway REST API parent resource. |
| `apigateway_get_resource` | read | Get a resource on an API Gateway REST API. |
| `apigateway_delete_resource` | destructive | Delete a resource from an API Gateway REST API. |
| `apigateway_put_method` | write | Create or replace a method on a REST API resource. |
| `apigateway_get_method` | read | Get a method on a REST API resource. |
| `apigateway_delete_method` | destructive | Delete a method from a REST API resource. |
| `apigateway_put_integration` | write | Create or replace an integration on a REST API method. |
| `apigateway_get_integration` | read | Get an integration on a REST API method. |
| `apigateway_delete_integration_v1` | destructive | Delete an integration from a REST API method. |
| `apigateway_create_deployment` | write | Create a deployment for an API Gateway REST API. |
| `apigateway_get_deployments` | read | List deployments for an API Gateway REST API. |
| `apigateway_delete_deployment` | destructive | Delete a deployment from an API Gateway REST API. |
| `apigateway_create_stage_v1` | write | Create a stage on an API Gateway REST API. |
| `apigateway_get_stages_v1` | read | List stages for an API Gateway REST API. |
| `apigateway_update_stage_v1` | write | Update a stage on an API Gateway REST API. |
| `apigateway_delete_stage_v1` | destructive | Delete a stage from an API Gateway REST API. |
| `apigateway_list_authorizers_v1` | read | List authorizers for an API Gateway REST API. |
| `apigateway_create_authorizer_v1` | write | Create an authorizer on an API Gateway REST API. |
| `apigateway_get_authorizer_v1` | read | Get an authorizer on an API Gateway REST API. |
| `apigateway_update_authorizer_v1` | write | Update an authorizer on an API Gateway REST API. |
| `apigateway_delete_authorizer_v1` | destructive | Delete an authorizer from an API Gateway REST API. |
| `apigateway_get_invoke_url_v1_get` | read | Build the invoke URL for an API Gateway REST API stage. |

## DynamoDB tools (16)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `dynamodb_create_table` | write | Create a DynamoDB table with key schema and optional indexes. |
| `dynamodb_list_tables` | read | List DynamoDB tables with optional pagination. |
| `dynamodb_describe_table` | read | Describe a DynamoDB table by name. |
| `dynamodb_update_table` | write | Update a DynamoDB table's throughput, indexes or settings. |
| `dynamodb_delete_table` | destructive | Delete a DynamoDB table by name. |
| `dynamodb_put_item` | write | Create or replace a DynamoDB item. |
| `dynamodb_delete_item_by_body` | destructive | Delete a DynamoDB item identified by the Key in the request body. |
| `dynamodb_get_item` | read | Get a DynamoDB item by primary key. |
| `dynamodb_delete_item` | destructive | Delete a DynamoDB item by key. |
| `dynamodb_update_item` | write | Update an existing DynamoDB item or create it if absent. |
| `dynamodb_query_table` | read | Query DynamoDB items by key condition. |
| `dynamodb_scan_table` | read | Scan a DynamoDB table with optional filters. |
| `dynamodb_batch_write_item` | write | Batch write or delete items across DynamoDB tables. |
| `dynamodb_batch_get_item` | read | Batch get items from one or more DynamoDB tables. |
| `dynamodb_describe_time_to_live` | read | Describe TTL configuration for a DynamoDB table. |
| `dynamodb_update_time_to_live` | destructive | Enable or disable TTL on a DynamoDB table. |

## DynamoDB Streams tools (4)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `dynamodbstreams_dynamodb_streams_list_streams` | read | List DynamoDB Streams streams with optional table filter and pagination. |
| `dynamodbstreams_dynamodb_streams_describe_stream` | read | Describe a DynamoDB stream and its shards. |
| `dynamodbstreams_dynamodb_streams_get_shard_iterator` | read | Get a DynamoDB stream shard iterator for a shard. |
| `dynamodbstreams_dynamodb_streams_get_records` | read | Get records from a DynamoDB stream shard iterator. |

## MSK tools (5)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `msk_list_clusters_v2` | read | List MSK clusters (v2) with optional name/type filters and pagination. |
| `msk_create_cluster_v2` | write | Create an MSK cluster (v2) from a provisioned or serverless configuration. |
| `msk_describe_cluster_v2` | read | Describe a single MSK cluster (v2) by ARN. |
| `msk_delete_msk_cluster` | destructive | Delete an MSK cluster by ARN. |
| `msk_get_bootstrap_brokers` | read | Get the bootstrap broker endpoints for an MSK cluster. |

## CloudFormation tools (6)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `cloudformation_list_stacks` | read | List CloudFormation stacks with optional status filters and pagination. |
| `cloudformation_create_stack` | write | Create a CloudFormation stack from a template body or URL. |
| `cloudformation_describe_stacks` | read | Describe a CloudFormation stack and its outputs. |
| `cloudformation_delete_stack` | destructive | Delete a CloudFormation stack. |
| `cloudformation_get_template` | read | Get the template body of a CloudFormation stack. |
| `cloudformation_list_stack_resources` | read | List the resources in a CloudFormation stack. |

## RDS tools (7)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `rds_describe_db_instances` | read | List RDS DB instances with optional filters and pagination. |
| `rds_create_db_instance` | write | Create an RDS DB instance. |
| `rds_delete_db_instance` | destructive | Delete an RDS DB instance. |
| `rds_modify_db_instance` | write | Modify an RDS DB instance. |
| `rds_reboot_db_instance` | write | Reboot an RDS DB instance. |
| `rds_describe_db_subnet_groups` | read | List RDS DB subnet groups with optional pagination. |
| `rds_describe_db_engine_versions` | read | List RDS DB engine versions with optional filters and pagination. |

## SNS tools (8)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `sns_list_topics` | read | List SNS topics with optional pagination. |
| `sns_create_topic` | write | Create an SNS topic with optional attributes and tags. |
| `sns_delete_topic` | destructive | Delete an SNS topic by ARN. |
| `sns_subscribe` | write | Subscribe an endpoint to an SNS topic. |
| `sns_list_subscriptions` | read | List SNS subscriptions with optional pagination. |
| `sns_unsubscribe` | destructive | Delete an SNS subscription by ARN. |
| `sns_list_subscriptions_by_topic` | read | List SNS subscriptions for a topic. |
| `sns_publish` | write | Publish a message to an SNS topic, target ARN, or phone number. |

## SSM tools (9)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `ssm_describe_parameters_or_batch_get` | read | List SSM parameters, or batch-get parameters when names are supplied. |
| `ssm_put_parameter` | write | Create or update an SSM parameter. |
| `ssm_get_parameter` | read | Get an SSM parameter by name. |
| `ssm_delete_parameter` | destructive | Delete an SSM parameter by name. |
| `ssm_get_parameter_history` | read | Get version history for an SSM parameter. |
| `ssm_get_parameters_by_path` | read | Get SSM parameters under a path hierarchy. |
| `ssm_list_tags_for_resource_get` | read | List tags for an SSM resource. |
| `ssm_add_tags_to_resource` | write | Add tags to an SSM resource. |
| `ssm_remove_tags_from_resource` | destructive | Remove tags from an SSM resource by tag key. |

## ECS tools (17)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `ecs_list_clusters` | read | List ECS clusters with optional pagination. |
| `ecs_create_cluster` | write | Create an ECS cluster. |
| `ecs_describe_cluster` | read | Describe an ECS cluster by name or ARN. |
| `ecs_delete_cluster` | destructive | Delete an ECS cluster. |
| `ecs_list_task_definitions` | read | List ECS task definitions with optional filters and pagination. |
| `ecs_register_task_definition` | write | Register a new ECS task definition revision. |
| `ecs_describe_task_definition` | read | Describe an ECS task definition by ARN. |
| `ecs_deregister_task_definition` | destructive | Deregister an ECS task definition by ARN. |
| `ecs_list_task_definition_families` | read | List ECS task definition families with optional pagination. |
| `ecs_list_tasks` | read | List ECS tasks with optional filters and pagination. |
| `ecs_run_task` | write | Run an ECS task from a task definition. |
| `ecs_stop_task` | destructive | Stop a running ECS task. |
| `ecs_describe_task` | read | Describe an ECS task by ARN. |
| `ecs_list_services` | read | List ECS services with optional filters and pagination. |
| `ecs_create_service` | write | Create an ECS service. |
| `ecs_describe_service` | read | Describe an ECS service by name or ARN. |
| `ecs_delete_service` | destructive | Delete an ECS service. |

## VPC tools (32)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `vpc_vpc_describe_vpcs` | read | Describe VPCs with optional IDs, filters and pagination. |
| `vpc_vpc_describe_subnets` | read | Describe subnets with optional IDs, filters and pagination. |
| `vpc_vpc_describe_route_tables` | read | Describe route tables with optional IDs, filters and pagination. |
| `vpc_vpc_describe_internet_gateways` | read | Describe internet gateways with optional filters and pagination. |
| `vpc_vpc_describe_nat_gateways` | read | Describe NAT gateways with optional filters and pagination. |
| `vpc_vpc_describe_network_acls` | read | Describe network ACLs with optional filters and pagination. |
| `vpc_vpc_describe_flow_logs` | read | Describe VPC flow logs with optional filters and pagination. |
| `vpc_vpc_describe_elastic_ips` | read | Describe Elastic IP addresses. |
| `vpc_vpc_create_vpc` | write | Create a VPC with a CIDR block. |
| `vpc_vpc_create_subnet` | write | Create a subnet in a VPC. |
| `vpc_vpc_create_route_table` | write | Create a route table in a VPC. |
| `vpc_vpc_create_route` | write | Create a route in a route table. |
| `vpc_vpc_associate_route_table` | write | Associate a route table with a subnet. |
| `vpc_vpc_disassociate_route_table` | write | Disassociate a route table association. |
| `vpc_vpc_create_internet_gateway` | write | Create an internet gateway. |
| `vpc_vpc_attach_internet_gateway` | write | Attach an internet gateway to a VPC. |
| `vpc_vpc_detach_internet_gateway` | destructive | Detach an internet gateway from a VPC. |
| `vpc_vpc_create_nat_gateway` | write | Create a NAT gateway in a subnet. |
| `vpc_vpc_create_network_acl` | write | Create a network ACL in a VPC. |
| `vpc_vpc_create_network_acl_entry` | write | Create an entry in a network ACL. |
| `vpc_vpc_create_flow_logs` | write | Create VPC flow logs for resources. |
| `vpc_vpc_allocate_elastic_ip` | write | Allocate an Elastic IP address. |
| `vpc_vpc_delete_vpc` | destructive | Delete a VPC by ID. |
| `vpc_vpc_delete_subnet` | destructive | Delete a subnet by ID. |
| `vpc_vpc_delete_route_table` | destructive | Delete a route table by ID. |
| `vpc_vpc_delete_route` | destructive | Delete a route from a route table. |
| `vpc_vpc_delete_internet_gateway` | destructive | Delete an internet gateway by ID. |
| `vpc_vpc_delete_nat_gateway` | destructive | Delete a NAT gateway by ID. |
| `vpc_vpc_delete_network_acl` | destructive | Delete a network ACL by ID. |
| `vpc_vpc_delete_network_acl_entry` | destructive | Delete an entry from a network ACL. |
| `vpc_vpc_delete_flow_logs` | destructive | Delete VPC flow logs by ID. |
| `vpc_vpc_release_elastic_ip` | destructive | Release an Elastic IP address. |

## IAM tools (29)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `iam_list_users` | read | List IAM users with optional path prefix and pagination. |
| `iam_get_user` | read | Get an IAM user by name. |
| `iam_list_access_keys` | read | List access keys for an IAM user. |
| `iam_list_roles` | read | List IAM roles with optional path prefix and pagination. |
| `iam_get_role` | read | Get an IAM role by name. |
| `iam_list_attached_role_policies` | read | List managed policies attached to an IAM role. |
| `iam_get_role_policy` | read | Get an inline policy embedded in an IAM role. |
| `iam_list_role_policies` | read | List inline policy names for an IAM role. |
| `iam_list_policies_or_get_by_arn` | read | List IAM managed policies, or get one policy when policyArn is supplied. |
| `iam_list_groups` | read | List IAM groups with optional path prefix and pagination. |
| `iam_get_group` | read | Get an IAM group by name. |
| `iam_list_users_for_group` | read | List IAM users that belong to a group. |
| `iam_list_groups_for_user` | read | List IAM groups that a user belongs to. |
| `iam_list_user_policies` | read | List inline policy names for an IAM user. |
| `iam_create_user` | write | Create an IAM user. |
| `iam_create_access_key` | write | Create an access key for an IAM user. |
| `iam_update_access_key_status` | write | Activate or deactivate an IAM access key. |
| `iam_create_role` | write | Create an IAM role with a trust policy. |
| `iam_attach_role_policy` | write | Attach a managed policy to an IAM role. |
| `iam_create_policy` | write | Create a managed IAM policy. |
| `iam_create_group` | write | Create an IAM group. |
| `iam_add_user_to_group` | write | Add an IAM user to a group. |
| `iam_delete_user` | destructive | Delete an IAM user by name. |
| `iam_delete_access_key` | destructive | Delete an IAM access key. |
| `iam_delete_role` | destructive | Delete an IAM role by name. |
| `iam_detach_role_policy` | destructive | Detach a managed policy from an IAM role. |
| `iam_delete_policy` | destructive | Delete a managed IAM policy by ARN. |
| `iam_delete_group` | destructive | Delete an IAM group by name. |
| `iam_remove_user_from_group` | destructive | Remove an IAM user from a group. |

## EC2 tools (14)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `ec2_describe_instances` | read | Describe EC2 instances with optional filters and pagination. |
| `ec2_describe_instance` | read | Describe a single EC2 instance by ID. |
| `ec2_describe_key_pairs` | read | Describe EC2 key pairs. |
| `ec2_describe_security_groups` | read | Describe EC2 security groups. |
| `ec2_run_instance` | write | Launch EC2 instances. |
| `ec2_start_instance` | write | Start a stopped EC2 instance by ID. |
| `ec2_stop_instance` | destructive | Stop a running EC2 instance by ID. |
| `ec2_create_key_pair` | write | Create an EC2 key pair. |
| `ec2_import_key_pair` | write | Import a public key as an EC2 key pair. |
| `ec2_create_security_group` | write | Create an EC2 security group. |
| `ec2_authorize_security_group_ingress` | write | Authorize inbound rules on an EC2 security group. |
| `ec2_terminate_instance` | destructive | Terminate an EC2 instance by ID. |
| `ec2_delete_key_pair` | destructive | Delete an EC2 key pair by name. |
| `ec2_delete_security_group` | destructive | Delete an EC2 security group by ID. |

## CloudFront tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `cloudfront_list_distributions` | read | List CloudFront distributions. |
| `cloudfront_get_distribution` | read | Get a CloudFront distribution by ID. |
| `cloudfront_list_invalidations` | read | List invalidations for a CloudFront distribution. |
| `cloudfront_list_origin_access_controls` | read | List CloudFront origin access controls. |
| `cloudfront_create_distribution` | write | Create a CloudFront distribution from a simplified DTO. |
| `cloudfront_update_distribution` | write | Update a CloudFront distribution by ID. |
| `cloudfront_create_invalidation` | write | Create an invalidation for paths on a CloudFront distribution. |
| `cloudfront_create_origin_access_control` | write | Create a CloudFront origin access control. |
| `cloudfront_delete_distribution` | destructive | Disable and delete a CloudFront distribution by ID. |
| `cloudfront_delete_origin_access_control` | destructive | Delete a CloudFront origin access control by ID. |

## SQS tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `sqs_list_queues` | read | List SQS queues with optional name prefix and pagination. |
| `sqs_get_queue_url` | read | Get the URL for an SQS queue by name. |
| `sqs_get_queue_attributes` | read | Get attributes for an SQS queue by name or URL. |
| `sqs_receive_message` | read | Receive messages from an SQS queue by name or URL. |
| `sqs_create_queue` | write | Create a standard or FIFO SQS queue with optional attributes and tags. |
| `sqs_set_queue_attributes` | write | Set attributes on an SQS queue by name or URL. |
| `sqs_send_message` | write | Send a message to an SQS queue by name or URL. |
| `sqs_delete_queue` | destructive | Delete an SQS queue by name or URL. |
| `sqs_delete_message` | destructive | Delete a message from an SQS queue using its receipt handle. |
| `sqs_purge_queue` | destructive | Purge all messages from an SQS queue. |

## Secrets Manager tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `secretsmanager_list_secrets` | read | List Secrets Manager secrets with optional filters and pagination. |
| `secretsmanager_describe_secret` | read | Describe metadata and versions for a Secrets Manager secret. |
| `secretsmanager_get_secret_value` | read | Get the decrypted value of a Secrets Manager secret. |
| `secretsmanager_get_random_password_get` | read | Generate a random password with optional complexity rules. |
| `secretsmanager_create_secret` | write | Create a Secrets Manager secret with an optional string or binary value. |
| `secretsmanager_update_secret` | write | Update a Secrets Manager secret description or value. |
| `secretsmanager_restore_secret` | write | Restore a Secrets Manager secret scheduled for deletion. |
| `secretsmanager_rotate_secret` | write | Configure or trigger rotation for a Secrets Manager secret. |
| `secretsmanager_put_secret_value` | write | Store a new value version for a Secrets Manager secret. |
| `secretsmanager_delete_secret` | destructive | Delete or schedule deletion of a Secrets Manager secret. |

## CloudWatch Logs tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `cloudwatchlogs_describe_log_groups` | read | List CloudWatch log groups with optional name prefix and pagination. |
| `cloudwatchlogs_describe_log_streams` | read | List log streams in a CloudWatch log group. |
| `cloudwatchlogs_get_log_events` | read | Read events from a CloudWatch log stream. |
| `cloudwatchlogs_describe_metric_filters` | read | List metric filters for a CloudWatch log group. |
| `cloudwatchlogs_create_log_group` | write | Create a CloudWatch log group. |
| `cloudwatchlogs_put_retention_policy` | write | Set the retention period for a CloudWatch log group. |
| `cloudwatchlogs_create_log_stream` | write | Create a log stream in a CloudWatch log group. |
| `cloudwatchlogs_put_log_events` | write | Write a batch of events to a CloudWatch log stream. |
| `cloudwatchlogs_put_metric_filter` | write | Create or replace a metric filter on a CloudWatch log group. |
| `cloudwatchlogs_delete_log_group` | destructive | Delete a CloudWatch log group and its streams. |

## CloudWatch tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `cloudwatch_describe_alarms` | read | List CloudWatch alarms with optional filtering and pagination. |
| `cloudwatch_describe_alarm_history` | read | Get history for a CloudWatch alarm. |
| `cloudwatch_list_metrics` | read | List CloudWatch metrics with optional filtering. |
| `cloudwatch_get_metric_statistics` | read | Get statistics for a CloudWatch metric over a time range. |
| `cloudwatch_get_metric_data` | read | Get CloudWatch metric data for metric data queries. |
| `cloudwatch_get_metric_data_legacy` | read | Get CloudWatch metric data using a POST-style request body. |
| `cloudwatch_put_metric_alarm` | write | Create or update a CloudWatch metric alarm. |
| `cloudwatch_set_alarm_state` | write | Set the state of a CloudWatch alarm for testing. |
| `cloudwatch_put_metric_data` | write | Publish metric data points to CloudWatch. |
| `cloudwatch_delete_alarms` | destructive | Delete one or more CloudWatch alarms by name. |

## Step Functions tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `stepfunctions_list_state_machines` | read | List Step Functions state machines with optional pagination. |
| `stepfunctions_describe_state_machine` | read | Describe a Step Functions state machine by ARN. |
| `stepfunctions_list_executions` | read | List executions for a Step Functions state machine. |
| `stepfunctions_describe_execution` | read | Describe a Step Functions execution by ARN. |
| `stepfunctions_get_execution_history` | read | Get the event history of a Step Functions execution. |
| `stepfunctions_create_state_machine` | write | Create a Step Functions state machine from an Amazon States Language definition. |
| `stepfunctions_update_state_machine` | write | Update a Step Functions state machine definition or configuration. |
| `stepfunctions_start_execution` | write | Start a Step Functions state machine execution. |
| `stepfunctions_delete_state_machine` | destructive | Delete a Step Functions state machine by ARN. |
| `stepfunctions_stop_execution` | destructive | Stop a running Step Functions execution. |

## Cognito tools (34)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `cognito_list_user_pools` | read | List Cognito user pools with optional pagination. |
| `cognito_create_user_pool` | write | Create a Cognito user pool. |
| `cognito_describe_user_pool` | read | Describe a Cognito user pool by ID. |
| `cognito_delete_user_pool` | destructive | Delete a Cognito user pool by ID. |
| `cognito_update_user_pool` | write | Update Cognito user pool settings. |
| `cognito_cognito_list_users` | read | List users in a Cognito user pool with filter and pagination. |
| `cognito_admin_create_user` | write | Admin-create a user in a user pool. |
| `cognito_admin_get_user` | read | Admin-get a user by username from a user pool. |
| `cognito_admin_update_user_attributes` | write | Admin-update attributes of a user in a user pool. |
| `cognito_admin_delete_user` | destructive | Admin-delete a user from a user pool. |
| `cognito_cognito_list_groups` | read | List groups in a Cognito user pool. |
| `cognito_cognito_create_group` | write | Create a group in a Cognito user pool. |
| `cognito_cognito_get_group` | read | Get a group from a Cognito user pool. |
| `cognito_update_group` | write | Update a Cognito user pool group. |
| `cognito_cognito_delete_group` | destructive | Delete a group from a Cognito user pool. |
| `cognito_list_user_pool_clients` | read | List app clients for a Cognito user pool. |
| `cognito_create_user_pool_client` | write | Create an app client for a Cognito user pool. |
| `cognito_describe_user_pool_client` | read | Describe a Cognito user pool app client. |
| `cognito_update_user_pool_client` | write | Update a Cognito user pool app client. |
| `cognito_delete_user_pool_client` | destructive | Delete a Cognito user pool app client. |
| `cognito_admin_add_user_to_group` | write | Add a user to a Cognito user pool group. |
| `cognito_admin_list_groups_for_user` | read | List groups a Cognito user belongs to. |
| `cognito_admin_remove_user_from_group` | destructive | Remove a user from a Cognito user pool group. |
| `cognito_cognito_list_users_in_group` | read | List users in a Cognito user pool group. |
| `cognito_admin_set_user_password` | write | Set a user password as Cognito admin. |
| `cognito_list_resource_servers` | read | List resource servers for a Cognito user pool. |
| `cognito_create_resource_server` | write | Create a resource server in a Cognito user pool. |
| `cognito_describe_resource_server` | read | Describe a resource server in a Cognito user pool. |
| `cognito_delete_resource_server` | destructive | Delete a resource server from a Cognito user pool. |
| `cognito_cognito_list_tags_for_resource` | read | List tags on a Cognito user pool resource. |
| `cognito_cognito_update_tags` | write | Add or remove tags on a Cognito user pool resource. |
| `cognito_initiate_auth` | write | Initiate an authentication flow for a user pool app client. |
| `cognito_admin_initiate_auth` | write | Initiate an admin authentication flow (for example USER_PASSWORD_AUTH). |
| `cognito_respond_to_auth_challenge` | write | Respond to a Cognito authentication challenge. |

## SESv2 tools (17)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `sesv2_list_email_identities` | read | List SESv2 email identities with pagination. |
| `sesv2_create_email_identity` | write | Create an SESv2 email identity. |
| `sesv2_get_email_identity` | read | Get an SESv2 email identity. |
| `sesv2_delete_email_identity` | destructive | Delete an SESv2 email identity. |
| `sesv2_send_email` | write | Send an email via SESv2 (destination and content objects). |
| `sesv2_send_bulk_email` | write | Send bulk email via SESv2 (defaultContent and bulkEmailEntries). |
| `sesv2_list_email_templates` | read | List SESv2 email templates with pagination. |
| `sesv2_create_email_template` | write | Create an SESv2 email template. |
| `sesv2_get_email_template` | read | Get an SESv2 email template by name. |
| `sesv2_update_email_template` | write | Update an SESv2 email template. |
| `sesv2_delete_email_template` | destructive | Delete an SESv2 email template. |
| `sesv2_list_custom_verification_email_templates` | read | List custom verification email templates (static stub). |
| `sesv2_get_custom_verification_email_template` | read | Get a custom verification email template (static stub). |
| `sesv2_list_dedicated_ip_pools` | read | List dedicated IP pools (static stub returning empty pools). |
| `sesv2_get_dedicated_ip_pool` | read | Get a dedicated IP pool (static stub). |
| `sesv2_get_dedicated_ip_pool_warmup_attributes` | read | Get dedicated IP pool warmup attributes (static stub). |
| `sesv2_list_suppressed_destinations` | read | List SESv2 suppressed destinations. |

## Kinesis tools (15)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `kinesis_list_streams` | read | List Kinesis streams with optional pagination. |
| `kinesis_create_stream` | write | Create a Kinesis stream with a shard count. |
| `kinesis_delete_stream` | destructive | Delete a Kinesis stream. |
| `kinesis_describe_stream` | read | Describe a Kinesis stream and its shards. |
| `kinesis_describe_stream_summary` | read | Get a Kinesis stream summary. |
| `kinesis_list_shards` | read | List shards for a Kinesis stream with optional pagination. |
| `kinesis_get_shard_iterator` | read | Get a shard iterator for reading records. |
| `kinesis_get_records` | read | Get records using a shardIterator. |
| `kinesis_put_record` | write | Put a single base64-encoded record with a partition key. |
| `kinesis_put_records` | write | Put a batch of base64-encoded records into a stream. |
| `kinesis_merge_shards` | write | Merge two adjacent Kinesis shards. |
| `kinesis_split_shard` | write | Split a Kinesis shard at a new starting hash key. |
| `kinesis_update_shard_count` | write | Update the target shard count of a stream. |
| `kinesis_enable_enhanced_monitoring` | write | Enable enhanced shard-level monitoring. |
| `kinesis_disable_enhanced_monitoring` | write | Disable enhanced shard-level monitoring. |

## Lambda tools (12)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `lambda_list_functions` | read | List Lambda functions with optional pagination. |
| `lambda_create_function` | write | Create a Lambda function from runtime, role, handler and code. |
| `lambda_get_function` | read | Get a Lambda function configuration and code location. |
| `lambda_delete_function` | destructive | Delete a Lambda function. |
| `lambda_invoke_function` | write | Invoke a Lambda function with optional base64 payload. |
| `lambda_update_function_configuration` | write | Update a Lambda function configuration. |
| `lambda_update_function_code` | write | Update a Lambda function code package. |
| `lambda_get_function_configuration` | read | Get configuration for a Lambda function. |
| `lambda_list_event_source_mappings` | read | List Lambda event source mappings with optional pagination. |
| `lambda_create_event_source_mapping` | write | Create a Lambda event source mapping. |
| `lambda_get_event_source_mapping` | read | Get a Lambda event source mapping by UUID. |
| `lambda_delete_event_source_mapping` | destructive | Delete a Lambda event source mapping by UUID. |

## KMS tools (12)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `kms_list_keys` | read | List KMS keys with optional pagination. |
| `kms_create_key` | write | Create a KMS key. |
| `kms_describe_key` | read | Describe a KMS key by ID or alias. |
| `kms_get_key_policy` | read | Get the key policy for a KMS key. |
| `kms_enable_key` | write | Enable a disabled KMS key. |
| `kms_disable_key` | write | Disable a KMS key. |
| `kms_schedule_key_deletion` | destructive | Schedule deletion of a KMS key. |
| `kms_delete_alias` | destructive | Delete a KMS alias. |
| `kms_encrypt` | write | Encrypt base64 plaintext with a KMS key. |
| `kms_decrypt` | write | Decrypt a base64 ciphertext blob. |
| `kms_generate_data_key` | write | Generate a base64 data key for a KMS key. |
| `kms_generate_random` | write | Generate base64 random bytes. |

## ElastiCache tools (12)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `elasticache_describe_cache_clusters` | read | Describe ElastiCache cache clusters with optional filters and pagination. |
| `elasticache_create_cache_cluster` | write | Create an ElastiCache cache cluster. |
| `elasticache_delete_cache_cluster` | destructive | Delete an ElastiCache cache cluster (accepts id or cacheClusterId). |
| `elasticache_describe_replication_groups` | read | Describe ElastiCache replication groups with optional pagination. |
| `elasticache_create_replication_group` | write | Create an ElastiCache replication group. |
| `elasticache_delete_replication_group` | destructive | Delete an ElastiCache replication group (accepts id or replicationGroupId). |
| `elasticache_describe_cache_parameter_groups` | read | Describe cache parameter groups with optional pagination. |
| `elasticache_describe_cache_parameters` | read | Describe parameters in a cache parameter group. |
| `elasticache_describe_cache_subnet_groups` | read | Describe cache subnet groups with optional pagination. |
| `elasticache_describe_cache_security_groups` | read | Describe cache security groups with optional pagination. |
| `elasticache_describe_snapshots` | read | Describe ElastiCache snapshots with optional filters and pagination. |
| `elasticache_describe_update_actions` | read | Describe ElastiCache service update actions with optional filters and pagination. |

## ECR tools (11)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `ecr_describe_repositories` | read | Describe ECR repositories with optional name filters and pagination. |
| `ecr_create_repository` | write | Create an ECR repository. |
| `ecr_describe_repository` | read | Describe a single ECR repository. |
| `ecr_delete_repository` | destructive | Delete an ECR repository. |
| `ecr_get_authorization_token` | read | Get an ECR registry authorization token. |
| `ecr_list_images` | read | List images in an ECR repository with optional pagination. |
| `ecr_describe_images` | read | Describe images in an ECR repository. |
| `ecr_batch_get_image` | read | Batch get images from an ECR repository. |
| `ecr_batch_delete_image` | destructive | Batch delete image IDs from an ECR repository. |
| `ecr_list_tags_for_resource` | read | List tags for an ECR repository ARN derived from repositoryName. |
| `ecr_update_tags` | write | Add or remove tags for an ECR repository ARN derived from repositoryName. |

## OpenSearch tools (10)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `opensearch_list_domain_names` | read | List OpenSearch domain names with optional engineType filter. |
| `opensearch_create_domain` | write | Create an OpenSearch domain. |
| `opensearch_describe_domain` | read | Describe an OpenSearch domain. |
| `opensearch_delete_domain` | destructive | Delete an OpenSearch domain. |
| `opensearch_update_domain_config` | write | Update an OpenSearch domain configuration. |
| `opensearch_describe_domain_config` | read | Describe an OpenSearch domain configuration. |
| `opensearch_list_tags` | read | List tags for an OpenSearch resource ARN. |
| `opensearch_add_tags` | write | Add tags to an OpenSearch resource ARN. |
| `opensearch_remove_tags` | destructive | Remove tag keys from an OpenSearch resource ARN. |
| `opensearch_get_compatible_versions` | read | Get OpenSearch engine versions compatible with a domain. |

## Firehose tools (11)

| Tool | Access (read/write/destructive) | Purpose |
|---|---|---|
| `firehose_list_delivery_streams` | read | List delivery streams with optional type filter and pagination. |
| `firehose_create_delivery_stream` | write | Create a delivery stream with an S3 destination, encryption and tags. |
| `firehose_describe_delivery_stream` | read | Describe a delivery stream: status, destination, encryption and tags. |
| `firehose_delete_delivery_stream` | destructive | Delete a delivery stream and discard buffered records. |
| `firehose_update_destination` | write | Update the S3 destination of a delivery stream. |
| `firehose_start_delivery_stream_encryption` | write | Enable server-side encryption for a delivery stream. |
| `firehose_stop_delivery_stream_encryption` | write | Disable server-side encryption for a delivery stream. |
| `firehose_list_tags_for_delivery_stream` | read | List tags for a delivery stream with optional pagination. |
| `firehose_tag_delivery_stream` | write | Add or overwrite tags on a delivery stream. |
| `firehose_untag_delivery_stream` | destructive | Remove tag keys from a delivery stream. |
| `firehose_put_delivery_stream_record` | write | Write a single base64-encoded record to a delivery stream. |

## Binary outputs

`s3_get_object` never returns raw object bytes. It returns object metadata plus a short-lived presigned GET URL:

```json
{
  "bucket": "my-bucket",
  "key": "file.bin",
  "contentType": "application/octet-stream",
  "contentLength": 16,
  "etag": "\"abc\"",
  "lastModified": "2026-12-24T00:00:00Z",
  "metadata": {},
  "presignedUrl": "http://localhost:4566/my-bucket/file.bin?...",
  "expiresInSeconds": 3600,
  "bodyOmitted": true
}
```

Use `s3_head_object` for metadata only, or `s3_presign_get_object` for a URL without a metadata lookup.

## Read-only mode

When `READ_ONLY_MODE=true`, every mutating tool across all 28 services (including `s3_presign_put_object`, batch-2 writes/destructives such as `vpc_vpc_create_vpc`, `iam_delete_user`, `sqs_send_message`, `secretsmanager_put_secret_value`, `cloudwatchlogs_delete_log_group`, `cloudwatch_put_metric_alarm`, `stepfunctions_start_execution`, batch-3 writes/destructives such as `cognito_admin_initiate_auth`, `cognito_delete_user_pool`, `lambda_invoke_function`, `kms_schedule_key_deletion`, `kinesis_create_stream`, `ecr_batch_delete_image`, `opensearch_remove_tags`, `sesv2_send_email`, and Firehose writes/destructives `firehose_put_delivery_stream_record`, `firehose_delete_delivery_stream`, `firehose_tag_delivery_stream`, `firehose_untag_delivery_stream`, `firehose_create_delivery_stream`, `firehose_update_destination`, `firehose_start_delivery_stream_encryption`, `firehose_stop_delivery_stream_encryption`) is rejected before touching the emulator. Read-only tools still work.

Read-only denial is an MCP tool error result:

```json
{
  "content": [
    {
      "type": "text",
      "text": "tool \"s3_create_bucket\": blocked: server is in read-only mode (READ_ONLY_MODE=true)"
    }
  ],
  "isError": true
}
```

General error shape: `tool "<name>": blocked: server is in read-only mode (READ_ONLY_MODE=true)`.

Other error shapes:

- Invalid arguments: `tool "s3_get_object": invalid arguments: key is required`
- Unknown field: `tool "s3_list_buckets": invalid arguments: json: unknown field "bogus"`
- Upstream AWS/SDK error: `tool "s3_list_buckets": AccessDenied: denied by emulator`

## Sample calls

Arguments are camelCase JSON objects.

```json
// s3_list_buckets
{}

// s3_create_bucket
{"bucket": "my-bucket"}

// s3_list_objects_v2
{"bucket": "my-bucket", "prefix": "logs/", "maxKeys": 25, "continuationToken": "..."}

// s3_put_object
{"bucket": "my-bucket", "key": "hello.txt", "body": "hello", "contentType": "text/plain"}

// s3_get_object
{"bucket": "my-bucket", "key": "hello.txt"}

// s3_delete_object
{"bucket": "my-bucket", "key": "hello.txt"}

// s3_delete_bucket
{"bucket": "my-bucket"}

// s3_put_bucket_versioning
{"bucket": "my-bucket", "status": "Enabled"}

// s3_put_bucket_tagging
{"bucket": "my-bucket", "tags": [{"key": "env", "value": "dev"}]}

// s3_put_bucket_lifecycle_configuration
{"bucket": "my-bucket", "configuration": {"Rules": [{"ID": "expire-logs", "Status": "Enabled", "Filter": {"Prefix": "logs/"}, "Expiration": {"Days": 30}}]}}
```

### Additional service tools (read + write)

```json
// apigateway_get_apis
{}

// apigateway_create_api
{"name": "n", "protocolType": "HTTP"}

// apigateway_get_rest_apis
{}

// apigateway_create_rest_api
{"name": "n"}

// dynamodb_list_tables
{}

// dynamodb_put_item
{"tableName": "t", "item": {"pk": "1"}}

// dynamodbstreams_dynamodb_streams_list_streams
{}

// dynamodbstreams_dynamodb_streams_get_records (read-only service; no writes)
{"shardIterator": "..."}

// msk_list_clusters_v2
{}

// msk_create_cluster_v2
{"clusterName": "c"}

// cloudformation_list_stacks
{}

// cloudformation_create_stack
{"stackName": "s"}

// rds_describe_db_instances
{}

// rds_create_db_instance
{"dbInstanceIdentifier": "i", "dbInstanceClass": "db.t3.micro", "engine": "postgres"}

// sns_list_topics
{}

// sns_publish
{"message": "hi", "topicArn": "arn"}

// ssm_get_parameter
{"parameterName": "/a"}

// ssm_put_parameter
{"name": "/a", "value": "v", "type": "String"}

// ecs_list_clusters
{}

// ecs_run_task
{"taskDefinition": "fam", "cluster": "c"}
```

### Batch 2 service tools (read + write)

```json
// vpc_vpc_describe_vpcs
{"nextToken": "tok", "maxResults": 5}

// vpc_vpc_create_vpc
{"cidrBlock": "10.0.0.0/16"}

// iam_list_users
{}

// iam_create_user
{"userName": "test-mcp-user"}

// iam_list_policies_or_get_by_arn
{"marker": "m", "maxItems": 10}

// iam_list_users_for_group
{"groupName": "test-mcp-group"}

// ec2_describe_instances
{"nextToken": "tok", "maxResults": 5}

// ec2_run_instance
{"imageId": "ami-12345678"}

// cloudfront_list_distributions
{"marker": "m", "maxItems": 10}

// cloudfront_create_invalidation
{"distributionId": "E123", "paths": ["/index.html"]}

// sqs_list_queues
{"nextToken": "tok", "maxResults": 5}

// sqs_create_queue
{"queueName": "test-q"}

// secretsmanager_get_random_password_get
{"passwordLength": 20}

// secretsmanager_create_secret
{"name": "test-mcp-secret", "secretString": "s3cr3t"}

// cloudwatchlogs_describe_log_groups
{"nextToken": "tok", "limit": 10}

// cloudwatchlogs_create_log_group
{"logGroupName": "test-mcp-logs"}

// cloudwatch_get_metric_data_legacy
{"metricDataQueries": [{"id": "m1", "expression": "m1"}]}

// cloudwatch_put_metric_data
{"namespace": "MyDevStack", "metricData": [{"MetricName": "Test", "Value": 1}]}

// stepfunctions_list_state_machines
{"maxResults": 5, "nextToken": "tok"}

// stepfunctions_start_execution
{"stateMachineArn": "arn:aws:states:us-east-1:000000000000:stateMachine:test"}
```

### Batch 3 service tools (read + write)

```json
// cognito_list_user_pools
{"nextToken": "tok", "maxResults": 10}

// cognito_admin_initiate_auth
{"userPoolId": "x", "clientId": "y", "authFlow": "USER_PASSWORD_AUTH", "authParameters": {"USERNAME": "u", "PASSWORD": "p"}}

// cognito_cognito_list_users
{"userPoolId": "x", "limit": 10, "paginationToken": "tok"}

// sesv2_list_email_identities
{"nextToken": "tok", "pageSize": 10}

// sesv2_send_email
{"fromEmailAddress": "sender@example.com", "destination": {"ToAddresses": ["to@example.com"]}, "content": {"Simple": {"Subject": {"Data": "hi"}, "Body": {"Text": {"Data": "hello"}}}}}

// kinesis_describe_stream
{"streamName": "x"}

// kinesis_create_stream
{"streamName": "x", "shardCount": 1}

// kinesis_get_shard_iterator
{"streamName": "x", "shardId": "shardId-000000000000", "shardIteratorType": "LATEST"}

// lambda_list_functions
{"marker": "m", "maxItems": 10}

// lambda_invoke_function
{"functionName": "x", "payload": "<base64>"}

// lambda_create_function
{"functionName": "x", "runtime": "nodejs20.x", "role": "arn:aws:iam::000000000000:role/lambda", "handler": "index.handler", "code": {"ZipFile": "<base64>"}}

// kms_list_keys
{"limit": 10, "marker": "m"}

// kms_decrypt
{"ciphertextBlob": "<base64>"}

// kms_encrypt
{"keyId": "alias/x", "plaintext": "<base64>"}

// elasticache_describe_cache_clusters
{"cacheClusterId": "cc1", "maxRecords": 5}

// elasticache_create_cache_cluster
{"cacheClusterId": "cc1", "numCacheNodes": 1, "cacheNodeType": "cache.t3.micro", "engine": "redis"}

// ecr_describe_repositories
{"nextToken": "tok", "maxResults": 5}

// ecr_create_repository
{"repositoryName": "x"}

// opensearch_list_domain_names
{"engineType": "OpenSearch"}

// opensearch_create_domain
{"domainName": "x", "engineVersion": "OpenSearch_2.11"}
```

### Pagination

```json
// apigateway_get_apis
{"maxResults": 10, "nextToken": "tok"}

// dynamodb_list_tables
{"limit": 25, "exclusiveStartTableName": "t"}

// ecs_list_clusters
{"maxResults": 25, "nextToken": "tok"}

// ssm_describe_parameters_or_batch_get
{"maxResults": 10, "nextToken": "tok"}

// rds_describe_db_instances
{"maxRecords": 10, "marker": "m"}

// cloudformation_list_stacks
{"nextToken": "tok"}

// msk_list_clusters_v2
{"maxResults": 10, "nextToken": "tok"}

// Batch 2: nextToken / maxResults
// vpc_vpc_describe_vpcs
{"nextToken": "tok", "maxResults": 5}

// ec2_describe_instances
{"nextToken": "tok", "maxResults": 5}

// sqs_list_queues
{"nextToken": "tok", "maxResults": 5}

// secretsmanager_list_secrets
{"nextToken": "tok", "maxResults": 10}

// stepfunctions_list_state_machines
{"nextToken": "tok", "maxResults": 5}

// CloudWatch Logs: limit / nextToken
// cloudwatchlogs_describe_log_groups
{"nextToken": "tok", "limit": 10}

// cloudwatchlogs_get_log_events
{"logGroupName": "g", "logStreamName": "s", "limit": 10, "nextToken": "tok"}

// IAM / CloudFront: marker / maxItems
// iam_list_policies_or_get_by_arn
{"marker": "m", "maxItems": 10}

// iam_list_users
{"marker": "m", "maxItems": 10}

// cloudfront_list_distributions
{"marker": "m", "maxItems": 10}

// CloudWatch alarms: maxRecords / nextToken
// cloudwatch_describe_alarms
{"maxRecords": 10, "nextToken": "tok"}

// cloudwatch_describe_alarm_history
{"alarmName": "a", "maxRecords": 10, "nextToken": "tok"}

// Batch 3: nextToken / maxResults (Cognito, SESv2, ECR)
// cognito_list_user_pools
{"nextToken": "tok", "maxResults": 10}

// cognito_cognito_list_users
{"userPoolId": "x", "limit": 10, "paginationToken": "tok"}

// sesv2_list_email_identities
{"nextToken": "tok", "pageSize": 10}

// ecr_list_images
{"repositoryName": "x", "nextToken": "tok", "maxResults": 10}

// Kinesis: limit / exclusiveStartStreamName / maxResults / nextToken
// kinesis_list_streams
{"limit": 10, "exclusiveStartStreamName": "x"}

// kinesis_list_shards
{"streamName": "x", "maxResults": 10, "nextToken": "tok"}

// Lambda / KMS: marker / maxItems or limit / marker
// lambda_list_functions
{"marker": "m", "maxItems": 10}

// kms_list_keys
{"limit": 10, "marker": "m"}

// ElastiCache: marker / maxRecords
// elasticache_describe_cache_clusters
{"marker": "m", "maxRecords": 10}
```

## Architecture

- `pkg/proxy/internal/mcp/service.go` — transport-agnostic registry, argument validation, read-only guard, error mapping.
- `pkg/proxy/internal/mcp/s3.go` — S3 tool specs + handlers (depends only on `ports.ProxyService`).
- `pkg/proxy/internal/adapters/mcp/server.go` — Streamable HTTP server, lifecycle, tool registration, result rendering.
- `pkg/proxy/internal/adapters/mcp/s3.go` — S3 typed schemas + annotations; delegates to `internal/mcp`.
- `pkg/proxy/internal/application/app.go` — wiring into the existing errgroup; `RunMCP` shutdown pattern.
- Flat per-service pattern: one `pkg/proxy/internal/mcp/<service>.go` (tool specs + handlers) and one `pkg/proxy/internal/adapters/mcp/<service>.go` (typed schemas) per service, no per-service subfolders; shared `service.go` / `server.go` stay generic. Batch 2 adds `vpc.go`, `iam.go`, `ec2.go`, `cloudfront.go`, `sqs.go`, `secretsmanager.go`, `cloudwatchlogs.go`, `cloudwatch.go`, `stepfunctions.go`; batch 3 adds `cognito.go`, `lambda.go`, `kms.go`, `elasticache.go`, `kinesis.go`, `ecr.go`, `opensearch.go`, `sesv2.go`, with matching adapter files; B-37 adds `firehose.go` in both packages.
- `pkg/proxy/internal/application/mcp_registrations.go` holds the single `mcpServiceRegistrations` slice (28 entries, S3 first); `pkg/proxy/internal/mcp/service_coverage_test.go` and `pkg/proxy/internal/adapters/mcp/registration_test.go` guard exact spec-to-tool parity and the 421-tool global total.
- `pkg/proxy/internal/adapters/mcp/server.go` defines `ServerVersion = "1.20.1"` (MCP `serverInfo.version`), aligned with OpenAPI `info.version` and the release version.
