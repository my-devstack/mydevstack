# Contributing to MyDevStack

Thank you for your interest in contributing!

## Getting Started

1. **Fork** the repository
2. **Clone** your fork: `git clone https://github.com/YOUR_USERNAME/mydevstack.git`
3. **Create** a feature branch: `git checkout -b feature/my-new-feature`

## Development Setup

### Prerequisites

- Go 1.26+
- Node 24+
- Docker 24.0+ (for running the application)
- Docker Compose (for local development)

### Project Structure

```
mydevstack/
├── pkg/
│   ├── api/            # OpenAPI contract package (top-level)
│   │   ├── cmd/openapi-bundle/  # Bundler command + tests
│   │   ├── common/     # Shared schemas + parameters
│   │   ├── services/   # Per-service specs (source of truth)
│   │   ├── openapi.definitions.yaml
│   │   └── openapi.yaml # Generated bundle — never hand-edit
│   ├── proxy/          # Go backend (chi, AWS SDK v2, hexagonal)
│   │   ├── cmd/server/ # Entry point
│   │   ├── internal/
│   │   │   ├── adapters/{aws,http,mcp}/  # AWS, HTTP, MCP adapters
│   │   │   ├── api/v1/      # Generated chi server/types/client — never hand-edit
│   │   │   ├── application/ # NewContainer (manual DI), BuildRouter, ProxyService
│   │   │   ├── mcp/         # MCP service layer (tools + read-only guard)
│   │   │   └── ports/       # Interfaces
│   │   └── mocks/      # Generated mocks
│   ├── ui/             # Vue 3 frontend
│   │   └── src/
│   │       ├── api/services/    # API clients
│   │       ├── components/      # Vue components
│   │       ├── composables/     # Vue composables
│   │       ├── views/           # Page views
│   │       └── router/          # Vue Router
│   └── test/           # Playwright E2E + MCP smoke (separate npm project)
│       ├── e2e/        # Playwright E2E tests
│       └── mcp/        # MCP smoke tests
├── scripts/openapi-codegen-postprocess/  # gen-api prepare/rewrite steps
├── redocly.yaml        # OpenAPI lint config
└── Makefile            # Build, test, contract commands
```

### Supported services

Service support depends on the AWS emulator (LocalStack / FloCi / MiniStack). See the [repo README](../README.md) and [Getting Started](./docs/getting-started.md); adding a service is covered in [ADDING_SERVICES.md](./ADDING_SERVICES.md).

### Running Locally

```bash
# Run Go backend (port 8081)
make run-proxy

# Run Vue dev server (port 3000)
make run-ui
```

### Building

```bash
# Build both Go and Vue
make build

# Build Docker image
docker build -t beabys/mydevstack:latest .
```

## Testing

### Go Tests

```bash
# Unit tests (excludes mocks)
make unit

# Include mocks
go test ./pkg/proxy/...
```

### Vue Tests

```bash
# Run all unit tests
cd pkg/ui && pnpm run test:run

# Run single test file
cd pkg/ui && pnpm exec vitest run <file>
```

### Storybook (Component Development)

```bash
# Start Storybook (port 6006)
cd pkg/ui && pnpm run storybook

# Build static Storybook
cd pkg/ui && pnpm run build-storybook
```

**Why use Storybook?**
- Develop components in isolation without backend
- Test all states (loading, empty, error) visually
- Document component API automatically

**When to use:**
- Building new UI components
- Creating stories for existing services
- Visual regression testing

### E2E Tests

E2E tests require Floci/LocalStack running on port 4566:

```bash
# Run all E2E tests
make test-e2e

# Run specific service E2E test
cd pkg/test && pnpm exec playwright test e2e/services/iam.spec.ts
```

### MCP smoke tests

Automated MCP Streamable HTTP smoke tests need Floci/LocalStack running on `:4566` and a proxy started with `MCP_ENABLED=true` (used internally by CI):

```bash
cd pkg/test && pnpm run test:mcp
```

