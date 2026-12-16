.PHONY: lint fix fmt test build docs docs-check onboard update sync-catalog generate-all
BINARY=equinix

GOLANGCI_LINT=go tool -modfile=tools/go.mod golangci-lint

lint:
	$(GOLANGCI_LINT) run -v

fix:
	$(GOLANGCI_LINT) run -v --fix

fmt:
	$(GOLANGCI_LINT) fmt

test:
	go test -count=1 ./...

build:
	go build $(LDFLAGS) -o bin/$(BINARY) main.go

docs:
	rm -rf docs/
	mkdir -p docs
	go run main.go docs ./docs

docs-check: docs
	if git status --porcelain | grep docs; then \
		echo "Uncommitted changes detected. Run 'make docs' and commit changes."; \
		exit 1; \
	fi

# update - Update an existing service integration by fetching latest SDK and regenerating descriptions
# Usage: make update SERVICE=fabricv4
# This will:
# 1. Update the SDK package to the latest version
# 2. Extract SDK descriptions and generate internal/descriptions/<service>_gen.go
update:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Error: SERVICE parameter is required"; \
		echo "Usage: make update SERVICE=fabricv4"; \
		exit 1; \
	fi
	@echo "Updating service: $(SERVICE)"
	@echo "Step 1: Fetching SDK package..."
	@go get $$(go list -f '{{.Path}}@{{.Version}}' -m github.com/equinix/equinix-sdk-go)
	@go mod tidy
	@echo ""
	@echo "Step 2: Extracting SDK descriptions..."
	@SDK_PATH=$$(go list -f '{{.Dir}}' -m github.com/equinix/equinix-sdk-go)/services/$(SERVICE); \
	if [ -z "$$SDK_PATH" ] || [ ! -d "$$SDK_PATH" ]; then \
		echo "Error: Could not find SDK path for $(SERVICE)"; \
		echo "Make sure github.com/equinix/equinix-sdk-go/services/$(SERVICE) is a valid module"; \
		exit 1; \
	fi; \
	echo "Extracting descriptions from: $$SDK_PATH"; \
	go run ./cmd/extract-descriptions --sdk-path "$$SDK_PATH" --service $(SERVICE)
	@echo ""
	@echo "Service $(SERVICE) updated successfully!"
	@echo "Descriptions: internal/descriptions/$(SERVICE)_gen.go"
	@echo ""
	@echo "Next steps:"
	@echo "1. Review the updated SDK integration"
	@echo "2. Run 'make build' to verify the changes"
	@echo "3. Run 'make docs' to update documentation"
	@echo "4. Commit the changes including go.mod, go.sum, and internal/descriptions/$(SERVICE)_gen.go"

# Services the CLI exposes, as listed in internal/services/catalog.go
CATALOG=internal/services/catalog.go
CATALOG_SERVICES=$$(sed -n 's/^\tdefine("\([a-z0-9]*\)".*/\1/p' $(CATALOG))

# onboard - Add one new service integration by hand. "make generate-all" onboards
# every new SDK service on its own.
# Usage: make onboard SERVICE=fabricv5
# This fetches the SDK and extracts the service's descriptions. The service
# itself is one line in internal/services/catalog.go, which this prints if it
# is missing.
onboard:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Error: SERVICE parameter is required"; \
		echo "Usage: make onboard SERVICE=fabricv5"; \
		exit 1; \
	fi
	@echo "Onboarding new service: $(SERVICE)"
	@$(MAKE) update SERVICE=$(SERVICE)
	@if ! echo "$(CATALOG_SERVICES)" | tr ' ' '\n' | grep -qx '$(SERVICE)'; then \
		echo ""; \
		echo "Add $(SERVICE) to $(CATALOG), keeping both lists sorted:"; \
		echo '  import "github.com/equinix/equinix-sdk-go/services/$(SERVICE)"'; \
		echo '  define("$(SERVICE)", $(SERVICE).NewConfiguration, $(SERVICE).NewAPIClient),'; \
	fi
	@echo ""
	@echo "Next steps:"
	@echo "1. Run 'make build' and 'make test' to verify the integration"
	@echo "2. Run 'make docs' to generate documentation"
	@echo "3. Update README.md with information about the new service"

# sync-catalog - Make the catalog list every service in the SDK in go.mod
# Usage: make sync-catalog
# New SDK services are added and services that the SDK dropped are removed.
sync-catalog:
	@go run ./cmd/sync-catalog --sdk-path "$$(go list -f '{{.Dir}}' -m github.com/equinix/equinix-sdk-go)/services" --catalog $(CATALOG)

# generate-all - Update all service integrations by fetching the latest SDK,
# syncing the catalog with the SDK services, and re-extracting the
# descriptions of every service in the catalog
# Usage: make generate-all
generate-all:
	@echo "Generating all services"
	@echo "Step 1: Fetching SDK package..."
	@go get $$(go list -f '{{.Path}}@{{.Version}}' -m github.com/equinix/equinix-sdk-go)
	@go mod tidy
	@echo ""
	@echo "Step 2: Syncing $(CATALOG) with the SDK services..."
	@$(MAKE) --no-print-directory sync-catalog
	@echo ""
	@echo "Step 3: Updating the descriptions of every service in $(CATALOG)..."
	@for SERVICE in $(CATALOG_SERVICES); do \
	  $(MAKE) update SERVICE=$$SERVICE || exit 1; \
	done
