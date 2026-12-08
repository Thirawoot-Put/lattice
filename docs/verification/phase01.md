# Phase 01 automated verification — Gate A accepted

The approved Phase 00 baseline is used for the Engine & Project Foundation slice. This record covers the current uncommitted source fingerprint, not a Git commit. Human Acceptance Gate A was accepted by the project owner on 2026-12-03.

## Source fingerprint

SHA-256 over sorted relative paths and bytes of all `.go` files plus `go.mod` and `go.sum`, each separated by a NUL byte:

`1f60aa0a146925486e79b6bf197d7c4b0c82e859952dd0ba2c5472e9672191d8`

The repository has no commits yet; a later commit must rerun checks and record its revision.

## Automated checks

From the repository root, with Go module dependencies available and the Python specification dependencies from `requirements-spec.txt` installed:

```sh
GOWORK=off go test -count=1 ./...
python3 scripts/validate_spec.py
python3 scripts/acceptance_phase01.py
GOWORK=off go vet ./...
```

Observed during Phase 01 development on 2026-12-03:

- Go unit and CLI integration tests passed. They cover YAML duplicate keys/IDs, path traversal and symlink escape, local configuration permissions, active/explicit project selection, Git pin resolution without checkout mutation, SQLite initialization/WAL, newer-schema rejection and project isolation.
- Draft 2020-12 specification validation passed from the final repository: 17 schemas, 228 decisions, 30 requirements, 27 features, 27 ACs and positive/negative fixtures.
- Black-box acceptance passed 15 schema-validated CLI invocations from the final repository, including early errors, setup before an active knowledge view, desired SHA reporting, storage initialization and diagnostics. `go vet ./...` also passed.

No analyzer, ingestion, graph query, runtime adapter or agent workflow is implemented or verified by these checks. `F-004` and `F-018` are partial capabilities. Human acceptance passed for the Phase 01 foundation; see `docs/verification/gate-a.md`.
