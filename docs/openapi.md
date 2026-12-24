# OpenAPI contract → generated chi router

Proxy HTTP surface is contract-first: multi-file specs in `pkg/api/` bundle into `pkg/api/openapi.yaml` — the source of truth. `make gen-api` generates the chi router, models, client and embedded spec in `pkg/proxy/internal/api/v1/v1.go`; `pkg/proxy/internal/adapters/http/server_adapter.go` implements the generated `ServerInterface` by delegating to handlers. `make spec-parity` and `make gen-api-check` guard drift between the bundle, generated code and served routes.

## Source layout

| Path | Purpose |
|---|---|
| `pkg/api/openapi.definitions.yaml` | Entry document: `info`, `servers`, `tags`, and the ordered `services:` list. |
| `pkg/api/services/<service>.yaml` | Per-service `paths` + `components`. Every file here **must** be listed under `services:`. |
| `pkg/api/common/_components.yaml` | Shared schemas merged into the bundle. |
| `pkg/api/common/_parameters.yaml` | Shared parameters merged into the bundle. |
| `pkg/api/openapi.yaml` | **Generated** bundle. Never hand-edit. |
| `pkg/api/oapi-codegen.yaml` | `oapi-codegen` config for the generated Go server/types/client package. |
| `pkg/api/cmd/openapi-bundle/` | Bundler command + bundler tests (`bundle_test.go`). |
| `pkg/api/*_test.go` | Spec contract, codegen-readiness, parity and helper tests. |
| `pkg/api/parity_allowlist.yaml` | Known, accepted router/spec drift. |
| `pkg/proxy/internal/api/v1/` | **Generated** Go code (`v1.go`) committed to the repo. Never hand-edit. |
| `pkg/proxy/internal/application/testdata/route_snapshot.txt` | Checked-in BE chi route snapshot, asserted equal to `BuildRouter` output by `TestBuildRouterSnapshot`. |

The bundler (`pkg/api/cmd/openapi-bundle`) refuses to run when:

- a `services/*.yaml` file exists but is not listed in `openapi.definitions.yaml#services`;
- a listed service file is missing;
- the same path key is declared in two service files.

Output is deterministic: bundling the same sources twice produces byte-identical YAML.

## In-app API reference viewer

MyDevStack ships a read-only Redoc viewer for the committed bundle:

- Open `http://localhost:3000/#/api-docs` (or click the API docs icon in the top bar, next to **About**).
- Spec source is `pkg/api/openapi.yaml`, read at Vite dev/build time by the `openapi-spec-chunks` plugin (`pkg/ui/vite-plugins/openapi-spec-chunks.ts`). There is no copy of the spec in `pkg/ui/public` and no `/openapi.yaml` proxy endpoint; backend routes are unchanged.
- Redoc standalone is bundled locally from the `redoc` npm package (`redoc/bundles/redoc.standalone.js`) and lazy-loaded with the `/api-docs` route — no CDN or network request is needed at runtime.
- The viewer supports light/dark styling, shows loading and parse/init error states, disables download buttons and telemetry, hides the Redocly attribution logo (no CDN request), and uses path-isolated Redoc routing so app hash route `/#/api-docs` remains unchanged.
- Vite dev allows reading `../api` via `server.fs.allow`; `pnpm run build` includes the viewer and lazy spec chunks in the production bundle. Storybook stories live at `API/OpenApiViewer`.

### Lazy delivery architecture (B-14)

The `/api-docs` route no longer imports the full `@openapi?raw` bundle. Instead, the build-time plugin splits the committed bundle into per-service chunks:

1. **Pure splitter** — `pkg/ui/src/components/api/openapiSplit.ts` (`splitOpenApiSpec`) splits a parsed OpenAPI document into one self-contained sub-spec per top-level tag. It is pure (never mutates input), deterministic (tag order follows `doc.tags`, then first-seen operation tags, then `Other`; slugs are stable and collision-disambiguated), and testable without Vite.
2. **Vite plugin** — `pkg/ui/vite-plugins/openapi-spec-chunks.ts` reads `pkg/api/openapi.yaml` once, parses it with `js-yaml`, and exposes two virtual modules:
   - `virtual:openapi-manifest` — lightweight `{ id, name, description?, operationCount }[]` manifest plus a static dynamic-import map (`() => import('virtual:openapi-service/<id>')`) so Rollup emits one lazy chunk per service.
   - `virtual:openapi-service/<id>` — the self-contained sub-spec for that service/tag.
   The plugin is registered in both `vite.config.ts` and `vitest.config.ts`. In the Docker frontend build the plugin still works because `pkg/api/openapi.yaml` is already copied to `/build/ui/pkg/api/openapi.yaml`; no Dockerfile change is needed. The `@openapi?raw` alias remains only for full-bundle contract tests (for example `openapiSpec.test.ts`), not for the `ApiDocs` route.
