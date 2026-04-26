# Copyright 2026 llair Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

REPO_ROOT := $(CURDIR)
OUT_DIR := $(REPO_ROOT)/bin

# platform
OS := $(shell go env GOOS)
ARCH := $(shell go env GOARCH)

# versioning
GIT_VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -X github.com/ffromani/llair/internal/version.version=$(GIT_VERSION) \
           -X github.com/ffromani/llair/internal/version.gitcommit=$(GIT_COMMIT)

# dependencies versions
GOLANGCI_LINT_VERSION ?= 2.4.0
GINKGO_VERSION ?= 2.23.4

# dependency paths
GOLANGCI_LINT := $(OUT_DIR)/golangci-lint
GINKGO := $(OUT_DIR)/ginkgo

# disable CGO by default for static binaries
CGO_ENABLED := 0
export CGO_ENABLED

# coverage threshold
COVERAGE_THRESHOLD := 80

# Setting SHELL to bash allows bash commands to be executed by recipes.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

##@ general

default: build ## Default: build llair

help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-36s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ binaries

build: $(OUT_DIR) ## Build llair
	go build -ldflags '$(LDFLAGS)' -o "$(OUT_DIR)/llair" ./cmd/llair

clean: ## Remove build artifacts
	rm -rf "$(OUT_DIR)/"
	rm -f coverage.out coverage.html

$(OUT_DIR):
	mkdir -p $(OUT_DIR)

##@ testing

test-unit: ## Run unit tests with coverage
	CGO_ENABLED=1 go test -race -coverprofile=coverage.out -covermode=atomic ./internal/...

test: test-unit ## Run all tests

##@ maintenance

.PHONY: vet
vet: ## Vet the source code
	go vet ./...

lint: dep-install-golangci-lint ## Run linter
	$(GOLANGCI_LINT) run ./...

fmt: ## Format source code
	gofmt -s -w .

check: vet lint test ## Run all checks

##@ dependencies

dep-install-golangci-lint: $(OUT_DIR) ## Install golangci-lint
	@test -x $(GOLANGCI_LINT) || { \
		echo "Installing golangci-lint v$(GOLANGCI_LINT_VERSION)..."; \
		GOBIN=$(OUT_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$(GOLANGCI_LINT_VERSION); \
	}

dep-install-ginkgo: $(OUT_DIR) ## Install ginkgo
	@test -x $(GINKGO) || { \
		echo "Installing ginkgo v$(GINKGO_VERSION)..."; \
		GOBIN=$(OUT_DIR) go install github.com/onsi/ginkgo/v2/ginkgo@v$(GINKGO_VERSION); \
	}

.PHONY: default help build clean test-unit test-unit-verbose test-e2e test-e2e-focus test coverage-html vet lint fmt tidy check dep-install-golangci-lint dep-install-ginkgo
