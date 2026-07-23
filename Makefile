# ga build automation. Deterministic CI stays separate from live provider
# tests (ADR-0015): `make test` never touches the network.

GO ?= go
BIN := bin

.PHONY: all build test vet fmt docs cross clean

all: build

build:
	$(GO) build -o $(BIN)/ga ./cmd/ga
	$(GO) build -o $(BIN)/gh ./cmd/gh
	$(GO) build -o $(BIN)/ga-provider-gitlab ./cmd/ga-provider-gitlab

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

docs:
	$(GO) run ./cmd/gen-docs

# Cross-compile smoke for the v1 targets (ADR-0008).
cross:
	GOOS=darwin  GOARCH=arm64 $(GO) build ./...
	GOOS=darwin  GOARCH=amd64 $(GO) build ./...
	GOOS=windows GOARCH=amd64 $(GO) build ./...

clean:
	rm -rf $(BIN)