3. **Typed loader** — `pkg/ui/src/components/api/openapiServices.ts` exposes `getOpenApiServiceManifest()` and `loadOpenApiService(id)`; the latter validates the lazily loaded chunk with `validateOpenApiDocument` before returning it.
4. **Service selector** — `ApiDocs.vue` renders an accessible `<label for="api-docs-service-select">Service</label>` + `<select data-testid="api-docs-service-select">`. Options use the manifest service `name` as text and slug `id` as value; the first manifest entry (`Management`) is selected and loaded by default. Changing the selector lazy-loads only the selected service chunk and passes its spec to `OpenApiViewer`/Redoc.
   - Loading state: `data-testid="api-docs-loading"` with text `Loading API reference…`.
   - Error state: `data-testid="api-docs-error"` with message at `data-testid="api-docs-error-message"`.
   - A request token ignores stale chunk responses when the user switches services faster than chunks load, and on unmount.
   - Existing `data-testid="api-docs-view"`, the `API Docs` heading, dark theme, `/#/api-docs` route, and `OpenApiViewer` Redoc internal-link guard behavior are preserved.

### Split guarantees

- Every operation (`get`/`put`/`post`/`delete`/`options`/`head`/`patch`/`trace`) from the committed bundle appears in at least one service chunk; untagged operations are grouped under `Other`.
- Every chunk includes the transitive `#/components/...` `$ref` closure it needs (schemas, parameters, security schemes, including deep component pointers such as `.../properties/X`), cycle-safe; unresolved, unsupported or external `$ref`s throw during split/build. Every `$ref` resolves within its chunk.
- Top-level `openapi`/`swagger`, `info`, `servers`, `security`, `externalDocs`, the selected top-level tag metadata, and referenced `components.securitySchemes` are preserved. Operation tags are rewritten to the selected chunk tag so Redoc groups operations under that service.
- Path-level fields (`parameters`, `summary`, `description`, `servers`, ...) are preserved on included paths.
- Each chunk is strictly smaller than the full bundle; tests assert coverage, ref closure, determinism, no input mutation, and manifest/slug stability.

### Measured chunk sizes

`pnpm run build` before/after B-14:

| Asset | Before | After |
|---|---|---|
| `ApiDocs-*.js` | 831.93 kB (gzip 90.79 kB) | 24.07 kB (gzip 8.49 kB) |
| Service spec chunks | — (full spec in `ApiDocs`) | 29 lazy chunks, 3.03 kB (`management-*.js`) to 75.13 kB (`api-gateway-*.js`); e.g. `s3-*.js` 39.68 kB, `iam-*.js` 31.06 kB |
| `redoc.standalone-*.js` | 2,512.02 kB (gzip 737.11 kB) | 2,512.02 kB (gzip 737.11 kB) |

The full OpenAPI bundle is no longer present in the `ApiDocs` chunk (verified by schema-name scan of `dist/assets/ApiDocs-*.js`). The only remaining >500 kB Vite warning is `redoc.standalone-*.js`. **Explicit deferral:** Redoc dependency upgrade/replacement is out of scope for B-14; `chunkSizeWarningLimit` is not raised. Removing that warning requires a separate ticket (upgrade Redoc or replace the standalone bundle).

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

