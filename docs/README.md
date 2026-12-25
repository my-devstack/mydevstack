# MyDevStack Documentation

Welcome. Start with the quickstart, then browse the reference pages below.

## Getting started

- [Getting Started](./getting-started.md) — three paths: Docker Compose, `docker run`, from source.

## Reference

- [Configuration](./configuration.md) — environment variables, `config.yaml` precedence, `/health` contract.
- [Upgrade](./upgrade.md) — binary + Docker upgrade/rollback, post-upgrade checks.
- [Troubleshooting](./troubleshooting.md) — ports, CORS, emulator, read-only mode, `/health`.
- [Development](./development.md) — build, lint, test, E2E, from-source workflow.
- [OpenAPI contract → generated chi router](./openapi.md) — source-of-truth spec, in-app RapiDoc viewer at `/#/api-docs` (top-bar API docs icon), codegen + `ServerInterface`, endpoint workflow, parity/freshness gates, allowlist policy.
- [MCP server](./mcp.md) — opt-in Streamable HTTP endpoint, server instructions + tools/list discovery, 410 tools across 27 services, read-only guard, tool tables, quirks and examples.

## Examples

- [Docker Compose Examples](../examples/docker-compose/README.md) — ready-made stacks with LocalStack, FloCi, MiniStack.

## Contributor guides

- [Adding a New AWS Service](../ADDING_SERVICES.md) — full workflow covering contract, backend, MCP tools, frontend and E2E.
- [Contributing](../CONTRIBUTING.md) — dev setup, testing, PR guidelines.
