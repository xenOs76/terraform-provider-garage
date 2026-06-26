default: build

VERSION ?= dev

LDFLAGS := -s -w -X main.version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o bin/terraform-provider-garage

install: build
	cp bin/terraform-provider-garage $(shell go env GOPATH)/bin/terraform-provider-garage

# Phase 1 — offline unit tests (no Garage, no TF_ACC).
test:
	go test -tags="!acc" ./... -count=1

cover:
	go test -tags="!acc" ./internal/... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -1

lint:
	golangci-lint run ./...

# OpenTofu (preferred) or Terraform binary for acceptance tests.
# Override: TF_ACC_TERRAFORM_PATH=/path/to/tofu make testacc
TF_ACC_BIN ?= $(shell command -v tofu 2>/dev/null || command -v terraform 2>/dev/null)

# Packages profiled by Phase 2 coverage (provider runs in-process via ProtoV6ProviderFactories).
COVERPKG ?= ./internal/provider,./internal/garage
ACC_TEST_PKGS = -tags=acc ./internal/provider/... -run '^TestAcc' -count=1 -timeout 120m

.PHONY: check-acc-tool
check-acc-tool:
	@if [ -z "$(TF_ACC_BIN)" ] && [ -z "$$TF_ACC_TERRAFORM_PATH" ]; then \
		echo "No IaC CLI found. Install OpenTofu (tofu) or set TF_ACC_TERRAFORM_PATH."; \
		exit 1; \
	fi

# Phase 2 — acceptance tests against live Garage sandbox.
testacc: check-acc-tool
	TF_ACC=1 \
	TF_ACC_TERRAFORM_PATH=$${TF_ACC_TERRAFORM_PATH:-$(TF_ACC_BIN)} \
	TF_ACC_PROVIDER_HOST=$${TF_ACC_PROVIDER_HOST:-registry.opentofu.org} \
	TF_ACC_PROVIDER_NAMESPACE=$${TF_ACC_PROVIDER_NAMESPACE:-xenos76} \
		go test $(ACC_TEST_PKGS) -v

# Phase 2 coverage — live API paths only; complements make cover (not a CI gate).
coveracc: check-acc-tool
	TF_ACC=1 \
	TF_ACC_TERRAFORM_PATH=$${TF_ACC_TERRAFORM_PATH:-$(TF_ACC_BIN)} \
	TF_ACC_PROVIDER_HOST=$${TF_ACC_PROVIDER_HOST:-registry.opentofu.org} \
	TF_ACC_PROVIDER_NAMESPACE=$${TF_ACC_PROVIDER_NAMESPACE:-xenos76} \
		go test $(ACC_TEST_PKGS) -coverprofile=coverage-acc.out -coverpkg=$(COVERPKG)
	go tool cover -func=coverage-acc.out | tail -1
	@echo "Text report:  make coveracc-func  (or: cover-acc-text)"
	@echo "HTML report:  make coveracc-html  (or: cover-acc-html)"

COVERAGE_ACC_PROFILE ?= coverage-acc.out
COVERAGE_ACC_HTML ?= coverage-acc.html

coveracc-func:
	@test -f $(COVERAGE_ACC_PROFILE) || { echo "Missing $(COVERAGE_ACC_PROFILE). Run: make coveracc" >&2; exit 1; }
	go tool cover -func=$(COVERAGE_ACC_PROFILE)

coveracc-html:
	@test -f $(COVERAGE_ACC_PROFILE) || { echo "Missing $(COVERAGE_ACC_PROFILE). Run: make coveracc" >&2; exit 1; }
	go tool cover -html=$(COVERAGE_ACC_PROFILE) -o $(COVERAGE_ACC_HTML)
	@echo "$(COVERAGE_ACC_HTML)"

# Optional orchestrator — runs both independent suites.
test-all: test testacc

# Registry docs (tfplugindocs). Exports schema with OpenTofu/Terraform from PATH
# instead of downloading HashiCorp Terraform (which fails when only tofu is installed
# or when Terraform release signing keys are expired).
DOCS_SCHEMA ?= .tfplugindocs-schema.json
DOCS_PLUGIN_OS ?= $(shell go env GOOS)
DOCS_PLUGIN_ARCH ?= $(shell go env GOARCH)
TFPLUGINDOCS ?= go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@v0.21.0

.PHONY: check-docs-tool
check-docs-tool:
	@if [ -z "$(TF_ACC_BIN)" ]; then \
		echo "No IaC CLI found. Install OpenTofu (tofu) or Terraform and ensure it is on PATH."; \
		exit 1; \
	fi
	@command -v jq >/dev/null 2>&1 || { echo "jq is required for make docs."; exit 1; }

docs: build check-docs-tool
	@set -e; \
	tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp" "$(DOCS_SCHEMA)"' EXIT; \
	plugin_tf="$$tmp/plugins/registry.terraform.io/xenos76/garage/0.0.1/$(DOCS_PLUGIN_OS)_$(DOCS_PLUGIN_ARCH)"; \
	plugin_ot="$$tmp/plugins/registry.opentofu.org/xenos76/garage/0.0.1/$(DOCS_PLUGIN_OS)_$(DOCS_PLUGIN_ARCH)"; \
	mkdir -p "$$plugin_tf" "$$plugin_ot"; \
	cp bin/terraform-provider-garage "$$plugin_tf/"; \
	cp bin/terraform-provider-garage "$$plugin_ot/"; \
	printf '%s\n' \
		'terraform {' \
		'  required_providers {' \
		'    garage = {' \
		'      source = "xenos76/garage"' \
		'    }' \
		'  }' \
		'}' \
		'provider "garage" {}' \
		> "$$tmp/main.tf"; \
	TF_CLI_CONFIG_FILE=/dev/null $(TF_ACC_BIN) -chdir="$$tmp" init -plugin-dir=./plugins -input=false >/dev/null; \
	TF_CLI_CONFIG_FILE=/dev/null $(TF_ACC_BIN) -chdir="$$tmp" providers schema -json | \
		jq '(.provider_schemas | to_entries | .[0].value) as $$schema | .provider_schemas["garage"] = $$schema | .provider_schemas["registry.terraform.io/hashicorp/garage"] = $$schema' \
		> "$(DOCS_SCHEMA)"; \
	$(TFPLUGINDOCS) generate -provider-name garage --providers-schema "$(DOCS_SCHEMA)"

fmt:
	gofmt -w main.go internal/

.PHONY: default build install test testacc test-all cover coveracc coveracc-func coveracc-html docs fmt lint check-acc-tool check-docs-tool