1. **Spec** — add the path/method under `pkg/api/services/<service>.yaml`. For a brand-new service file, add `services/<service>.yaml` to `services:` in `openapi.definitions.yaml` and declare a top-level tag. Use the router's exact path parameter names; give the operation a unique `operationId` (`<service><Verb><Resource>`), a declared `tag`, and a `2xx` response schema. Wildcard routes are handled only in generated postprocess (ECR `repositoryName`, ECS `taskArn`, SSM `path`).
2. **Router** — the route table comes from the generated chi server (`pkg/proxy/internal/api/v1`), mounted by `application.BuildRouter` through `ProxyHandler.RegisterGeneratedRoutes`. The generated `ServerInterface` is a compile-time interface; there is no manual route table — do not build a separate route list for tests.
3. **Bundle, lint, generate** — run `make openapi`, then `make openapi-lint` (keep 0 errors / 0 warnings), then `make gen-api` (pinned oapi-codegen v2.7.1; never hand-edit the bundle or generated file). Commit both `pkg/api/openapi.yaml` and `pkg/proxy/internal/api/v1/v1.go`.
4. **Adapter** — add the generated `ServerInterface` method to `pkg/proxy/internal/adapters/http/server_adapter.go`, delegating to the existing handler method (`var _ apiv1.ServerInterface = (*serverAdapter)(nil)` enforces the interface). Handler code owns body/query parsing and response contracts; the adapter must not reimplement them.
5. **Tests** — write handler unit/integration tests as usual (Dev owns these; no E2E). Add wildcard slash tests if the endpoint uses a wildcard. Parity itself is covered automatically by `pkg/api/parity_test.go`; `TestOpenAPIRouterParity` will fail on any new route or spec operation that has no counterpart, or on a parameter-name mismatch. No per-endpoint parity entry is needed — and new drift must not be added to the allowlist.
6. **Verify** — run `make gen-api-check`, `make spec-parity`, `make openapi-lint`, `go test ./pkg/proxy/... -count=1`, `go test ./pkg/api/... -count=1` and `make lint-proxy`. If you changed a GET read-operation contract, keep `pkg/api/spec_contract_test.go` green too.

## Parity route snapshot chain

`pkg/api` is a domain-neutral contract package and does not import backend `application`/`config` packages. Parity is therefore snapshot-mediated:

1. `TestBuildRouterSnapshot` (`pkg/proxy/internal/application`) builds the production chi router via `application.BuildRouter` and asserts the full route set equals `pkg/proxy/internal/application/testdata/route_snapshot.txt` (sorted `METHOD rawpath` lines).
2. `TestOpenAPIRouterParity` (`pkg/api/parity_test.go`) parses that checked-in snapshot (relative path `../proxy/internal/application/testdata/route_snapshot.txt`) and compares it against `pkg/api/openapi.yaml`, applying `parity_allowlist.yaml`.

`make spec-parity` runs both packages (`go test ./pkg/api/... ./pkg/proxy/internal/application/... -count=1 -v`) so the chain is unbroken: `v1.go` → `BuildRouter` → snapshot → parity vs spec. If a route set change is intentional, regenerate the snapshot with:

```bash
go test ./pkg/proxy/internal/application -run TestBuildRouterSnapshot -update-route-snapshot
```

## Regenerating the bundle

```bash
make openapi        # bundles sources into pkg/api/openapi.yaml
make spec-parity    # parity + allowlist + bundler completeness/determinism tests
make openapi-lint   # Redocly lint of the bundle (errors fail, warnings do not)
```

CI runs `make openapi && git diff --exit-code pkg/api/openapi.yaml` — a stale bundle fails the build. Never edit `openapi.yaml` directly.

## Generated Go API package

`pkg/proxy/internal/api/v1/v1.go` is generated from `pkg/api/openapi.yaml` with a pinned `oapi-codegen` version (`v2.7.1`, set as `OAPI_CODEGEN_VERSION` in the `Makefile`; never use `@latest`). It contains the models, client, embedded spec and chi-server bindings.

```bash
make gen-api          # regenerate pkg/proxy/internal/api/v1/v1.go
make gen-api-check    # regenerate and fail if the committed package is stale
```

The generated package is excluded from `golangci-lint` (`pkg/proxy/.golangci.yml`) and must never be edited by hand. CI runs `make gen-api-check`, which regenerates the package and fails if `git status --porcelain -- pkg/proxy/internal/api/v1` is not empty (stale tracked output or a missing/untracked generated file).

`make gen-api` is a two-stage pipeline around `oapi-codegen`:

1. **Prepare** — `scripts/openapi-codegen-postprocess prepare` writes a temporary codegen-safe copy of the bundle. It quotes bare YAML `null:` property keys (otherwise kin-openapi cannot parse them) and hoists deep property `$ref`s such as `#/components/schemas/RDSDBInstanceResponse/properties/DBInstance` into named component schemas. The committed spec is never modified.
2. **Generate + rewrite** — `oapi-codegen` runs with `pkg/api/oapi-codegen.yaml`, then `scripts/openapi-codegen-postprocess rewrite` rewrites **only** generated chi route patterns for wildcard path parameters:
   - `/{repositoryName}` → `/{repositoryName:*}`
   - `/{taskArn}` → `/{taskArn:*}`
   - `/{path}` → `/{path:*}`

   `chi.URLParam` names and generated parameter types are left untouched. The rewrite is deterministic, so the freshness check catches any drift.

   The embedded spec in `v1.go` is taken from the temporary codegen-safe copy made by `prepare` (hoisted `$ref`s, quoted bare `null:` keys), so it is semantically equivalent to the committed bundle but **not byte-identical** to it. `make gen-api-check` still guards generated-code determinism; never compare the embedded spec byte-for-byte with `openapi.yaml`.

