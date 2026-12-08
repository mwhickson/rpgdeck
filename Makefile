APP := rpgdeck
CMD := ./cmd/rpgdeck
WAILS_TAGS := production webkit2_41
ARGS ?=

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
VERSION_PKG := github.com/mwhickson/rpgdeck/internal/buildinfo
LDFLAGS := -X '$(VERSION_PKG).Version=$(VERSION)' -X '$(VERSION_PKG).Commit=$(COMMIT)' -X '$(VERSION_PKG).BuildDate=$(BUILD_DATE)'

# Release artifacts are version-stamped; sanitize slashes/spaces so tags with
# path separators remain valid file names.
SAFE_VERSION ?= $(shell printf '%s' '$(VERSION)' | tr '/ ' '--')
LINUX_ARTIFACT := dist/$(APP)-$(SAFE_VERSION)-linux-amd64
WINDOWS_ARTIFACT := dist/$(APP)-$(SAFE_VERSION)-windows-amd64.exe
CHECKSUM_ARTIFACT := dist/$(APP)-$(SAFE_VERSION)-checksums.txt
NOTES_ARTIFACT := dist/$(APP)-$(SAFE_VERSION)-release-notes.md

.PHONY: help version run run-dev build release test test-browser vet fmt fmt-check tidy tidy-check check cover clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "; print "Targets:"} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

version: ## Print the build metadata embedded by run/build/release
	@printf 'version %s\ncommit  %s\nbuilt   %s\n' '$(VERSION)' '$(COMMIT)' '$(BUILD_DATE)'

run: ## Run the app with the embedded starter cartridge
	go run -tags '$(WAILS_TAGS)' -ldflags "$(LDFLAGS)" $(CMD) $(ARGS)

run-dev: ## Run the app with Wails dev tags
	go run -tags 'dev webkit2_41' -ldflags "$(LDFLAGS)" $(CMD) $(ARGS)

build: ## Build a local binary into dist/
	mkdir -p dist
	go build -tags '$(WAILS_TAGS)' -ldflags "$(LDFLAGS)" -o dist/$(APP) $(CMD)

release: ## Build versioned Linux/Windows binaries with checksums and release notes
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -tags '$(WAILS_TAGS)' -ldflags "$(LDFLAGS)" -o $(LINUX_ARTIFACT) $(CMD)
	GOOS=windows GOARCH=amd64 go build -tags production -ldflags "-H=windowsgui $(LDFLAGS)" -o $(WINDOWS_ARTIFACT) $(CMD)
	cd dist && sha256sum $(notdir $(LINUX_ARTIFACT)) $(notdir $(WINDOWS_ARTIFACT)) > $(notdir $(CHECKSUM_ARTIFACT))
	@printf '# rpgdeck %s\n\n```\n' '$(VERSION)' > $(NOTES_ARTIFACT)
	@$(LINUX_ARTIFACT) -version >> $(NOTES_ARTIFACT)
	@printf '```\n\nCommit: `%s`  \nBuilt: `%s`\n' '$(COMMIT)' '$(BUILD_DATE)' >> $(NOTES_ARTIFACT)
	@printf 'Artifacts:\n'
	@ls -1 $(LINUX_ARTIFACT) $(WINDOWS_ARTIFACT) $(CHECKSUM_ARTIFACT) $(NOTES_ARTIFACT)

test: ## Run race-enabled tests with a fresh cache and shuffled order
	go test -race -count=1 -shuffle=on ./...

test-browser: ## Run the optional Chromium-based frontend smoke test
	RPGDECK_BROWSER_SMOKE=1 go test -count=1 -run TestBrowserSmokeFrontend -v ./cmd/rpgdeck

vet: ## Run go vet
	go vet ./...

fmt: ## Format Go sources in place
	go fmt ./...

fmt-check: ## Fail if Go sources need formatting
	@files="$$(gofmt -l ./cmd ./internal)"; \
	if [ -n "$$files" ]; then \
		echo "gofmt required for:"; \
		echo "$$files"; \
		exit 1; \
	fi

tidy: ## Update go.mod and go.sum
	go mod tidy

tidy-check: ## Fail if go.mod or go.sum need tidying
	@go mod tidy -diff || { echo "go.mod/go.sum need tidying; run 'make tidy'"; exit 1; }

check: fmt-check tidy-check vet test ## Run the local quality gate

cover: ## Run coverage and print a function summary
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

clean: ## Remove build and coverage artifacts
	rm -rf dist coverage.out coverage.html
