# Contributing to GitHub Adapter (`ga`)

Thanks for your interest in improving `ga`. This project routes `gh`-style
calls to the Active Provider for a repository; see [`README.md`](README.md) and
[`CONTEXT.md`](CONTEXT.md) for the domain language, and [`docs/adr`](docs/adr)
for the design decisions v1 implements.

## Getting started

Requirements:

- Go 1.26+ (see [`go.mod`](go.mod))
- `make`
- Optional for provider work: `glab` (GitLab) and `gh 2.92.0` (contract
  regeneration)

```sh
make build    # build ga, the gh shim, and ga-provider-gitlab
make test     # deterministic, offline tests (ADR-0015)
make vet
```

## Development workflow

1. Fork the project and create a topic branch from `main`.
2. Make focused changes with clear commit messages.
3. Keep the build green:
   - `make fmt` (gofmt)
   - `make vet`
   - `make test`
   - `make cross` when touching build/platform concerns (ADR-0008)
4. Update or add ADRs under `docs/adr` when a change alters a design decision.
5. If you change the contract source, run `make contract` and `make docs` so the
   generated references in `docs/generated` stay in sync (ADR-0006).
6. Open a merge request describing the change and the reasoning.

## Design principles

- The Compatibility CLI must not simulate success. Unsupported capabilities fail
  explicitly with a stable status (ADR-0002).
- Credentials are never reinterpreted across providers (ADR-0013).
- Deterministic CI stays offline; live provider tests are kept separate
  (ADR-0015).

## Reporting issues

Open an issue with reproduction steps, the command run, expected vs. actual
behavior, and your OS plus tool versions (`ga version`, `glab --version`).

## Code of Conduct

By participating you agree to uphold our
[Code of Conduct](CODE_OF_CONDUCT.md).
