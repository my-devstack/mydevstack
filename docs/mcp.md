# MCP Server

MyDevStack proxy exposes its AWS-emulator operations as **MCP (Model Context Protocol) tools** over **Streamable HTTP**.

## Endpoint

| Setting | Default | Notes |
|---|---|---|
| `MCP_ENABLED` | `true` | `false` disables the MCP server; the HTTP proxy keeps running. |
| `MCP_HOST` | `127.0.0.1:8082` | Single `host:port` string (no `MCP_PORT`). |
| Endpoint path | `/mcp` | Full URL: `http://127.0.0.1:8082/mcp`. |

Bind address follows `MCP_HOST`; `127.0.0.1:8082` and `0.0.0.0:8082` are both valid. Invalid values (missing port, non-numeric port, out-of-range port, empty host) fail startup with `invalid mcp.host "<value>": ...`.

If the bind fails, the proxy aborts with `mcp server: listen on <host:port>: ...` (fail-fast, not a half-started process). Graceful shutdown closes MCP sessions and the HTTP server on SIGTERM/SIGINT.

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

Transport: **Streamable HTTP** (JSON-RPC over HTTP POST with optional SSE responses), default MCP protocol via `github.com/mark3labs/mcp-go/mcp` + `server.NewStreamableHTTPServer`.

Any MCP client that supports Streamable HTTP works (MCP Inspector, Claude Desktop with an `mcpServers` HTTP entry, or the mcp-go client). Example client configuration:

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

mcp-go client snippet:

```go
tr, err := transport.NewStreamableHTTP("http://127.0.0.1:8082/mcp")
if err != nil { /* handle */ }
c := client.NewClient(tr)
if err := c.Start(ctx); err != nil { /* handle */ }
initReq := mcp.InitializeRequest{}
initReq.Params.ClientInfo = mcp.Implementation{Name: "my-client", Version: "1.0.0"}
if _, err := c.Initialize(ctx, initReq); err != nil { /* handle */ }

tools, err := c.ListTools(ctx, mcp.ListToolsRequest{})

callReq := mcp.CallToolRequest{}
callReq.Params.Name = "s3_list_buckets"
callReq.Params.Arguments = map[string]any{}
res, err := c.CallTool(ctx, callReq)
```

Startup log line prints the endpoint: `MCP server: http://127.0.0.1:8082/mcp (Streamable HTTP)` and `MCP server listening on http://127.0.0.1:8082/mcp`.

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
| **Total** | | **152** (27 S3 + 125 across 9 services) |

### DynamoDB Streams long tool names

The `dynamodb-streams.yaml` spec already prefixes its operationIds with `dynamodbStreams` (`dynamodbStreamsListStreams`, `dynamodbStreamsDescribeStream`, `dynamodbStreamsGetShardIterator`, `dynamodbStreamsGetRecords`). The service prefix `dynamodbstreams` is prepended, so the tool names repeat the word and are long by design:

- `dynamodbstreams_dynamodb_streams_list_streams`
- `dynamodbstreams_dynamodb_streams_describe_stream`
- `dynamodbstreams_dynamodb_streams_get_shard_iterator`
- `dynamodbstreams_dynamodb_streams_get_records`

All 4 DynamoDB Streams tools are read-only (`readOnlyHint: true`); the service has no write or destructive tools.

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

When `READ_ONLY_MODE=true`, every mutating tool (including `s3_presign_put_object`) is rejected before touching the emulator. Read-only tools still work.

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
```

## Architecture

- `pkg/proxy/internal/mcp/service.go` — transport-agnostic registry, argument validation, read-only guard, error mapping.
- `pkg/proxy/internal/mcp/s3.go` — S3 tool specs + handlers (depends only on `ports.ProxyService`).
- `pkg/proxy/internal/adapters/mcp/server.go` — Streamable HTTP server, lifecycle, tool registration, result rendering.
- `pkg/proxy/internal/adapters/mcp/s3.go` — S3 typed schemas + annotations; delegates to `internal/mcp`.
- `pkg/proxy/internal/application/app.go` — wiring into the existing errgroup; `RunMCP` shutdown pattern.
