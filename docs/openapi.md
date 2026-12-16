# OpenAPI ↔ chi parity

`pkg/proxy/api/openapi.yaml` is the contract for the Go proxy's HTTP surface. It is generated from the multi-file sources in `pkg/proxy/api/` and enforced against the real chi router by `make spec-parity`, so the bundle cannot silently drift from the routes the server actually serves.

## Source layout

| Path | Purpose |
|---|---|
| `pkg/proxy/api/openapi.definitions.yaml` | Entry document: `info`, `servers`, `tags`, and the ordered `services:` list. |
| `pkg/proxy/api/services/<service>.yaml` | Per-service `paths` + `components`. Every file here **must** be listed under `services:`. |
| `pkg/proxy/api/common/_components.yaml` | Shared schemas merged into the bundle. |
| `pkg/proxy/api/common/_parameters.yaml` | Shared parameters merged into the bundle. |
| `pkg/proxy/api/openapi.yaml` | **Generated** bundle. Never hand-edit. |
| `pkg/proxy/api/parity_allowlist.yaml` | Known, accepted router/spec drift. |

The bundler (`pkg/proxy/cmd/openapi-bundle`) refuses to run when:

- a `services/*.yaml` file exists but is not listed in `openapi.definitions.yaml#services`;
- a listed service file is missing;
- the same path key is declared in two service files.

Output is deterministic: bundling the same sources twice produces byte-identical YAML.

## Conventions

### Canonical path form

Both sides are normalized before comparison:

- **Path params collapse to `{}`**: `{name}`, `{name:*}`, `{name:regex}` and a bare `*` segment all become `{}`.
- **Trailing slashes are trimmed** (except the root `/`), and query/fragment parts are ignored.
- **Methods are lowercase** (`get`, `put`, `post`, `delete`, …).
- **Path parameter names are kept and must match** between router and spec (compared as a sorted multiset). A name mismatch is a `param-name-mismatch` failure, not something normalization hides. Router wildcards (`{name:*}`) are fine as long as the name matches the spec's plain `{name}`.
- Operation paths live directly under `/paths` using the same service prefix as the router (for example `/ecr/images/batch-get/{repositoryName}`).

### Codegen-readiness conventions (warnings today)

These are logged as warnings by `TestCodegenReadinessWarnings` until the baseline is clean, then promoted to errors:

- `operationId` present, unique across the bundle, using `<service><Verb><Resource>` (for example `ecrBatchGetImages`).
- `tags` come from the top-level `tags:` set declared in `openapi.definitions.yaml`.
- Every operation has at least one `2xx` response with a schema.
- New operations should not use `additionalProperties: true` for request bodies.

## Adding an endpoint

1. **Spec** — add the path/method under `pkg/proxy/api/services/<service>.yaml`. For a brand-new service file, add `services/<service>.yaml` to `services:` in `openapi.definitions.yaml`. Use the router's exact path parameter names; give the operation an `operationId`, a declared `tag`, and a `2xx` response schema.
2. **Router** — register the route in the HTTP adapter (`pkg/proxy/internal/adapters/http/`) through the shared router builder in `pkg/proxy/internal/application` (`BuildRouter`). Do not build a separate route list for tests — parity walks the same seam production uses.
3. **Regenerate the bundle** — run `make openapi` and commit the updated `pkg/proxy/api/openapi.yaml`.
4. **Tests** — write the handler unit/integration tests as usual (Dev owns these). Parity itself is covered automatically by `pkg/proxy/api/parity_test.go`; `TestOpenAPIRouterParity` will fail on any new route or spec operation that has no counterpart, or on a parameter-name mismatch. No per-endpoint parity entry is needed — and new drift must not be added to the allowlist.
5. **Verify** — run `make spec-parity` (and `make test` / `make lint-proxy`). If you changed a GET read-operation contract, keep `pkg/proxy/api/spec_contract_test.go` green too.

## Regenerating the bundle

