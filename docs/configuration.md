# Configuration

MyDevStack reads configuration from three sources in this order (later wins):

1. **Defaults** — compiled into the proxy binary.
2. **Config file** — YAML file pointed to by `CONFIG_FILE` (optional). Supports `${VAR}` placeholders substituted from the environment.
3. **Environment variables** — override both file and defaults.

The proxy is the only process that reads `config.yaml` / env vars. The UI is a static SPA and reads its backend URL from a build-time env var or a runtime `window.__MYDEVSTACK__` object injected by the container.

## Environment variables

| Variable | Default | Effect |
|---|---|---|
| `CONFIG_FILE` | _(unset)_ | Absolute path to a YAML config file. If set and the file exists, it is loaded first. Missing file is silently ignored. |
| `PROXY_PORT` | `8081` | Port the Go proxy listens on. |
| `AWS_ENDPOINT` | `http://localhost:4566` | AWS emulator endpoint (LocalStack / FloCi / MiniStack). |
| `AWS_ACCESS_KEY` | `test` | AWS access key forwarded to the emulator. |
| `AWS_SECRET_KEY` | `test` | AWS secret key forwarded to the emulator. |
| `EMULATOR` | _(empty)_ | Emulator flavor identifier (used by `/health` and UI banner). |
| `SERVICE_PATTERN` | _(unset)_ | Optional filter over service paths. |
| `GITHUB_REPO` | `https://github.com/my-devstack/mydevstack` | Repo URL used by the version check. |
| `VERSION_CHECK_HOURS` | `24` | How often the proxy polls GitHub for a newer release. |
| `READ_ONLY_MODE` | `false` | `true` locks the proxy + UI to read-only. See [Read-only mode](#read-only-mode). Also blocks mutating MCP tools. |
| `MCP_ENABLED` | `false` | Opt-in: set `true` to start the MCP Streamable HTTP server with the proxy. Default `false` binds no MCP listener. |
| `MCP_HOST` | `127.0.0.1:8082` | MCP listen address as single `host:port` (no `MCP_PORT`). Endpoint path `/mcp`. `0.0.0.0:8082` exposes it outside localhost. Invalid `host:port` fails config load with `invalid mcp.host ...`. |

MCP server details, tool names and examples: [MCP server](./mcp.md).

## Config file example

```yaml
# mydevstack.yaml
port: 8081
aws:
  endpoint: ${AWS_ENDPOINT:-http://localhost:4566}
  access_key: ${AWS_ACCESS_KEY:-test}
  secret_key: ${AWS_SECRET_KEY:-test}
emulator: floci
github_repo: https://github.com/my-devstack/mydevstack
version_check_hours: 24
read_only_mode: false
mcp:
  enabled: false
  host: 127.0.0.1:8082
```

`MCP_ENABLED` / `MCP_HOST` environment variables take precedence over the YAML `mcp` block.

`${VAR}` placeholders are resolved from environment variables at load time. The example config file shipped with the source tree is [`pkg/proxy/config.yaml.example`](../pkg/proxy/config.yaml.example); copy it to `pkg/proxy/config.yaml` (gitignored) and adjust as needed.

## Precedence rules

- `CONFIG_FILE` only selects *which* file to load — it is not itself a config key.
- Env vars always beat values from the YAML file.
- Defaults are the last fallback.
- The file is optional: with no `CONFIG_FILE` and no env vars, the proxy runs on port `8081` against `http://localhost:4566`.

Load the file explicitly:

```bash
CONFIG_FILE=/etc/mydevstack/config.yaml ./mydevstack-proxy
```

## Ports and URLs

| What | Default | Notes |
|---|---|---|
| Go proxy | `http://localhost:8081` | Override with `PROXY_PORT`. |
| MCP server | `http://127.0.0.1:8082/mcp` (only when `MCP_ENABLED=true`) | Opt-in; default `false` binds no listener. Override bind address with `MCP_HOST`; endpoint path is `/mcp`. See [MCP server](./mcp.md). |
| UI (dev) | `http://localhost:3000` | `make run-ui`. |
| UI (container) | `http://localhost:3000` | Same port, static build served by nginx. |
| Emulator | `http://localhost:4566` | Override with `AWS_ENDPOINT`. |
| Storybook | `http://localhost:6006` | `pnpm run storybook` from `pkg/ui`. |

In dev mode the Vite proxy (`pkg/ui/vite.config.ts`) forwards `/health`, `/proxy`, `/s3`, `/iam`, `/lambda`, `/dynamodb`, `/dynamodb-streams`, `/sqs`, `/sns`, `/kms`, `/ssm`, `/cloudformation`, `/cloudwatch`, `/cloudwatch-logs`, `/secrets-manager`, `/elasticache`, `/rds`, `/sesv2`, `/kinesis`, `/msk`, `/opensearch`, `/apigateway`, `/step-functions`, `/cognito`, `/cloudfront` to the Go proxy.

## `/health` contract

```
GET http://localhost:8081/health
```

Response (200 when emulator reachable, 503 otherwise):

```json
{
  "status": "healthy",
  "proxy": "aws-proxy",
  "target": "http://localhost:4566",
  "endpoint_url": "http://localhost:4566",
  "region": "us-east-1",
  "emulator": "floci",
  "github_repo": "https://github.com/my-devstack/mydevstack",
  "latestVersion": "v1.2.3",
  "read_only_mode": false,
  "mcp_enabled": false,
  "mcp_status": "disabled",
  "mcp_endpoint": ""
}
```

`status` is `healthy` when the emulator returns 2xx/3xx on `/_localstack/health` (cached for 30s), `unhealthy` otherwise. HTTP status stays emulator-driven: 200 when reachable, 503 otherwise. `latestVersion` is empty when the GitHub poll has not returned yet or is disabled.

The MCP fields are present in both the 200 and the 503 payloads:

| Field | Meaning |
|---|---|
| `mcp_enabled` | Reflects `MCP_ENABLED` / `mcp.enabled` (`true` when MCP is enabled). |
| `mcp_status` | Live MCP listener state: `disabled` (`MCP_ENABLED=false`, no listener), `running` (listener bound and serving `/mcp`), `error` (bind/serve failure), `stopped` (MCP enabled but no listener active: initial/pre-bind, after graceful shutdown, or never started). Never derived from config alone. |
| `mcp_endpoint` | `http://<MCP_HOST>/mcp` when `mcp_enabled` is `true` (using the configured `MCP_HOST`), or `""` when disabled. |

See [MCP server](#mcp-server) for opt-in and bind details.

## Runtime region switch

Region is a per-session value stored in the UI Pinia store and in the proxy process memory. It is **not** persisted in `config.yaml`.

```bash
curl -X POST http://localhost:8081/proxy/region \
  -H 'Content-Type: application/json' \
  -d '{"region": "eu-west-1"}'
```

Response:

```json
{ "region": "eu-west-1", "message": "Region updated successfully" }
```

The UI exposes the same action via the region selector in the top bar. Changing region in the UI calls `POST /proxy/region` on the user's behalf.

## MCP server

The proxy can expose its service operations as MCP (Model Context Protocol) tools over Streamable HTTP.

- Opt-in: set `MCP_ENABLED=true` (env) or `mcp.enabled: true` (config file) to start the MCP server alongside the HTTP proxy. Default `false` binds no MCP listener; startup logs `MCP server disabled (set MCP_ENABLED=true to enable)`.
- `MCP_HOST` is a single `host:port` string (default `127.0.0.1:8082`). There is no `MCP_PORT`.
- Endpoint: `http://<MCP_HOST>/mcp`.
- `READ_ONLY_MODE=true` blocks mutating MCP tools with a tool error; read-only tools still work.
- `/health` reports `mcp_enabled`, `mcp_status` (`disabled|running|error|stopped`) and `mcp_endpoint`: `disabled` with `""` endpoint when `MCP_ENABLED=false`; `running` once the listener at `MCP_HOST` serves `/mcp`; `error` on bind/serve failure; `stopped` when enabled but no listener is active (see [`/health` contract](#health-contract)).
- Bind failure aborts startup with a clear `mcp server: listen on <addr>: ...` error.
- Docker/external access: set `MCP_HOST=0.0.0.0:8082` and publish the port.

Full tool list, schemas, annotations and examples: [MCP server](./mcp.md).

## Read-only mode

Set `READ_ONLY_MODE=true` (or `read_only_mode: true` in YAML) and restart the proxy. The value is read once at boot — changing it at runtime requires a restart.

### Behavior

- `GET`, `HEAD`, `OPTIONS` pass through untouched.
- `POST /proxy/region` is explicitly allowed (region switch still works).
- Every other `POST` / `PUT` / `PATCH` / `DELETE` returns:

  ```
  HTTP/1.1 403 Forbidden
  Content-Type: application/json

  {
    "error": "Action not allowed: server is in read-only mode",
    "code": "READ_ONLY"
  }
  ```

- The UI shows a persistent banner reading **"Read-only mode — create, edit and delete are disabled"** and every mutating button is disabled with `title="Read-only mode: action not allowed"`.
- If the user somehow triggers a mutating call, `api/client.ts` surfaces the same message as a toast.

### Read operations in read-only mode

Most AWS reads are now served over `GET` and work under read-only mode. The following return data normally (no 403) when `READ_ONLY_MODE=true`:

- **DynamoDB Streams** — shard iterator and records (`GET /dynamodb-streams/streams/{arn}/shards/{shardId}/iterator`, `GET .../records`)
- **ECR** — `BatchGetImage` (`GET /ecr/images/batch-get/{repositoryName}`)
- **CloudWatch** — `GetMetricStatistics` and `GetMetricData` (`GET /cloudwatch/metrics/statistics`, `GET /cloudwatch/metrics/data`)
- **API Gateway** — invoke-URL test for both REST and HTTP APIs (`GET /apigateway/rest-apis/{restApiId}/invoke-url`, `GET /apigateway/apis/{apiId}/invoke-url`)
- **SSM** — `GetParameters` batch and `ListTagsForResource` (`GET /ssm/parameters`, `GET /ssm/tags`)
- **IAM** — `GetPolicy` (`GET /iam/policies?policyArn=...`)
- **Kinesis** — `GetShardIterator` (`GET /kinesis/streams/{streamName}/shards/{shardId}/iterator`)
- **Secrets Manager** — `GetRandomPassword` (`GET /secrets-manager/random-password`)

### Reads that stay POST (by design)

A small set of read operations keep their `POST` route and are **blocked** by read-only mode, because their request body is a nested JSON structure that cannot fit reliably into a URL:

- DynamoDB `query` (`POST /dynamodb/tables/{tableName}/query`)
- DynamoDB `scan` (`POST /dynamodb/tables/{tableName}/scan`)
- DynamoDB `batch-get-item` (`POST /dynamodb/batch-get-item`)
- S3 `presign-get` (`POST /s3/buckets/{bucket}/presign-get`) — generates a presigned download URL

These four are documented exceptions in the OpenAPI bundle via the `x-read-operation` vendor extension. There is no workaround — use `READ_ONLY_MODE=false` when you need them.

## UI backend resolution

The UI needs to know where the Go proxy lives. Resolution order:

1. **Runtime injection** (`window.__MYDEVSTACK__.proxyBackend`) — set by the container entrypoint writing `/config.js` at startup. Used when the UI and proxy run behind the same nginx and the user wants to override the origin without rebuilding.
2. **Build-time env var** `VITE_PROXY_BACKEND` — bakes the URL into the bundle. Use when the bundle is served without nginx (direct open, separate host).
3. **Production default** `''` (same-origin) — production builds without the two above call the origin that served the page; nginx forwards `/health`, `/s3`, etc. to the Go backend.
4. **Dev default** `http://127.0.0.1:8081` — used by `make run-ui` / `pnpm run dev`. The Vite dev proxy rewrites API paths to the Go backend.

For day-to-day local development you do not need to set anything — the dev default plus the Vite proxy are enough.
