# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.20.1] - 2027-01-02

### Changed
- **OpenAPI spec version** — bumped to `1.20.1` (bundle + generated `v1.go` regenerated)
- **MCP server version** — `ServerVersion` set to `1.20.1`, aligned with OpenAPI `info.version` and release version

### Fixed
- **Firehose UI Usage Examples** (B-42) — now shows 4 language tabs (AWS CLI, JavaScript, Python, Go) with equivalent list/create/put-record/describe/delete snippets, replacing operation-type tabs (PutRecord / Verify in S3) and adding the missing Go example

## [1.20.0] - 2027-01-01

### Added
- **Firehose (Amazon Data Firehose)** (B-34–B-40) — OpenAPI contract (`pkg/api/services/firehose.yaml`) + generated API bundle and `v1.go`; AWS adapter and `FirehosePort` with delivery stream create/describe/list/delete, destination update, encryption start/stop, single-record put, and tag operations; HTTP handlers wired via generated `ServerInterface` (11 `/firehose` routes)
- **MCP Firehose tools** (B-37) — 11 `firehose_` tools with typed schemas, annotations, read-only guard, coverage/registration guards, and `docs/mcp.md` tool table; total **421 tools across 28 service registrations**
- **Firehose UI** (B-38–B-39) — Vue API client, composable, delivery stream list/detail/create components with Storybook stories, unit + integration tests, and `/#/services/firehose` view
- **Firehose local-dev docs, Compose + CI flush env** (B-40) — `FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT=1` in Floci Compose stack, CI E2E, and Docker examples; flushing/buffering guidance in `docs/getting-started.md` and `docs/troubleshooting.md`; stale tool/service counts updated to 421 / 28
- **Health MCP status** (B-41) — `GET /health` now returns `mcp_enabled`, `mcp_status` (`disabled|running|error|stopped`) and `mcp_endpoint` in both 200 and 503 payloads, backed by live MCP runtime state; `HealthResponse` schema and `docs/configuration.md` updated

### Changed
- **OpenAPI spec version** — bumped to `1.20.0` (bundle + generated `v1.go` regenerated)
- **MCP server version** — `ServerVersion` set to `1.20.0`, aligned with OpenAPI `info.version` and release version

### Fixed
- **SQS FIFO queue create** — payload sends `FifoQueue` attribute (was `QueueFifoQueue`)
- **SQS create modal** — resets form state on open (`watch(..., { immediate: true })`)
- **E2E flake hardening** — response-anchored waits and stable locators in `sqs`, `iam` and `apigateway` specs
- **MCP smoke (Kinesis)** — missing-stream assertion accepts current Floci wording

## [1.19.0] - 2026-12-25

### Added
- **MCP server** (B-29) — opt-in Streamable HTTP server at `/mcp` (`MCP_ENABLED=false` by default, `MCP_HOST` single `host:port`, default `127.0.0.1:8082`), graceful shutdown, `READ_ONLY_MODE=true` guard for mutating tools, titles/descriptions/`readOnlyHint`/`destructiveHint` annotations, structured JSON results
- **MCP S3 tools** (B-29) — 27 `s3_` tools
- **MCP service batch 1** (B-30) — 125 tools across 9 services (`apigateway_`, `dynamodb_`, `dynamodbstreams_`, `msk_`, `cloudformation_`, `rds_`, `sns_`, `ssm_`, `ecs_`)
- **MCP service batch 2** (B-31) — 135 tools across 9 services (`vpc_`, `iam_`, `ec2_`, `cloudfront_`, `sqs_`, `secretsmanager_`, `cloudwatchlogs_`, `cloudwatch_`, `stepfunctions_`); CI MCP smoke (`pnpm run test:mcp`) with `MCP_ENABLED=true`
- **MCP service batch 3** (B-32) — 123 tools across 8 services (`cognito_` 34, `sesv2_` 17, `kinesis_` 15, `lambda_` 12, `kms_` 12, `elasticache_` 12, `ecr_` 11, `opensearch_` 10); total **410 tools across 27 service registrations**, documented in `docs/mcp.md` with quirks, pagination, and sample calls
- **OpenAPI lazy spec chunks + service selector** (B-14) — in-app API docs load per-service spec chunks on demand with service filtering
- **RapiDoc viewer** (B-28) — RapiDoc replaces Redoc in the in-app `/#/api-docs` view
- **Docs, Docker examples, agent guidance** — MCP opt-in env (`MCP_ENABLED`, `MCP_HOST`) and port `8082:8082` in all `examples/docker-compose/*.yml` plus examples README and root README Docker note; `AGENTS.md` and `ADDING_SERVICES.md` require MCP tools, tests, registration, coverage guards, `docs/mcp.md` tool table, and QA smoke for every new service

