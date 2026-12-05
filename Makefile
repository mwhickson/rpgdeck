APP := rpgdeck
CMD := ./cmd/rpgdeck
WAILS_TAGS := production webkit2_41
ARGS ?=

.PHONY: run run-dev build release test vet fmt tidy check cover clean

run:
	go run -tags '$(WAILS_TAGS)' $(CMD) $(ARGS)

run-dev:
	go run -tags 'dev webkit2_41' $(CMD) $(ARGS)

build:
	mkdir -p dist
	go build -tags '$(WAILS_TAGS)' -o dist/$(APP) $(CMD)

release:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -tags '$(WAILS_TAGS)' -o dist/$(APP)-linux-amd64 $(CMD)
	GOOS=windows GOARCH=amd64 go build -tags production -ldflags '-H=windowsgui' -o dist/$(APP)-windows-amd64.exe $(CMD)

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

check: fmt vet test

cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

clean:
	rm -rf dist coverage.out coverage.html
