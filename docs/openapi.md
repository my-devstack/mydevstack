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
| `pkg/proxy/api/oapi-codegen.yaml` | `oapi-codegen` config for the generated Go server/types/client package. |
| `pkg/proxy/internal/api/v1/` | **Generated** Go code (`v1.go`) committed to the repo. Never hand-edit. |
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
2. **Router** — the route table comes from the generated chi server (`pkg/proxy/internal/api/v1`), mounted by `BuildRouter` through `ProxyHandler.RegisterGeneratedRoutes`. Do not build a separate route list for tests — parity walks the same seam production uses.
3. **Regenerate the bundle and Go API package** — run `make openapi` then `make gen-api`, and commit both `pkg/proxy/api/openapi.yaml` and `pkg/proxy/internal/api/v1/v1.go`.
4. **Adapter** — add the generated `ServerInterface` method to `pkg/proxy/internal/adapters/http/server_adapter.go`, delegating to the existing handler method. Handler code owns body/query parsing and response contracts; the adapter must not reimplement them.
5. **Tests** — write the handler unit/integration tests as usual (Dev owns these). Parity itself is covered automatically by `pkg/proxy/api/parity_test.go`; `TestOpenAPIRouterParity` will fail on any new route or spec operation that has no counterpart, or on a parameter-name mismatch. No per-endpoint parity entry is needed — and new drift must not be added to the allowlist.
6. **Verify** — run `make spec-parity`, `make gen-api-check` (and `make test` / `make lint-proxy`). If you changed a GET read-operation contract, keep `pkg/proxy/api/spec_contract_test.go` green too.

## Regenerating the bundle

```bash
make openapi        # bundles sources into pkg/proxy/api/openapi.yaml
make spec-parity    # parity + allowlist + bundler completeness/determinism tests
make openapi-lint   # Redocly lint of the bundle (errors fail, warnings do not)
```

CI runs `make openapi && git diff --exit-code pkg/proxy/api/openapi.yaml` — a stale bundle fails the build. Never edit `openapi.yaml` directly.

## Generated Go API package

`pkg/proxy/internal/api/v1/v1.go` is generated from `pkg/proxy/api/openapi.yaml` with a pinned `oapi-codegen` version (`v2.7.1`, set as `OAPI_CODEGEN_VERSION` in the `Makefile`; never use `@latest`). It contains the models, client, embedded spec and chi-server bindings.

```bash
make gen-api          # regenerate pkg/proxy/internal/api/v1/v1.go
make gen-api-check    # regenerate and fail if the committed package is stale
```

The generated package is excluded from `golangci-lint` (`pkg/proxy/.golangci.yml`) and must never be edited by hand. CI runs `make gen-api-check`, which regenerates the package and fails if `git status --porcelain -- pkg/proxy/internal/api/v1` is not empty (stale tracked output or a missing/untracked generated file).

`make gen-api` is a two-stage pipeline around `oapi-codegen`:

1. **Prepare** — `scripts/openapi-codegen-postprocess prepare` writes a temporary codegen-safe copy of the bundle. It quotes bare YAML `null:` property keys (otherwise kin-openapi cannot parse them) and hoists deep property `$ref`s such as `#/components/schemas/RDSDBInstanceResponse/properties/DBInstance` into named component schemas. The committed spec is never modified.
2. **Generate + rewrite** — `oapi-codegen` runs with `pkg/proxy/api/oapi-codegen.yaml`, then `scripts/openapi-codegen-postprocess rewrite` rewrites **only** generated chi route patterns for wildcard path parameters:
   - `/{repositoryName}` → `/{repositoryName:*}`
   - `/{taskArn}` → `/{taskArn:*}`
   - `/{path}` → `/{path:*}`

   `chi.URLParam` names, generated parameter types and the embedded spec are left untouched. The rewrite is deterministic, so the freshness check catches any drift.

### Wildcard path values

The OpenAPI spec stays valid with plain `{param}` templates; the greedy chi wildcards are introduced only in generated code. Because chi v5 wildcard nodes themselves only match one URL segment, `RegisterGeneratedRoutes` also installs `encodeWildcardPathSegments`, which escapes raw `/` values under the known wildcard prefixes (ECR repositories/images/tags, ECS tasks, SSM parameters-by-path) before routing. Existing handlers decode the value again through `urlParam` (`url.QueryUnescape`), so ECR repository names with `/`, ECS task ARNs and SSM parameter paths such as `/app/db/password` keep working.

The generated chi wrappers bind path/query parameters best-effort via the checked-in override `scripts/openapi-codegen-postprocess/chi-middleware.tmpl`; they never reject a request before the existing handler, which remains the source of truth for validation and response shapes.

## Linting the bundle

`make openapi-lint` lints `pkg/proxy/api/openapi.yaml` with a pinned Redocly CLI (`@redocly/cli@2.93.0`, invoked via `npx --yes` so no global install is needed). It exits non-zero on **errors only**; warnings do not fail the build.

Lint uses the repo-root `redocly.yaml`, which extends Redocly's `recommended` ruleset and turns off two non-actionable rules: `operation-4xx-response` (generic 4xx responses are enforced by handlers, not the spec) and `no-server-example.com` (local-dev `localhost` server URL). The current baseline is **0 errors, 0 warnings**; keep it there. The pinned version keeps local and CI results reproducible; first run needs network access for `npx` to fetch the package.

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

`.github/workflows/test.yml` runs a `spec-parity` job (checkout, Go 1.26, Node 24, `go mod download` in `pkg/proxy`, `make spec-parity`, bundle determinism check, generated API freshness check, `make openapi-lint`) as a separate job in parallel with lint and unit tests — it has no `needs`. The lint gate fails the job on any Redocly error; the spec is kept at a 0-warning baseline. `make gen-api-check` fails the job when `pkg/proxy/internal/api/v1` is stale. Only the `e2e` job lists `spec-parity` in its `needs`, so parity, generated-code freshness and lint all block E2E on drift.

## Optional pre-push hook

`make hooks` installs the project Git hook by setting `core.hooksPath` to `.githooks` (opt-in — never installed automatically, so developer config is untouched until you run it). The `.githooks/pre-push` hook:

1. Runs `make openapi` to regenerate the bundle.
2. If regeneration changes `pkg/proxy/api/openapi.yaml`, fails with a message telling you to run `make openapi`, commit the updated bundle, and retry. It does **not** auto-commit.
3. Runs `make openapi-lint`.

It does not run the full test suite. To undo, unset the config: `git config --unset core.hooksPath`.

**Bypass caveat:** `git push --no-verify` skips this hook (and all pre-push hooks). CI still runs the spec-parity and lint gates, so a bypassed drift is caught there — but do not rely on it; keep the bundle committed and clean locally.

## Roadmap

The Go side is now contract-first: the chi route table, models, client and embedded spec are generated from the bundle and guarded by parity plus a freshness check. Remaining work is the TypeScript client (`openapi-typescript`), spec versioning and serving the spec at runtime.