### Changed
- **OpenAPI spec version** — bumped to `1.19.0` (bundle + generated `v1.go` regenerated)
- **MCP server version** — `ServerVersion` set to `1.19.0`, aligned with OpenAPI `info.version` and release version
- **docs/mcp.md** — full tool list updated to 410 tools (27 registrations), including 8 batch-3 service tool tables

### Fixed
- **CI / E2E MCP opt-in** — explicit `MCP_ENABLED=true` set for server startup and MCP smoke job
- **Go coverage headroom** — targeted unit tests restored coverage from 79.73% to >= 91% after MCP expansion (CI threshold >= 90%)

## [1.18.0] - 2026-12-17

### Added
- **OpenAPI as source of truth** (B-12) — Go API package (`pkg/proxy/internal/api/v1/v1.go`) generated from bundled spec with pinned `oapi-codegen` v2.7.1; generated handlers wired into chi router via `server_adapter.go`, replacing hand-written per-service route registration; `gen-api` / `gen-api-check` Makefile targets plus CI staleness check
- **Wildcard route handling** — generated chi-compatible wildcard path adapter (`wildcard_path.go`) with tests, preserving `{param:*}` routes defined in the spec
- **Shared contract package** — OpenAPI sources, generated bundle, and bundler moved to `pkg/api/` (`pkg/api/cmd/openapi-bundle`); spec↔router parity checked against backend route snapshot; contract-first workflow documented in `docs/openapi.md` and `AGENTS.md`
- **In-app API docs** (B-10) — `/#/api-docs` view renders bundled spec via locally bundled Redoc standalone, lazy-loaded with light/dark styling; topbar link added
- **S3 version browsing** (B-20) — `GET /s3/buckets/{bucket}/versions` endpoint and UI version-history list (`S3VersionsList`) with unit, integration, and E2E tests
- **Agent guidance** (B-11/B-19) — new `AGENTS.md` with repo map, conventions, gates, and delegation rules; docs aligned with `pkg/api` layout

### Changed
- **OpenAPI warning burn-down** (B-18) — removed 25 unused component schemas; added `redocly.yaml` disabling non-actionable `operation-4xx-response` and `no-server-example.com` rules; lint baseline 0 errors / 0 warnings; regenerated bundle and `v1.go`
- **Coverage excludes generated API** — generated `v1.go` excluded from Go coverage and lint (generated file, not hand-written code); coverage 93.4%
- **OpenAPI spec version** — bumped to `1.18.0`
- **Docs contract-first workflow** (B-19) — `README.md`, `CONTRIBUTING.md`, `ADDING_SERVICES.md`, `docs/openapi.md`, `docs/development.md`, and `AGENTS.md` describe spec → bundle → lint → generate → implement → gates procedure
- **CI spec-parity gate** — `spec-parity` job documented as REQUIRED: bundle freshness, `make gen-api-check`, spec parity, and lint; unit job excludes `pkg/api` and generated API package

### Fixed
- **Redoc in-app viewer** (B-10) — path-isolated Redoc routing keeps hash route `/#/api-docs` working instead of 404; Redoc standalone bundled from npm package, CDN logo/request removed
- **S3 versioned bucket delete** (B-21) — `DELETE /s3/buckets/{bucket}` purges objects, versions, and delete markers before deletion, avoiding `BucketNotEmpty`

