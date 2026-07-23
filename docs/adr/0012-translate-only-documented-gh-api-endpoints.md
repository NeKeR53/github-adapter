# Translate only documented gh api endpoints

On GitLab, `gh api` preserves GitHub endpoint semantics and translates only endpoints explicitly listed in the adapter's compatibility matrix. Unknown REST endpoints and unmapped GitHub GraphQL operations return Unsupported Capability; treating their paths as native GitLab API calls would silently change the `gh` contract and could execute the wrong operation.
