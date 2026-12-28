# go.mod pins the toolchain; put its go first on PATH so tools that shell out
# to go (coverage of packages without tests) use the same version.
export PATH := $(shell go env GOROOT)/bin:$(PATH)

GOLANGCI_LINT := ./bin/golangci-lint
GOLANGCI_LINT_VERSION := v2.15.0
SQLC := ./bin/sqlc
SQLC_VERSION := v1.30.0
AIR := ./bin/air
AIR_VERSION := v1.67.4

# Packages whose statements count toward the coverage gates.
FRAMEWORK_PKGS := ./framework/...
APP_PKGS := ./app/...

.PHONY: test-sweep e2e pseudo-locale tools lint-tools fmt lint lint-go lint-web test test-go test-cloud test-self-host warm-arch test-timing test-web test-dev cover cover-app services gen seed sqlc views build build-cloud dev dev-server dev-web dev-widget dev-db web-build web-test

APP ?= dimmi

services:
	docker compose up -d --wait

tools: lint-tools
	GOBIN=$(CURDIR)/bin go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	GOBIN=$(CURDIR)/bin go install github.com/air-verse/air@$(AIR_VERSION)
	pnpm install
	pnpm exec playwright install chromium

lint-tools:
	GOBIN=$(CURDIR)/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

# Compiles database/queries into app/models (sqlc.yaml).
sqlc:
	$(SQLC) generate

# Compiles the templ views in resources/views, with the templ version go.mod pins.
TEMPL := go run github.com/a-h/templ/cmd/templ@$(shell go list -m -f '{{.Version}}' github.com/a-h/templ)
views:
	$(TEMPL) fmt resources/views
	$(TEMPL) generate -path resources/views

fmt:
	$(GOLANGCI_LINT) fmt
	pnpm format

# Dev-only commands (make:* generators, route:lint) sit behind the dev build
# tag, so lint and tests run once without it and once with it.
lint: lint-go lint-web

lint-go:
	$(GOLANGCI_LINT) config verify
	$(GOLANGCI_LINT) run ./...
	$(GOLANGCI_LINT) run --build-tags dev ./...
	$(GOLANGCI_LINT) run --build-tags cloud ./...
	go vet -tags emailmatrix ./tests/emailmatrix/...

lint-web:
	pnpm lint
	pnpm typecheck

# Tests find their services through dimmi.test.yaml; TEST_CONFIG picks
# another file, and a variable already in the environment wins.
TEST_CONFIG ?= dimmi.test.yaml
WITH_ENV := eval "$$(TEST_CONFIG=$(TEST_CONFIG) sh scripts/test-env.sh)" &&

test: test-cloud test-self-host test-timing test-web test-dev

# SHARD=2/4 runs only the second of four even parts of a pass's packages,
# so CI can spread a pass across machines; without it the whole pass runs.
SHARD ?=
SHARD_PKGS = $(if $(SHARD),"$$(node scripts/test-shard.ts $(1) $(SHARD) $(2))","$(2)")

# Every package as the cloud runs it: the cloud build, connected as the
# application role, so row level security applies to every query.
test-cloud:
	pkgs=$(call SHARD_PKGS,-tags cloud,./...) && $(WITH_ENV) \
		DIMMI_TEST_APPLICATION_ROLE=1 go test -race -shuffle=on -tags cloud $$pkgs

# The self-hosted build, connected as the tables' owner, on the packages
# that differ between the editions (scripts/edition-packages.ts). The
# rest compile to the same code in both and test-cloud covers them. They
# share one machine, so on a slow runner the largest take over 15 minutes.
test-self-host:
	pkgs="$$(node scripts/edition-packages.ts)" && $(WITH_ENV) go test -race -shuffle=on -timeout=25m $$pkgs

# Every package in the self-hosted build as the tables' owner.
test-go:
	$(WITH_ENV) go test -race -shuffle=on ./...

# Timing comparisons skip themselves under the race detector, which distorts
# them, so they get a pass of their own without it, one test at a time so no
# comparison shares the machine with another.
test-timing:
	$(WITH_ENV) go test -count=1 -p=1 -parallel=1 -run 'TestEnumerationTiming|TestPasswordResetUpdate|TestAudienceBudget' ./tests/feature/auth/ ./tests/feature/access/