### Breaking
- `DELETE /s3/buckets/{bucket}` now always purges all objects, object versions, and delete markers before deleting the bucket (B-21, user-approved); previously failed with `BucketNotEmpty` on versioned buckets. Callers needing to retain data must remove contents explicitly first.

## [1.17.1] - 2026-12-16

### Added
- **OpenAPI↔chi parity foundation** (B-02) — shared `BuildRouter` seam (`internal/application`) used by production and tests; bidirectional router/spec parity test; `pkg/proxy/api/parity_allowlist.yaml` (empty; policy: list only shrinks, stale/expired entries fail); bundler completeness + duplicate guards; `make spec-parity` target and `spec-parity` CI job; codegen-readiness warnings; new parity guide at `docs/openapi.md`
- **CI doc link check** (B-08) — dependency-free `scripts/check-doc-links.mjs` validates markdown relative links and GitHub-style heading anchors across `docs/`; new `doc-links` CI job in `.github/workflows/test.yml`
- **OpenAPI lint gate** (B-17) — `make openapi-lint` (pinned Redocly CLI; errors fail, warnings do not) added to CI plus opt-in `.githooks/pre-push` hook (`make hooks`) that regenerates the bundle, fails on a stale/uncommitted `pkg/proxy/api/openapi.yaml`, then lints before push

### Changed
- **Spec/router alignment** (B-03) — ECS spec-only unimplemented endpoints removed; API Gateway `GET` single route documented; SSM parameter routes `{path:*}` normalized; parity allowlist burned down to empty
- **S3 E2E deflake** (B-06) — response-anchored waits replacing `networkidle`, pagination-safe bucket selection, row-scoped folder/bucket locators, Floci cleanup (`pkg/test/e2e/services/s3.spec.ts`, `pkg/test/e2e/helpers/s3.ts`); tests only, no product code change
- **Go coverage headroom** (B-07) — targeted adapter tests raise Go coverage 91.0% → 93.5%; tests only, no product code change
- Dependency bumps since 1.17.0
- Playwright upgraded for Ubuntu 26.04 runners
- Docs fixes — Vite proxy path list and Secrets Manager config path corrected; `docs/openapi.md` linked from README and development guide (B-02)

### Fixed
- **Bundled OpenAPI generation** (B-16) — fixed common-file `$ref` rewrite/merge into internal bundle pointers; added self-contained-bundle validation and bundler tests (`bundle_test.go`); regenerated `pkg/proxy/api/openapi.yaml` and service specs

### Removed
- **Deprecated POST read twins** (B-01) — 11 legacy POST paths removed after one release of deprecation:
  - API Gateway: `POST /apigateway/apis/{apiId}/invoke-url` (v2), `POST /apigateway/rest-apis/{restApiId}/invoke-url`
  - CloudWatch: `POST /cloudwatch/metrics/statistics`
  - DynamoDB Streams: `POST /dynamodb-streams/streams/{streamArn}/shards/{shardId}/iterator`, `POST .../records`
  - ECR: `POST /ecr/images/batch-get/{repositoryName:*}`
  - IAM: `POST /iam/policies/get`
  - Kinesis: `POST /kinesis/streams/{streamName}/shards/{shardId}/iterator`
  - Secrets Manager: `POST /secrets-manager/random-password`
  - SSM: `POST /ssm/parameters/batch`, `POST /ssm/tags/list`
- `markDeprecated` helper and OpenAPI POST twin definitions removed
- Note: `POST /cloudwatch/metrics/data` is retained as UI fallback for `GetMetricData` when the encoded query exceeds 6000 chars

### Breaking
- Legacy POST paths listed above (B-01) now return `405`/`404`; clients must switch to the corresponding `GET` endpoints (see `docs/configuration.md` read-only section)

## [1.17.0] - 2026-11-05

### Added
- **Read-only mode** — `READ_ONLY_MODE` env var, `read_only_mode` config, and `read_only_mode` field in `/health` response; mutating requests return `403 {"error":"Action not allowed: server is in read-only mode","code":"READ_ONLY"}` (except `POST /proxy/region`); UI banner plus disabled create/edit/delete controls
- **Dedicated docs tree** — `docs/` with getting-started, configuration, upgrade, troubleshooting, and development guides
- **Docker Compose examples** — `examples/docker-compose/` with LocalStack, FloCi, and MiniStack stacks plus Makefile compose targets

