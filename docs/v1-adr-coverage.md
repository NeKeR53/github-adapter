# V1 ADR coverage

Audit of the v1 implementation against every decision in `docs/adr`. Status is
one of: implemented, partial (with note), or deferred (out of v1 scope with
reason).

| ADR | Decision | Status | Where |
|---|---|---|---|
| 0001 | Transparent GitHub pass-through | implemented | `internal/routing/router.go` `execGitHub`, skips shim dir |
| 0002 | Cover surface without parity; exhaustive matrix | implemented | `internal/adapter/gitlab/matrix.go` + `exhaustive.go`; 202/202 leaves classified, enforced by `TestMatrixIsExhaustive` |
| 0003 | Custom providers via versioned executable contract | implemented | `internal/routing` adapter exec; `contract/gh-contract.json` |
| 0004 | Pin one gh version | implemented | `internal/contract`; `gen-contract` refuses version mismatch |
| 0005 | Adapters outside the core | implemented | `cmd/ga-provider-gitlab` is a separate binary; core has no GitLab logic |
| 0006 | Machine-readable contract + generated docs | implemented | `internal/ghcontract`, `contract/gh-contract.json`, `cmd/gen-docs` |
| 0007 | Repository selection uncommitted | implemented | `internal/config/selection.go` writes `.git/config` local |
| 0008 | macOS + Windows from v1 | implemented | `runtime.GOOS` handling in `shim`/`routing`; Windows cross-build in CI/Make |
| 0009 | Build in Go | implemented | entire codebase |
| 0010 | Dedicated shim dir ahead of PATH | implemented | `internal/shim`; `ga setup`/`doctor` verify order |
| 0011 | GitLab.com + self-managed | implemented | adapter delegates host/account to `glab`; no hardcoded host |
| 0012 | Translate only documented gh api endpoints | implemented | `internal/adapter/gitlab/api.go` allowlist; unknown/GraphQL -> Unsupported |
| 0013 | Never reinterpret credentials | implemented | `scrubGitHubTokens` strips GH_TOKEN/GITHUB_TOKEN before glab |
| 0014 | Access GitLab only through glab; min version | implemented | adapter uses only `glab`; `CheckGlabVersion` + `--ga-doctor` |
| 0015 | Deterministic CI vs live tests | implemented | all tests use fakes/offline; live tests documented as separate |
| 0016 | Isolate config by provider | implemented | GitHub `config` passes through; GitLab `config` -> `glab config`, never touches gh config |
| 0017 | Derive contract from real gh binary | implemented | `internal/ghcontract/extract.go` crawls `gh --help`; pinned to 2.92.0 |

## Notes and boundaries

- Output conformance captures the exact `--json` field set per command and
  `--jq`/`--template` support (ADR-0006). Golden value fixtures with typed
  placeholders (sample payloads from a GitHub sandbox) remain a follow-up.
- The `gh api` allowlist is intentionally small and explicit (ADR-0012);
  expanding it is a deliberate contract change, not an automatic fallback.
- Live, destructive GitLab end-to-end tests (ADR-0015) are defined as a
  separate, non-CI suite and are not part of `make test`.