Run twice from a clean emulator state. Covers 410 tools across 27 services, plus one read and one mutating call per service; keep project coverage >= 90%. See [`docs/mcp.md`](./docs/mcp.md).

### OpenAPI endpoint workflow (backend changes)

Proxy HTTP surface is generated from the spec. Never hand-edit `pkg/api/openapi.yaml` or `pkg/proxy/internal/api/v1/v1.go`.

1. Edit/add `pkg/api/services/<service>.yaml` — path, method, unique `operationId` (`<service><Verb><Resource>`), declared tag, 2xx response schema, path param names matching routes. New service file? Add under `services:` in `openapi.definitions.yaml` + declare a top-level tag.
2. `make openapi` → `make openapi-lint` (keep 0 errors / 0 warnings).
3. `make gen-api` (pinned oapi-codegen v2.7.1; types/client/embedded spec/chi server).
4. Implement handler in `internal/adapters/http/<service>.go`; add the generated `ServerInterface` method in `internal/adapters/http/server_adapter.go` delegating to it. No manual route registration — `application.BuildRouter` mounts generated routes via `ProxyHandler.RegisterGeneratedRoutes`.
5. **MCP tools (mandatory)**: add `internal/mcp/<service>.go` + `internal/adapters/mcp/<service>.go` + tests, register `mcpServiceRegistrations`, update coverage/registration tests and `docs/mcp.md` tool table; keep project coverage >= 90% and align MCP `ServerVersion` with the OpenAPI/release version; see `AGENTS.md`.
6. Unit/integration tests only (no E2E); add wildcard slash tests if endpoint uses a wildcard.
7. Gates: `make gen-api-check`, `make spec-parity`, `go test ./pkg/proxy/...`, `make lint-proxy`. Commit both bundle and `v1.go`; never add a parity allowlist entry for new code.

```bash
make openapi          # bundle sources → openapi.yaml
make openapi-lint     # Redocly lint (redocly.yaml)
make gen-api          # regenerate internal/api/v1/v1.go
make gen-api-check    # fail if generated package stale
make spec-parity      # spec ↔ chi router parity + bundle completeness
make hooks            # optional pre-push hook
```

Full guide: [`docs/openapi.md`](./docs/openapi.md).

## Release Process

1. Bump OpenAPI `info.version` in `pkg/api/openapi.definitions.yaml`, then regenerate the bundle and Go API (`make openapi`, `make openapi-lint`, `make gen-api`).
2. Align MCP `ServerVersion` in `pkg/proxy/internal/adapters/mcp/server.go` and update the `[version]` section in `CHANGELOG.md`. Current next target: `1.19.0`.
3. Create a `vX.Y.Z` tag and push it (user handles commits/tags; subagents must not commit or push):
   ```bash
   git tag v1.19.0
   git push origin v1.19.0
   ```
4. GitHub Actions builds multi-platform Go binaries, pushes the Docker image, and publishes the GitHub Release with changelog.

## Submitting Changes

1. **Test** your changes locally
2. **Lint** your code:
   ```bash
   make lint              # All
   make lint-proxy        # Go only
   make lint-ui           # Vue only
   ```
3. **Commit** with clear, descriptive messages
4. **Push** to your fork
5. **Open** a Pull Request against `main` branch

### Pull Request Guidelines

- Describe the changes and the motivation
- Link to any related issues
- Include any documentation updates
- Ensure all tests pass
- Backend contract change: bundle + `v1.go` committed; `make gen-api-check`, `make spec-parity`, `make openapi-lint` green; no new parity allowlist entries

### Adding a New Service

See [ADDING_SERVICES.md](./ADDING_SERVICES.md) for detailed instructions.

## Reporting Bugs

1. Check if the issue already exists
2. Create a detailed issue with:
   - Clear title and description
   - Steps to reproduce
   - Expected vs actual behavior
   - Go/Node/Docker version and environment details

## Questions?

Feel free to open an issue for questions about contributing or the project in general.