### Wildcard path values

The OpenAPI spec stays valid with plain `{param}` templates; the greedy chi wildcards are introduced only in generated code. Because chi v5 wildcard nodes themselves only match one URL segment, `RegisterGeneratedRoutes` also installs `encodeWildcardPathSegments`: it rebuilds `r.URL.RawPath` from the decoded `URL.Path`, applying `url.PathEscape` to the remainder after each known wildcard prefix (ECR repositories/images/tags, ECS tasks, SSM parameters-by-path) before routing. Existing handlers decode the value again through `urlParam` (`url.QueryUnescape`), so ECR repository names with `/`, ECS task ARNs and SSM parameter paths such as `/app/db/password` keep working.

The generated chi wrappers bind path/query parameters best-effort via the checked-in override `scripts/openapi-codegen-postprocess/chi-middleware.tmpl`; they never reject a request before the existing handler, which remains the source of truth for validation and response shapes.

## Linting the bundle

`make openapi-lint` lints `pkg/api/openapi.yaml` with a pinned Redocly CLI (`@redocly/cli@2.93.0`, invoked via `npx --yes` so no global install is needed). It exits non-zero on **errors only**; warnings do not fail the build.

Lint uses the repo-root `redocly.yaml`, which extends Redocly's `recommended` ruleset and turns off two non-actionable rules: `operation-4xx-response` (generic 4xx responses are enforced by handlers, not the spec) and `no-server-example.com` (local-dev `localhost` server URL). The current baseline is **0 errors, 0 warnings**; keep it there. The pinned version keeps local and CI results reproducible; first run needs network access for `npx` to fetch the package.

## Allowlist policy

`pkg/api/parity_allowlist.yaml` records pre-existing, accepted drift so the migration can land before every service is cleaned up. The list is a debt ledger, **not** a suppression mechanism.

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

`.github/workflows/test.yml` runs a required `spec-parity` job with four gates: `make spec-parity`, bundle freshness (`make openapi && git diff --exit-code pkg/api/openapi.yaml`), `make gen-api-check`, and `make openapi-lint` (checkout, Go 1.26, Node 24, `go mod download` in `pkg/proxy` first). It runs in parallel with lint and unit tests — no `needs` — but is **not redundant**: the unit job only runs `pkg/proxy/internal/...` (excluding `/mocks` and `/api/v1`), so `pkg/api` spec/parity/bundler tests, bundle freshness, generated-code freshness and lint are separate critical guards. The lint gate fails on any Redocly error; the spec is kept at a 0-warning baseline. `make gen-api-check` fails when `pkg/proxy/internal/api/v1` is stale. Only the `e2e` job lists `spec-parity` in its `needs` (alongside lint/unit), so parity, generated-code freshness and lint all block E2E on drift.

## Optional pre-push hook

`make hooks` installs the project Git hook by setting `core.hooksPath` to `.githooks` (opt-in — never installed automatically, so developer config is untouched until you run it). The `.githooks/pre-push` hook:

1. Runs `make openapi` to regenerate the bundle.
2. If regeneration changes `pkg/api/openapi.yaml`, fails with a message telling you to run `make openapi`, commit the updated bundle, and retry. It does **not** auto-commit.
3. Runs `make openapi-lint`.

It does not run the full test suite. To undo, unset the config: `git config --unset core.hooksPath`.

**Bypass caveat:** `git push --no-verify` skips this hook (and all pre-push hooks). CI still runs the spec-parity and lint gates, so a bypassed drift is caught there — but do not rely on it; keep the bundle committed and clean locally.

## Roadmap

The Go side is now contract-first: the chi route table, models, client and embedded spec are generated from the bundle and guarded by parity plus a freshness check. The UI renders the committed bundle in-app at `/#/api-docs` as lazy per-service chunks (`OpenApiViewer` using bundled Redoc, no `/openapi.yaml` endpoint). Remaining work is the TypeScript client (`openapi-typescript`) and spec versioning; Redoc standalone chunk slimming is deferred to a separate ticket (see above).
