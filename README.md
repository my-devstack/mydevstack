# MyDevStack

<img src="./logo.svg" alt="MyDevStack Logo" width="128" align="center" />

A modern, developer-friendly web interface for managing AWS services running locally via AWS emulators like LocalStack, FloCi, or MiniStack.

![Docker](https://img.shields.io/badge/Docker-24.0+-2496ED?style=flat&logo=docker)
![Multi-platform](https://img.shields.io/badge/Platforms-linux_darwin_windows-FF6B6B?style=flat)
![License](https://img.shields.io/badge/License-MIT-ea580c)
[![Buy Me A Coffee](https://img.shields.io/badge/Buy%20Me%20A%20Coffee-support-%23FFDD00?style=for-the-badge&logo=buy-me-a-coffee&logoColor=black)](https://www.buymeacoffee.com/beabys)


## Environment Variables

Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Full reference: [`docs/configuration.md`](docs/configuration.md).

| Variable | Default | Description |
|----------|---------|-------------|
| `PROXY_PORT` | `8081` | Backend proxy port |
| `AWS_ENDPOINT` | `http://localhost:4566` | AWS emulator endpoint |
| `AWS_ACCESS_KEY` | `test` | AWS access key |
| `AWS_SECRET_KEY` | `test` | AWS secret key |
| `READ_ONLY_MODE` | `false` | When `true`, all mutating proxy requests (`POST`/`PUT`/`PATCH`/`DELETE`) return `403 {"error":"Action not allowed: server is in read-only mode","code":"READ_ONLY"}`, except `POST /proxy/region` (still allowed). UI shows a read-only banner and disables create/edit/delete actions; read/view flows keep working. Also blocks mutating MCP tools. Read at boot — requires backend restart to change. |
| `MCP_ENABLED` | `false` | Opt-in: set `true` to start the MCP server (Streamable HTTP) alongside the proxy. Default `false` binds no MCP listener. |
| `MCP_HOST` | `127.0.0.1:8082` | MCP bind address as single `host:port`. Endpoint path is `/mcp` (`http://127.0.0.1:8082/mcp`). Use `0.0.0.0:8082` for Docker/external access. Invalid values fail startup with a clear error. |

MCP server docs: [`docs/mcp.md`](docs/mcp.md).

---

## Using Make Commands

For convenience, you can use the Makefile:

```bash
# Start both proxy and UI
make run-proxy   # Terminal 1
make run-ui     # Terminal 2
```

---

## Docker Compose

Ready-made stacks for MyDevStack + an AWS emulator live in
[`examples/docker-compose/`](examples/docker-compose/) (LocalStack, FloCi, MiniStack).
See [`docs/getting-started.md`](docs/getting-started.md) for the full quickstart.

| File | Description |
|------|-------------|
| `examples/docker-compose/docker-compose.yml` | MyDevStack only — point `AWS_ENDPOINT` at an emulator you already run on `:4566` |
| `examples/docker-compose/docker-compose-floci.yml` | FloCi + Mailpit + MyDevStack (self-contained) |
| `examples/docker-compose/docker-compose-ministack.yml` | MiniStack + Redis + MyDevStack (self-contained) |

### Using Docker Directly

```bash
# Start your emulator first (e.g., FloCi; Docker socket needed for Lambda/ECR)
# FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT=1 flushes Firehose records to S3 immediately (local dev / CI only)
docker run -d --name floci -p 4566:4566 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -e FLOCI_SERVICES_ECR_ENABLED=true \
  -e FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT=1 \
  floci/floci:latest

# Then run MyDevStack
docker run -d \
  -p 3000:3000 \
  -p 8081:8081 \
  -e AWS_ENDPOINT=http://host.docker.internal:4566 \
  beabys/mydevstack:latest

# Optional MCP server (disabled by default): add -p 8082:8082,
# -e MCP_ENABLED=true -e MCP_HOST=0.0.0.0:8082 → http://localhost:8082/mcp
```

---

## Development

Full from-source workflow lives in [`docs/development.md`](docs/development.md).

---

## Architecture

```
Vue UI (pkg/ui) → Go proxy (pkg/proxy, chi router, hex arch) → AWS emulator (:4566)
```

Proxy is contract-first: HTTP surface comes from a spec, not hand-written route tables.

```
pkg/api/services/*.yaml   # per-service paths + schemas (source of truth)
  + pkg/api/openapi.definitions.yaml  # info, servers, tags, ordered services list
       │ make openapi (bundle)
       ▼
pkg/api/openapi.yaml      # generated bundle — never hand-edit
       │ make gen-api (pinned oapi-codegen v2.7.1)
       ▼
pkg/proxy/internal/api/v1/v1.go # generated: types, client, embedded spec, chi server
       │ implemented by
       ▼
pkg/proxy/internal/adapters/http/server_adapter.go  # generated ServerInterface → handlers
```

`application.BuildRouter` mounts generated routes via `ProxyHandler.RegisterGeneratedRoutes` — no manual route registration. `make spec-parity` + `make gen-api-check` guard drift. The browser UI renders the same committed bundle at [`http://localhost:3000/#/api-docs`](http://localhost:3000/#/api-docs) (API docs icon in the top bar next to **About**, tooltip **Backend Proxy API Docs**; offline RapiDoc, no `/openapi.yaml` endpoint). Full guide: [`docs/openapi.md`](docs/openapi.md).

---

## Project Structure

```
mydevstack/
├── .github/                 # GitHub workflows
├── docs/                    # Docs incl. mcp.md, openapi.md, configuration.md
├── examples/                # Docker Compose examples
├── scripts/
│   └── openapi-codegen-postprocess/  # prepare/rewrite steps for gen-api
├── redocly.yaml             # OpenAPI lint config
├── pkg/
│   ├── api/                # OpenAPI contract package (domain-neutral)
│   │   ├── cmd/openapi-bundle/  # Bundler command + tests
│   │   ├── common/         # Shared schemas + parameters
│   │   ├── services/       # Per-service path/schema specs (source of truth)
│   │   ├── openapi.definitions.yaml
│   │   ├── oapi-codegen.yaml
│   │   ├── parity_allowlist.yaml
│   │   ├── *_test.go       # Spec contract, codegen readiness, parity tests
│   │   └── openapi.yaml    # Generated bundle — never hand-edit
│   ├── proxy/              # Go backend API proxy
│   │   ├── cmd/            # Entry point (server)
│   │   ├── internal/
│   │   │   ├── adapters/   # HTTP + AWS + MCP adapters (hexagonal)
│   │   │   ├── api/v1/     # Generated Go API (types/client/chi server) — never hand-edit
│   │   │   ├── application/  # BuildRouter + route snapshot testdata
│   │   │   ├── config/     # Configuration
│   │   │   ├── mcp/        # MCP service layer (tools consume only ports; read-only guard, annotations)
│   │   │   └── ports/
│   │   └── mocks/          # Generated mocks
│   ├── ui/                 # Vue 3 frontend
│   │   └── src/            # api/, components/, composables/, stores/, views/
│   └── test/               # Playwright E2E + MCP smoke tests
│       ├── e2e/            # Playwright E2E tests
│       └── mcp/            # MCP smoke tests (client handshake, tool counts, lifecycles)
└── .env.example
```

---

## Emulator support

MyDevStack runs against local AWS emulators (LocalStack, FloCi, MiniStack). Which services work depends on the emulator — see [`docs/getting-started.md`](docs/getting-started.md) for setup.

---

## Adding a new service / endpoint

Backend is contract-first — every endpoint starts in the OpenAPI spec:

1. Edit/add `pkg/api/services/<service>.yaml` (path, method, `operationId`, declared tag, 2xx response schema). New service file? Add it under `services:` in `openapi.definitions.yaml` and declare a top-level tag.
2. `make openapi` — bundle sources into `openapi.yaml`.
3. `make openapi-lint` — Redocly lint (0 errors / 0 warnings baseline).
4. `make gen-api` — regenerate `internal/api/v1/v1.go` (pinned oapi-codegen v2.7.1). Never hand-edit the bundle or generated file.
5. Implement handler in `internal/adapters/http/<service>.go`; add the generated `ServerInterface` method in `server_adapter.go` delegating to it. No manual route registration.
6. Add MCP tools (mandatory): `internal/mcp/<service>.go` + `internal/adapters/mcp/<service>.go` + tests, register in `mcpServiceRegistrations`, update coverage/registration tests, add `docs/mcp.md` tool table; see `AGENTS.md`.
7. Backend tests: unit/integration (`go test ./pkg/proxy/...`).
8. Gates: `make gen-api-check`, `make spec-parity`, `go test ./pkg/proxy/...` (incl. `./pkg/proxy/internal/mcp/...`), `make lint-proxy`. Commit both the bundle and `v1.go`.

Frontend steps: [`ADDING_SERVICES.md`](ADDING_SERVICES.md). Full spec workflow: [`docs/openapi.md`](docs/openapi.md).

---

## License

MIT License - see [LICENSE](LICENSE)

---

## Support

<a href="https://www.buymeacoffee.com/beabys" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" style="height: 60px !important;width: 217px !important;" ></a>