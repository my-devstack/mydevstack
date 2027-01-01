# Troubleshooting

Symptom → cause → fix, ordered roughly by how often they hit. Commands assume the default ports (UI `3000`, proxy `8081`, emulator `4566`).

| Symptom | Cause | Fix |
|---|---|---|
| UI shows **"Cannot reach the AWS endpoint"** or CORS errors on every service call | Proxy cannot talk to the emulator, or browser is calling the wrong origin. | 1. `curl http://localhost:4566/_localstack/health` — must return 200.<br>2. `curl http://localhost:8081/health` — check `target` / `endpoint_url` fields.<br>3. If the emulator runs on another host, set `AWS_ENDPOINT=http://<host>:4566` and restart the proxy.<br>4. Inside Docker on Linux, `localhost` inside the container is the container itself. Pass `--add-host host.docker.internal:host-gateway` and use `AWS_ENDPOINT=http://host.docker.internal:4566`, or use the LAN IP directly. |
| `GET /health` returns **503** with `"status": "unhealthy"` | Proxy is up, emulator is down or unreachable from the proxy. | Same as above. Confirm the emulator container is running: `docker ps` and look for LocalStack / FloCi / MiniStack. Check emulator logs. |
| `listen: address already in use` on **3000 / 8081 / 4566 | Another process (zombie dev server, stale docker port mapping) holds the port. | `lsof -ti:8081 \| xargs kill -9` (same for `3000`, `4566`). For Docker-owned ports: `docker ps` → `docker stop <id>`. |
| Emulator not running but `make run-proxy` starts fine | Expected — proxy starts regardless. It only fails requests. | Start LocalStack / FloCi / MiniStack first. See [Getting Started](./getting-started.md). Verify with `curl http://localhost:4566/_localstack/health`. |
| Service list is empty even though emulator has resources | Region mismatch between UI and emulator, or emulator started with a non-default region. | Check `GET /health` → `region`. Switch region with `POST /proxy/region` (see [Configuration](./configuration.md#runtime-region-switch)) or via the UI region selector. |
| Button click → toast **"Read-only mode: action not allowed"** or API returns `403 {"error":"Action not allowed: server is in read-only mode","code":"READ_ONLY"}` | `READ_ONLY_MODE=true` at boot. | Either restart the proxy with `READ_ONLY_MODE=false`, or accept the mode. Reads are now served over `GET` and work in read-only mode — only DynamoDB `query` / `scan` / `batch-get-item` and S3 `presign-get` remain POST (by design, documented as `x-read-operation` in OpenAPI) and return 403 under read-only mode. |
| `404 Not Found` or `405 Method Not Allowed` on an old POST read route (e.g. `POST /cloudwatch/metrics/statistics`, `POST /ssm/parameters/batch`, `POST /iam/policies/get`) | After the deprecation window, the legacy POST twins of converted reads were removed. | Switch the client to the documented `GET` route with query parameters (see [Configuration § Read operations in read-only mode](./configuration.md#read-operations-in-read-only-mode)). The deprecated POST twins were kept for one release only. |
| `make run-proxy` fails with `missing go.sum entry` / `go mod tidy` errors | Module cache stale after a rebase or a dependency bump. | `cd pkg/proxy && go mod tidy` (the Makefile does this for you). Re-run `make run-proxy`. |
| `pnpm install` fails with `The engine "node" is incompatible` | Wrong Node version. Project requires Node 24. | `node -v` → must start with `v24.`. Use `nvm install 24 && nvm use 24`. pnpm installs run with `--frozen-lockfile` in CI. |
| E2E tests time out or hang on "waiting for locator" | One of the three services (emulator / proxy / UI) is not up, or the emulator has leftover `test-*` data from a previous aborted run. | 1. `docker ps` — emulator up.<br>2. `curl http://localhost:8081/health` — 200.<br>3. `curl -I http://localhost:3000` — 200.<br>4. Clean stale test data via the proxy API (delete every `test-*` bucket/table/queue/...).<br>5. Re-run with `PROXY_URL=http://localhost:8081 pnpm exec playwright test`. |
| Docker on Linux: UI or proxy cannot reach emulator via `host.docker.internal` | `host.docker.internal` is a macOS/Windows Docker Desktop convention; on Linux it must be opted in. | Run the container with `--add-host host.docker.internal:host-gateway`, or replace `host.docker.internal` with the host LAN IP (`ip addr show docker0`). |
| Version banner shows "update available" but GitHub releases look current | `VERSION_CHECK_HOURS` not elapsed yet, or cached response. | Wait for the next poll or restart the proxy. The poll result is cached in memory. |
| Storybook shows blank canvas or API errors | Storybook runs on `6006` but has no proxy; API calls need a target. | Set `VITE_PROXY_BACKEND=http://localhost:8081` when starting Storybook, or rely on the mocked decorators shipped with each story. |
| MCP endpoint unreachable / no listener on **8082** | MCP is opt-in: `MCP_ENABLED=false` by default binds no listener. | Start the proxy with `MCP_ENABLED=true` (or `mcp.enabled: true`); set `MCP_HOST=0.0.0.0:8082` for Docker/external access and publish `:8082`. Endpoint: `http://<MCP_HOST>/mcp`. See [MCP server](./mcp.md). |
| Mutating MCP tool returns `blocked: server is in read-only mode (READ_ONLY_MODE=true)` | `READ_ONLY_MODE=true` at boot blocks every mutating MCP tool; read-only tools still work. | Restart the proxy with `READ_ONLY_MODE=false` to allow writes. See [MCP server § read-only mode](./mcp.md#read-only-mode). |
| Floci reports `DockerUnavailableException` or ECR backing registry unavailable | Floci container lacks the Docker socket needed for Lambda execution and ECR registry. | Run Floci with `-v /var/run/docker.sock:/var/run/docker.sock` (and `-e FLOCI_SERVICES_ECR_ENABLED=true`); see [Getting Started](./getting-started.md). |
| Firehose `PutRecord` succeeds but no object appears in the target S3 bucket | Records are buffered by Floci until a flush threshold is reached (default `BufferingHints` interval in seconds / size in MB), or the destination bucket/prefix/role ARN is wrong. | Use `FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT=1` on the Floci container (set in `examples/docker-compose/docker-compose-floci.yml`, CI E2E, and the [Getting Started](./getting-started.md) `docker run` example) to flush every record immediately; otherwise check the stream's `BufferingHints` (`IntervalInSeconds`, `SizeInMBs`) and wait for a flush, then verify `DestinationBucketName` / `Prefix` and S3 objects. Local-dev/CI setting only — do not use it to test real buffering behavior. |

## Diagnostic commands

```bash
# Emulator alive?
curl -s http://localhost:4566/_localstack/health | head

# Proxy alive, emulator reachable from proxy?
curl -s http://localhost:8081/health | jq

# UI reachable?
curl -I http://localhost:3000

# Who owns a port? (8082 = MCP listener, only when MCP_ENABLED=true)
lsof -ti:3000
lsof -ti:8081
lsof -ti:8082
lsof -ti:4566

# Docker containers running
docker ps
```

## When nothing helps

1. Stop everything: `pkill -f 'go run cmd/server'; pkill -f vite; docker compose -f examples/docker-compose/docker-compose.yml down`.
2. Confirm ports free: `lsof -ti:3000,8081,4566`.
3. Follow the quickstart in [Getting Started](./getting-started.md) from a clean shell.
4. Compare your `/health` output with the example in [Configuration](./configuration.md#health-contract).
