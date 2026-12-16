.DEFAULT_GOAL := help
VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: help setup build test lint fmt vet demo tf-demo mock clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

setup: ## Download dependencies and generate go.sum (run once)
	go mod tidy

build: ## Build the CLI, mock server and Terraform provider into ./bin
	go build -ldflags "$(LDFLAGS)" -o bin/cloudpilot ./cmd/cloudpilot
	go build -o bin/mockserver ./cmd/mockserver
	go build -ldflags "$(LDFLAGS)" -o bin/terraform-provider-cloudpilot ./cmd/terraform-provider-cloudpilot
	@echo "Built: bin/cloudpilot bin/mockserver bin/terraform-provider-cloudpilot"

test: ## Run all unit and integration tests with the race detector
	go test -race -count=1 ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go code
	gofmt -s -w .

lint: ## Run golangci-lint (must be installed)
	golangci-lint run ./...

mock: build ## Run the local mock Linode API on :8080
	./bin/mockserver

demo: build ## 60-second demo of the CLI against the local mock API (no account needed)
	bash ./scripts/demo.sh

tf-demo: build ## Demo the Terraform provider (needs terraform or tofu installed)
	bash ./scripts/terraform-demo.sh

clean: ## Remove build output
	rm -rf bin dist