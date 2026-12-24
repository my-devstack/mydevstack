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

Each tool has a typed JSON input schema (`type: "object"`, camelCase argument names), a description, an MCP title, and annotations:

- `readOnlyHint: true` for read operations, `false` for mutating operations.
- `destructiveHint: true` for delete/replace operations (`s3_delete_bucket`, `s3_delete_object`, `s3_delete_bucket_lifecycle_configuration`, `s3_put_bucket_tagging`, `s3_put_bucket_policy`, `s3_put_public_access_block`, `s3_put_bucket_notification_configuration`, `s3_put_bucket_lifecycle_configuration`).

Call results are structured JSON (MCP `structuredContent` plus a JSON text content fallback). Errors are returned as MCP tool errors (`isError: true`).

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

When `READ_ONLY_MODE=true`, every mutating S3 tool (including `s3_presign_put_object`) is rejected before touching the emulator. Read-only tools still work.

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

Error text shape: `tool "<tool_name>": blocked: server is in read-only mode (READ_ONLY_MODE=true)`.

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

## Architecture

- `pkg/proxy/internal/mcp/service.go` — transport-agnostic registry, argument validation, read-only guard, error mapping.
- `pkg/proxy/internal/mcp/s3.go` — S3 tool specs + handlers (depends only on `ports.ProxyService`).
- `pkg/proxy/internal/adapters/mcp/server.go` — Streamable HTTP server, lifecycle, tool registration, result rendering.
- `pkg/proxy/internal/adapters/mcp/s3.go` — S3 typed schemas + annotations; delegates to `internal/mcp`.
- `pkg/proxy/internal/application/app.go` — wiring into the existing errgroup; `RunMCP` shutdown pattern.