# Compiles what tests/arch builds, a plain linux binary, so CI's shared
# test build cache holds it and the arch tests only link.
warm-arch:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/dimmi ./tests/arch/testdata/sizeapp ./tests/arch/testdata/samlapp

test-web:
	pnpm test

# The mobile app has its own packages and lockfile. pnpm lint covers its
# style with the rest.
.PHONY: mobile-check
mobile-check:
	cd mobile && pnpm install --frozen-lockfile
	cd mobile && pnpm typecheck
	cd mobile && pnpm test
	cd mobile && EXPO_OFFLINE=1 CI=1 pnpm exec expo export --platform ios --platform android --output-dir dist

test-dev:
	$(WITH_ENV) go test -race -tags dev ./framework/foundation/...

# Drops the databases and roles killed test runs left on the test server.
test-sweep:
	$(WITH_ENV) DIMMI_DATABASE__URL="$$DATABASE_URL" DIMMI_REDIS__URL="$$REDIS_URL" go run -tags dev ./cmd/$(APP) test:sweep

# Runs a dev-only command, e.g. make gen ARGS="make:action CloseTicket".
gen:
	go run -tags dev ./cmd/$(APP) $(ARGS)

# Seeds the local development database (Stowline and Lumen). Pass flags via
# SEED_ARGS, e.g. make seed SEED_ARGS="--only stowline --size medium --reset".
seed: dev-db
	go run -tags dev ./cmd/$(APP) migrate
	go run -tags dev ./cmd/$(APP) db:seed $(SEED_ARGS)

cover:
	$(WITH_ENV) go test -race -count=1 -coverpkg=$(FRAMEWORK_PKGS) -coverprofile=coverage.out ./framework/...
	go tool cover -func=coverage.out | tail -1

# Business logic is covered by the integration tests under tests/, so the
# app gate measures app packages while those run. Generated queries are
# left out of the profile.
cover-app:
	$(WITH_ENV) go test -race -count=1 -coverpkg=$(APP_PKGS) -coverprofile=coverage-app.out ./tests/...
	$(WITH_ENV) go test -race -count=1 -tags cloud -coverpkg=$(APP_PKGS) -coverprofile=coverage-app-cloud.out ./tests/...
	tail -n +2 coverage-app-cloud.out >> coverage-app.out
	grep -v -e '\.sql\.go:' -e 'app/models/db\.go:' -e 'app/models/models\.go:' coverage-app.out > coverage-app.filtered.out
	go tool cover -func=coverage-app.filtered.out | tail -1

# Local development: the Go server on :8080, rebuilt by air on every Go
# change, the Vite dev server on :5173 for hot updates of the browser
# app, and the messenger rebuilt into public/widget whenever its source
# changes, which air picks up through the widget manifest. Open
# http://localhost:8080/d. Settings come from dimmi.yaml, copied from
# dimmi.example.yaml on first run. `make dev TAGS=cloud` runs the cloud
# edition.
dev: dev-db pseudo-locale
	@test -f dimmi.yaml || cp dimmi.example.yaml dimmi.yaml
	$(MAKE) -j3 dev-server dev-web dev-widget

dev-server:
	$(AIR) --build.cmd "go build -tags '$(TAGS)' -o ./tmp/dimmi ./cmd/dimmi"

dev-web:
	pnpm dev

dev-widget:
	node --watch-path=resources/widget scripts/build-widget.ts

dev-db:
	@docker compose exec -T postgres psql -U postgres -tAc "SELECT 1 FROM pg_database WHERE datname = 'dimmi'" | grep -q 1 \
		|| docker compose exec -T postgres psql -U postgres -c 'CREATE DATABASE dimmi'

# Builds both binaries with the browser app embedded: bin/dimmi, the
# self-hosted edition operators run, and bin/dimmi-cloud, the cloud
# edition with the cloud-only code.
build: web-build
	go build -trimpath -o bin/dimmi ./cmd/dimmi
	go build -trimpath -tags cloud -o bin/dimmi-cloud ./cmd/dimmi

# Builds only the cloud binary, which is the one the end-to-end tests run.
build-cloud: web-build
	go build -trimpath -tags cloud -o bin/dimmi-cloud ./cmd/dimmi

# Builds the browser app into public/build, which the next go build embeds.
web-build:
	pnpm build

web-test:
	pnpm typecheck
	pnpm test

