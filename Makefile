APP := rpgdeck
CMD := ./cmd/rpgdeck
WAILS_TAGS := production webkit2_41
ARGS ?=

.PHONY: help run run-dev build release test vet fmt fmt-check tidy tidy-check check cover clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "; print "Targets:"} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the app with the embedded starter cartridge
	go run -tags '$(WAILS_TAGS)' $(CMD) $(ARGS)

run-dev: ## Run the app with Wails dev tags
	go run -tags 'dev webkit2_41' $(CMD) $(ARGS)

build: ## Build a local binary into dist/
	mkdir -p dist
	go build -tags '$(WAILS_TAGS)' -o dist/$(APP) $(CMD)

release: ## Cross-compile Linux and Windows release binaries
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -tags '$(WAILS_TAGS)' -o dist/$(APP)-linux-amd64 $(CMD)
	GOOS=windows GOARCH=amd64 go build -tags production -ldflags '-H=windowsgui' -o dist/$(APP)-windows-amd64.exe $(CMD)

test: ## Run race-enabled tests with a fresh cache and shuffled order
	go test -race -count=1 -shuffle=on ./...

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
