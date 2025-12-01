GO ?= go
EXECUTABLE := 
VERSION ?= $(shell (git describe --tags --always 2>/dev/null || echo dev) | sed 's/-/+/' | sed 's/^v//')
LDFLAGS := -X "gitea.com/gitea/importer/internal/app.Version=$(VERSION)"

GOLANGCI_LINT_PACKAGE ?= github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.6.0

.PHONY: help
help: ## Print this help message.
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the application.
	$(GO) build -v -ldflags '-s -w $(LDFLAGS)' -o $(EXECUTABLE) .

.PHONY: install
install: build ## Install the application into GOPATH/bin.
	@echo "Installing $(EXECUTABLE)..."
	@mkdir -p $(GOPATH)/bin
	@cp $(EXECUTABLE) $(GOPATH)/bin/$(EXECUTABLE)
	@echo "Installed $(EXECUTABLE) to $(GOPATH)/bin/$(EXECUTABLE)"
	@echo "Ensure $(GOPATH)/bin is in your PATH."

.PHONY: uninstall
uninstall: ## Remove the installed binary.
	@echo "Uninstalling $(EXECUTABLE)..."
	@rm -f $(GOPATH)/bin/$(EXECUTABLE)
	@echo "Removed $(EXECUTABLE) from $(GOPATH)/bin/$(EXECUTABLE)"

.PHONY: clean
clean: ## Remove build artifacts.
	@echo "Cleaning build artifacts..."
	@rm -f $(EXECUTABLE)
	@rm -rf $(GOCACHE_DIR)
	@echo "Done."

.PHONY: test
test: ## Run unit tests.
	GOCACHE=$(GOCACHE_DIR) $(GO) test ./...

.PHONY: fmt
fmt: ## Format Go source files.
	gofmt -w .

.PHONY: tidy
tidy: ## Tidy and verify module dependencies.
	GOCACHE=$(GOCACHE_DIR) $(GO) mod tidy
	GOCACHE=$(GOCACHE_DIR) $(GO) mod verify

.PHONY: run
run: build ## Run the built binary via stdio transport.
	./$(EXECUTABLE)

.PHONY: lint
lint: ## lint go files
	$(GO) run $(GOLANGCI_LINT_PACKAGE) run

.PHONY: lint-fix
lint-fix: ## lint go files and fix issues
	$(GO) run $(GOLANGCI_LINT_PACKAGE) run --fix