### Changed
- **Read endpoints switched to `GET`** — DynamoDB Streams iterator/records, ECR `batch-get-image`, CloudWatch metrics statistics/data, API Gateway invoke URL (REST + HTTP), SSM parameters/tags, IAM policy get, Kinesis shard iterator, Secrets Manager random password; legacy POST twins retained for one release and marked deprecated at all layers (`// Deprecated:` in Go, `Deprecation: true` + `Warning` headers, OpenAPI `deprecated: true`)
- OpenAPI service specs updated and bundle regenerated
- Dependency bumps

### Fixed
- **Secrets Manager random-password UI** — endpoint called `/secretsmanager/...` (404) — corrected to `/secrets-manager/...`

## [1.16.0] - 2026-10-26

### Added
- **S3 folder view** — folder navigation in object listing
- **S3 recursive folder delete**

### Changed
- Dependency bumps

### Fixed
- Missing links on dashboard

## [1.15.1] - 2026-10-04

### Added
- **S3 folder upload**

### Fixed
- SES CRUD
- Flaky E2E tests

## [1.15.0] - 2026-10-01

### Added
- **CloudFront support**

### Changed
- Dependency bumps

## [1.14.1] - 2026-09-22

### Added
- Active tab preserved across page reload

### Fixed
- API Gateway JWT authorizer not listed

## [1.14.0] - 2026-09-21

### Added
- Edit and view details for API Gateway components

### Changed
- Dependency bump

### Fixed
- Version-check memory leak with no internet connection

## [1.13.0] - 2026-09-14

### Added
- **API Gateway Authorizers CRUD** — full authorizer management for REST and HTTP APIs:
  - V2 HTTP API authorizers: JWT, Lambda, IAM
  - V1 REST API authorizers: TOKEN, REQUEST
  - All CRUD operations (create, read, update, delete)
- TypeScript API client, composable, and Vue components for authorizers
- Go tests: 2118 pass, Vue tests: 4740 pass, E2E: 9 pass

## [1.12.2] - 2026-09-06

### Fixed
- **Proxy backend resolution** — fixed backend resolution in proxy
- **E2E KMS** — fixed KMS end-to-end tests

## [1.12.1] - 2026-09-06

### Fixed
- **Runtime backend host derivation** — fixed remote/docker access for backend host derivation

### Changed
- Dependency bumps

## [1.12.0] - 2026-08-27

### Added
- **ECR and ECS support** — full container registry and compute management
- **Proxy update server command** — server command updates

## [1.11.0] - 2026-08-24

### Added
- **Cognito** — full User Pools management:
  - User Pools CRUD, Users CRUD (with password reset)
  - Groups CRUD and group membership management
  - User Pool Clients (create, edit, delete)
  - Resource Servers (create, describe, delete)
  - User Pool tags (add/remove/list)
  - Per-user Test Login modal (AdminInitiateAuth)
- **Test coverage increase** — Vue unit tests across DynamoDB, Lambda, Cognito

## [1.10.1] - 2026-08-22

### Changed
- Dependency bumps (Go + Node)

## [1.10.0] - 2026-07-26

### Added
- **VPC integrated within other services** — VPC selector (VPC, Subnet, Security Group) is now accessible directly from EC2, RDS, Lambda, ElastiCache, MSK, and OpenSearch views, not just the VPC standalone view

## [1.9.0] - 2026-07-01

### Added
- **VPC standalone service** — VPC migrated from EC2 tabs to its own `/services/vpc` view with all 7 entity tabs (VPCs, Subnets, Route Tables, IGWs, NATGWs, NACLs, Flow Logs)
- Horizontal scroll on tab lists for better UX

### Fixed
- Missing expanded VPC/Subnet destructuring in EC2 view
- EC2 test coverage improvements

## [1.8.0] - 2026-05-29

