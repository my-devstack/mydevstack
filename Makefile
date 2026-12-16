
HASH := \#
FILE=./.env
ifneq ("$(wildcard $(FILE))","")
	include $(FILE)
	export $(shell grep -v '^$(HASH)' $(FILE) | sed 's/=.*//')
endif

.PHONY: help run-proxy run-ui build dist lint lint-proxy lint-ui test clean unit unit-coverage test-e2e openapi openapi-bundle openapi-lint gen-api gen-api-check hooks spec-parity compose-up compose-up-floci compose-up-ministack compose-down

# Pinned oapi-codegen version (never use @latest).
OAPI_CODEGEN_VERSION := v2.7.1

.DEFAULT_GOAL := help

help:
	@echo "Available commands:"
	@echo "  make run-proxy     - Run the Go proxy backend"
	@echo "  make run-ui     - Run the Vue UI dev server"
	@echo "  make build      - Build production binaries and dist"
	@echo "  make dist     - Build production dist (UI)"
	@echo "  make lint     - Run lint on all (proxy + UI)"
	@echo "  make lint-proxy - Run golangci-lint on proxy"
	@echo "  make lint-ui  - Run ESLint on UI"
	@echo "  make test     - Run tests on proxy"
	@echo "  make unit    - Run unit tests on proxy"
	@echo "  make test-e2e  - Run E2E tests on UI"
	@echo "  make mockery - Generate mocks for proxy"
	@echo "  make openapi-lint - Lint bundled OpenAPI spec (errors fail, warnings do not)"
	@echo "  make gen-api - Regenerate pkg/proxy/internal/api/v1 from pkg/proxy/api/openapi.yaml (pinned oapi-codegen $(OAPI_CODEGEN_VERSION))"
	@echo "  make gen-api-check - Regenerate generated API package and fail if stale"
	@echo "  make hooks   - Install opt-in Git hooks (.githooks/pre-push)"

run-proxy:
	go mod tidy && go run ./pkg/proxy/cmd/server

run-ui:
	cd pkg/ui && pnpm run dev

compose-up:
	docker compose -f examples/docker-compose/docker-compose.yml up -d

compose-up-floci:
	docker compose -f examples/docker-compose/docker-compose-floci.yml up -d

compose-up-ministack:
	docker compose -f examples/docker-compose/docker-compose-ministack.yml up -d

compose-down:
	docker compose -f examples/docker-compose/docker-compose.yml down

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o mydevstack-proxy-linux-amd64 ./pkg/proxy/cmd/server
	CGO_ENABLED=0 GOARCH=amd64 go build -o mydevstack-proxy-darwin-amd64 ./pkg/proxy/cmd/server
	GOOS=windows GOARCH=amd64 go build -o mydevstack-proxy-windows-amd64.exe ./pkg/proxy/cmd/server
	cd pkg/ui && pnpm run build

dist:
	cd pkg/ui && pnpm run build

lint: lint-proxy lint-ui

lint-proxy:
	cd pkg/proxy && $$(go env GOPATH)/bin/golangci-lint run

lint-ui:
	cd pkg/ui && pnpm run lint

test:
	go test ./pkg/proxy/...

mockery:
	cd pkg/proxy && mockery && go mod tidy

test-e2e:
	cd pkg/test && pnpm exec playwright test

unit:
	go mod tidy
	go test $(shell go list ./pkg/proxy/internal/... | grep -v /mocks | grep -v /api/v1) -race -coverprofile .testCoverage.txt -v 2>&1

unit-coverage: unit ## Runs unit tests and generates a html coverage report
	go tool cover -html=.testCoverage.txt -o unit.html

openapi-bundle: ## Bundle multi-file OpenAPI spec into single self-contained YAML
	go run ./pkg/proxy/cmd/openapi-bundle

openapi: openapi-bundle ## Alias for openapi-bundle

openapi-lint: ## Lint bundled OpenAPI spec with pinned Redocly CLI (errors fail; warnings do not)
	npx --yes @redocly/cli@2.93.0 lint pkg/proxy/api/openapi.yaml --config redocly.yaml --max-problems=5000

gen-api: ## Regenerate Go API package from bundled OpenAPI spec (pinned oapi-codegen)
	@tmp=$$(mktemp); \
	trap 'rm -f "$$tmp"' 0 1 2 3 15; \
	go run ./scripts/openapi-codegen-postprocess prepare pkg/proxy/api/openapi.yaml "$$tmp" && \
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) -config pkg/proxy/api/oapi-codegen.yaml "$$tmp" && \
	go run ./scripts/openapi-codegen-postprocess rewrite pkg/proxy/internal/api/v1/v1.go

gen-api-check: ## Fail if committed generated API package is stale
	@$(MAKE) --no-print-directory gen-api
	@test -z "$$(git status --porcelain -- pkg/proxy/internal/api/v1)" || { \
		echo "pkg/proxy/internal/api/v1 is stale; run 'make gen-api' and commit the result" >&2; \
		git status --porcelain -- pkg/proxy/internal/api/v1 >&2; \
		exit 1; \
	}

hooks: ## Install opt-in Git hooks (core.hooksPath=.githooks)
	git config core.hooksPath .githooks
	@echo "Git hooks installed from .githooks (core.hooksPath=.githooks)"

spec-parity: ## Run OpenAPI<->chi router parity + bundler completeness tests
	go test ./pkg/proxy/api/... ./pkg/proxy/cmd/openapi-bundle/... -count=1 -v
