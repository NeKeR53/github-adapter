# ga build automation. Deterministic CI stays separate from live provider
# tests (ADR-0015): `make test` never touches the network.

GO ?= go
BIN := bin

.PHONY: all build test vet fmt contract docs cross clean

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

# Derive the normative machine-readable contract from the pinned gh binary
# (ADR-0006/0017). Requires gh 2.92.0 on PATH or GH_BIN set.
contract:
	$(GO) run ./cmd/gen-contract

# Regenerate human-readable references from the contract (ADR-0006).
docs:
	$(GO) run ./cmd/gen-docs

# Cross-compile smoke for the v1 targets (ADR-0008).
cross:
	GOOS=darwin  GOARCH=arm64 $(GO) build ./...
	GOOS=darwin  GOARCH=amd64 $(GO) build ./...
	GOOS=windows GOARCH=amd64 $(GO) build ./...

clean:
	rm -rf $(BIN)