### Added
- **S3 Lifecycle Rules** — support for adding and managing bucket lifecycle rules

## [1.7.0] - 2026-05-21

### Added
- **Proxy HTTP Handler Refactor** — replaced chi-based HTTP handler with a new REST design aligned with OpenAPI spec
- **OpenAPI-driven proxy** — all backend routes generated/validated against OpenAPI service definitions
- Configuration now loaded exclusively from environment variables (config.yaml env substitution)

### Fixed
- DynamoDB Streams caching and context handling

## [1.6.2] - 2026-05-21

### Fixed
- Release Docker version using pnpm

## [1.6.1] - 2026-05-19

### Added
- **UI test coverage improvements** — Vue unit tests added across multiple services

## [1.6.0] - 2026-05-16

### Added
- UI linting fixes and cleanup

## [1.5.0] - 2026-05-15

### Added
- **MSK and OpenSearch MiniStack scope** — UI shows a warning banner and disables create actions when running on MiniStack

## [1.4.0] - 2026-05-14

### Added
- Documentation improvements (ARCHITECTURE.md, CONCERNS.md updated)

## [1.3.2] - 2026-05-12

### Added
- Missing usage examples in UI

## [1.3.1] - 2026-05-11

### Added
- UI style fixes and improvements

## [1.3.0] - 2026-05-10

### Added
- Release pipeline improvements

## [1.2.2] - 2026-05-08

### Fixed
- Release notes display

## [1.2.1] - 2026-05-08

### Fixed
- Release notes display

## [1.2.0] - 2026-05-08

### Added
- Various service improvements (from tag message: "FIX: resolve No previous tags found")

## [1.1.0] - 2026-05-07

### Added
- **S3 creation and details improvements** — enhanced bucket creation flow and detail views

## [1.0.0] - 2026-05-05

### Added

- Initial production release with support for 18 AWS services:
  - S3 (Buckets & Objects, Presigned URLs)
  - Lambda (Functions, Invocations)
  - DynamoDB (Tables, Items)
  - DynamoDB Streams (Stream records, shards)
  - SQS (Queues, Messages)
  - SNS (Topics, Subscriptions, Publishing)
  - IAM (Users, Roles, Groups, Policies)
  - KMS (Keys, Encryption, Decryption)
  - Secrets Manager
  - SSM (Parameter Store, SecureString)
  - CloudWatch (Logs, Metrics, Alarms, Dashboards)
  - API Gateway (REST & HTTP APIs, Integrations)
  - Kinesis (Streams, Shards, Records)
  - CloudFormation (Stacks, Templates, Resources)
  - Cognito (User Pools)
  - ElastiCache (Redis Server Groups, Cache Nodes)
  - RDS (Databases, Instances, Snapshots)
  - Step Functions (State Machines, Executions)
- Dashboard with service overview
- Dark/Light mode support
- Settings page for endpoint configuration
- Responsive design

## [0.1.2] - 2026-04-23

### Fixed
- Lambda execution on API Gateway

## [0.1.1] - 2026-04-22

### Added
- Basic IAM operations (Users, Roles, Groups, Policies)

## [0.0.12] - 2026-04-22

### Added
- API Gateway mock creation improvements

## [0.0.11] - 2026-04-22

### Added
- UI improvements

## [0.0.10] - 2026-04-20

### Added
- Modular Monolith app refactor

## [0.0.9] - 2026-04-20

### Fixed
- UI path for release

## [0.0.8] - 2026-04-19

### Fixed
- Docker permission issues

## [0.0.7] - 2026-04-18

### Added
- Docker Compose examples for MiniStack and FloCi

## [0.0.6] - 2026-04-16

### Changed
- Tag version updates

## [0.0.5] - 2026-04-14

### Added
- ElastiCache support

## [0.0.4] - 2026-04-14

### Added
- Service version bumps

## [0.0.3] - 2026-04-13

### Added
- Initial service version

## [0.0.2] - 2026-04-13

### Added
- Docker Compose examples for MiniStack and FloCi

## [0.0.1] - 2026-04-12

### Added
- First release