```bash
make openapi        # bundles sources into pkg/proxy/api/openapi.yaml
make spec-parity    # parity + allowlist + bundler completeness/determinism tests
make openapi-lint   # Redocly lint of the bundle (errors fail, warnings do not)
```

CI runs `make openapi && git diff --exit-code pkg/proxy/api/openapi.yaml` — a stale bundle fails the build. Never edit `openapi.yaml` directly.

## Linting the bundle

`make openapi-lint` lints `pkg/proxy/api/openapi.yaml` with a pinned Redocly CLI (`@redocly/cli@2.93.0`, invoked via `npx --yes` so no global install is needed). It exits non-zero on **errors only**; warnings do not fail the build.

The bundle currently reports a known baseline of ~199 warnings (mostly codegen-readiness gaps described above). These remain non-blocking until the baseline is cleaned up and promoted to errors. The pinned version keeps local and CI results reproducible; first run needs network access for `npx` to fetch the package.

## Allowlist policy

`pkg/proxy/api/parity_allowlist.yaml` records pre-existing, accepted drift so the migration can land before every service is cleaned up. The list is a debt ledger, **not** a suppression mechanism.

Entry shape:

```yaml
entries:
  - method: get                       # lowercase
    path: /ecs/clusters/{}            # canonical form ({} placeholders, no trailing slash)
    side: param-name-mismatch         # route-only | spec-only | param-name-mismatch
    reason: ECS router uses {cluster}, spec uses {clusterName}
    issue: B-03                       # tracking issue / backlog id
    expires: "2027-06-30"             # YYYY-MM-DD (UTC)
```

Rules enforced by `make spec-parity`:

- All fields are required: `method`, `path`, `side`, `reason`, `issue`, `expires`.
- `method` must be lowercase; `path` must already be canonical.
- `side` must be `route-only`, `spec-only`, or `param-name-mismatch`.
- Each entry must match a **real** observed mismatch — stale entries fail the test.
- Expired entries (`expires` before today, UTC) fail the test.
- Duplicate entries fail the test.
- Any mismatch not listed fails the test immediately (`unallowlisted router/spec mismatches`).
- The list **only shrinks**. When you fix drift (rename the router param, add the missing route, or correct the spec), delete its entry in the same PR. Never add a new entry for new code; tighten the code or spec instead.
- The test always logs a baseline summary (`spec-parity baseline: allowlist=…; observed mismatches=…; unallowlisted=…`) so CI logs show the remaining debt. Burn-down is tracked as backlog item B-03.

## CI

`.github/workflows/test.yml` runs a `spec-parity` job (checkout, Go 1.26, Node 24, `go mod download` in `pkg/proxy`, `make spec-parity`, bundle determinism check, `make openapi-lint`) as a separate job in parallel with lint and unit tests — it has no `needs`. The lint gate fails the job on any Redocly error; warnings stay non-blocking. Only the `e2e` job lists `spec-parity` in its `needs`, so parity and lint both block E2E on drift.

## Optional pre-push hook

`make hooks` installs the project Git hook by setting `core.hooksPath` to `.githooks` (opt-in — never installed automatically, so developer config is untouched until you run it). The `.githooks/pre-push` hook:

1. Runs `make openapi` to regenerate the bundle.
2. If regeneration changes `pkg/proxy/api/openapi.yaml`, fails with a message telling you to run `make openapi`, commit the updated bundle, and retry. It does **not** auto-commit.
3. Runs `make openapi-lint`.

It does not run the full test suite. To undo, unset the config: `git config --unset core.hooksPath`.

**Bypass caveat:** `git push --no-verify` skips this hook (and all pre-push hooks). CI still runs the spec-parity and lint gates, so a bypassed drift is caught there — but do not rely on it; keep the bundle committed and clean locally.

## Roadmap

Parity is the foundation for contract-first code generation: once the allowlist is empty and codegen-readiness warnings are promoted to errors, a later project can generate Go server interfaces/types (`oapi-codegen` or `ogen`) and the TypeScript client (`openapi-typescript`) from the bundle. Code generation, client SDKs, spec versioning, and serving the spec at runtime are explicitly out of scope for now.
