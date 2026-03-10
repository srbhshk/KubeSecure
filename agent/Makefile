## KubeSecure Agent — Build, Test, and Deployment Automation
## Run `make help` to see all available targets.

# Image registry and version settings.
REGISTRY   ?= ghcr.io/kubesecure
IMAGE_NAME ?= agent
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
IMG        := $(REGISTRY)/$(IMAGE_NAME):$(VERSION)

# Go settings.
GOOS       ?= $(shell go env GOOS)
GOARCH     ?= $(shell go env GOARCH)
MODULE     := github.com/kubesecure/agent

# Coverage threshold enforced in CI.
COVERAGE_THRESHOLD := 90

# Binary output directory.
BIN_DIR := bin

.PHONY: all build build-linux test test-race test-coverage lint fmt vet tidy \
        docker-build docker-push docker-buildx helm-lint helm-package \
        clean help

##@ Build

all: tidy lint test build ## Run all checks and build (default target).

build: ## Build the agent binary for the current platform.
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
	go build \
		-ldflags="-w -s -X main.version=$(VERSION)" \
		-trimpath \
		-o $(BIN_DIR)/agent \
		./cmd/agent
	@echo "Built: $(BIN_DIR)/agent"

build-linux: ## Cross-compile for linux/amd64 (required for Docker image).
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
	go build \
		-ldflags="-w -s -X main.version=$(VERSION)" \
		-trimpath \
		-o $(BIN_DIR)/agent-linux \
		./cmd/agent
	@echo "Built: $(BIN_DIR)/agent-linux"
	@echo "Binary size: $$(du -sh $(BIN_DIR)/agent-linux | cut -f1)"

##@ Test

test: ## Run all unit tests (excluding integration) with race detector.
	go test -race -count=1 -tags='!integration' ./... -v

test-race: ## Run unit tests with race detector (same as test, explicit alias).
	go test -race -count=1 -tags='!integration' ./...

test-coverage: ## Run tests and generate coverage report. Fails if below threshold.
	go test -race -count=1 -tags='!integration' \
		-coverprofile=coverage.out \
		-covermode=atomic \
		./...
	@go tool cover -func=coverage.out | grep -E '^total' | awk '{print "Coverage: " $$3}'
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{sub(/%/, "", $$3); print $$3}'); \
	 echo "Coverage threshold: $(COVERAGE_THRESHOLD)%"; \
	 if [ "$$(echo "$$COVERAGE < $(COVERAGE_THRESHOLD)" | bc -l)" = "1" ]; then \
	   echo "FAIL: coverage $$COVERAGE% is below threshold $(COVERAGE_THRESHOLD)%"; \
	   exit 1; \
	 else \
	   echo "PASS: coverage $$COVERAGE% meets threshold $(COVERAGE_THRESHOLD)%"; \
	 fi

test-coverage-html: test-coverage ## Generate and open HTML coverage report.
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-integration: ## Run integration tests (requires KUBEBUILDER_ASSETS set).
	go test -race -count=1 -tags=integration -v ./test/integration/...

##@ Code Quality

lint: ## Run golangci-lint with the project configuration.
	@which golangci-lint > /dev/null 2>&1 || \
	  (echo "golangci-lint not found. Install: https://golangci-lint.run/usage/install/"; exit 1)
	golangci-lint run ./...

fmt: ## Run gofmt and goimports to format all Go files.
	gofmt -w .
	@which goimports > /dev/null 2>&1 && goimports -w . || true

vet: ## Run go vet.
	go vet ./...

tidy: ## Run go mod tidy and verify the module graph.
	go mod tidy
	go mod verify

##@ Docker

docker-build: build-linux ## Build Docker image for linux/amd64.
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg GOOS=linux \
		--build-arg GOARCH=amd64 \
		-t $(IMG) \
		-f Dockerfile \
		.
	@echo "Image: $(IMG)"
	@docker inspect --format='Size: {{.Size}}' $(IMG) 2>/dev/null | awk '{printf "%s (%.1f MB)\n", $$0, $$2/1048576}' || true

docker-push: docker-build ## Push Docker image to the registry.
	docker push $(IMG)
	@echo "Pushed: $(IMG)"

docker-buildx: ## Build and push multi-arch image (amd64 + arm64) using buildx.
	docker buildx build \
		--platform linux/amd64,linux/arm64 \
		--build-arg VERSION=$(VERSION) \
		-t $(IMG) \
		-t $(REGISTRY)/$(IMAGE_NAME):latest \
		-f Dockerfile \
		--push \
		.

##@ Helm

helm-lint: ## Lint the Helm chart.
	helm lint ../helm/kubesecure-agent

helm-dry-run: ## Dry-run install to preview rendered manifests.
	helm install kubesecure-agent ../helm/kubesecure-agent \
		--dry-run --debug \
		--set agent.clusterId=dry-run-cluster-id \
		--set agent.controlPlaneUrl=https://api.kubesecure.io \
		--set agent.tokenSecretName=kubesecure-agent-token

helm-package: ## Package the Helm chart into a .tgz file.
	helm package ../helm/kubesecure-agent --destination .
	@echo "Packaged chart: $$(ls kubesecure-agent-*.tgz)"

##@ Utilities

clean: ## Remove build artifacts.
	rm -rf $(BIN_DIR) coverage.out coverage.html *.tgz

help: ## Print this help message.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} \
	  /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2 } \
	  /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)