# End-to-end tests: builds the cloud binary, then drives Chromium in light
# and dark against the release cloud binary, started fresh on :18090
# with its own database (tests/e2e/server.ts). Needs `make services`.
# E2E_ARGS passes options to Playwright, such as --shard=1/3.
e2e: pseudo-locale build-cloud
	pnpm e2e $(E2E_ARGS)

# Checks the infrastructure code without reaching any account: credentials
# are hidden from the toolchain, so a machine that holds some cannot use them
# by accident. deploy/cdk and deploy/dns have their own lockfiles and are not
# part of the browser app.
INFRA_ENV := env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN -u AWS_PROFILE -u AWS_DEFAULT_PROFILE \
	AWS_SHARED_CREDENTIALS_FILE=/dev/null AWS_CONFIG_FILE=/dev/null AWS_EC2_METADATA_DISABLED=true \
	CDK_DISABLE_CLI_TELEMETRY=true

.PHONY: infra-check email-matrix

infra-check:
	cd deploy/cdk && pnpm install --frozen-lockfile
	cd deploy/cdk && $(INFRA_ENV) pnpm run typecheck
	cd deploy/cdk && $(INFRA_ENV) pnpm run synth:all
	cd deploy/cdk && $(INFRA_ENV) pnpm run test
	cd deploy/dns && pnpm install --frozen-lockfile
	cd deploy/dns && $(INFRA_ENV) pnpm run typecheck
	cd deploy/dns && $(INFRA_ENV) pnpm run test
	go test -count=1 ./tests/arch/ -run '^TestDeploy'

# Sends real mail through real mailboxes and refuses to start without their
# credentials. Each run needs the owner's approval. ARGS takes -adapter <name>
# and -record, for example make email-matrix ARGS="-adapter postmark -record".
email-matrix:
	EMAIL_MATRIX_ARGS="$(ARGS)" EMAIL_MATRIX_ROOT="$(CURDIR)" \
		go test -tags emailmatrix -count=1 -timeout 3h -v -run '^TestEmailMatrix$$' ./tests/emailmatrix/
# The pseudo locale en-XA, generated from the English messages for
# development and the end-to-end tests; never checked in or served by a
# release, whose app.locales leaves it out.
pseudo-locale:
	node scripts/pseudo-locale.ts

# Rewrites dimmi.example.yaml from the configuration structs: every
# setting at its default beside its DIMMI_ variable, keeping the values
# the file sets for local development. Run after adding a setting.
.PHONY: config-example
config-example:
	UPDATE_GOLDEN=1 go test -count=1 ./tests/contracts/ -run 'TestExampleConfigurationListsEverySetting'

# Public API and SDK contracts (AGENTS.md, contracts/VERSIONING.md).
.PHONY: api-snapshot api-compat sdk-generate sdk-check sdk-compat sdk-compat-update sdk-release-plan

# Rewrites tests/contracts/*.json, the REST, messenger and webhook
# contracts, from the routes, requests, resources and events.
api-snapshot:
	$(WITH_ENV) UPDATE_GOLDEN=1 go test -count=1 ./tests/contracts/ -run 'Contract'

# Fails on any change that breaks a client of the last platform release
# (the newest vX.Y.Z tag). BASE=origin/main compares with a git ref instead.
api-compat:
	node scripts/api-compat.ts $(if $(BASE),--ref $(BASE))

# Generates every SDK's generated layer from the API contract. The output
# is gitignored; a clone runs this before building or testing an SDK.
sdk-generate:
	node scripts/sdk-generate.ts

# Generates every SDK, then builds it and runs its unit tests.
sdk-check:
	node scripts/sdk-generate.ts --check

# Fails when an SDK's public surface breaks, against its last published
# release, without a major changeset.
sdk-compat:
	pnpm sdk:build
	node scripts/sdk-compat.ts

# Records the TypeScript SDKs' API reports after an intended change.
sdk-compat-update:
	pnpm sdk:build
	node scripts/sdk-compat.ts ts --update

# Prints which SDKs a platform release would ship and at which version,
# and runs its unit tests. TAG=v0.2.0 plans that tag; the default is HEAD.
sdk-release-plan:
	node --test scripts/sdk-release-plan.test.ts
	node scripts/sdk-release-plan.ts $(if $(TAG),--tag $(TAG))
