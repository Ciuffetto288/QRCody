WAILS ?= $(shell go env GOPATH)/bin/wails

.PHONY: icon test build dev clean vet sample cli fmt check

icon:
	@mkdir -p build
	go run ./tools/icon

sample:
	go run ./tools/sample

fmt:
	gofmt -w .

check:
	@test -z "$$(gofmt -l .)" || (echo "File non formattati:"; gofmt -l .; exit 1)
	go vet ./...
	go test ./...

cli:
	@mkdir -p build/bin
	go build -trimpath -o build/bin/qrcody-cli ./cmd/qrcody-cli
	@echo "CLI: build/bin/qrcody-cli"

test:
	go test ./...

vet:
	go vet ./...

build: icon
	$(WAILS) build

dev: icon
	$(WAILS) dev

clean:
	rm -rf build/bin
