# Phase 05 automated verification — Gate C candidate

The Phase 05 lifecycle and reliability slice was checked on 2026-12-08. Human Gate C acceptance remains open. Full retention policy, FTS5 and general graph traversal remain outside the implemented slice.

## Source fingerprint

SHA-256 over sorted relative paths and bytes of all `.go` files, including synthetic fixtures, plus `go.mod` and `go.sum`, with NUL separators after each path and body:

`e40ed04bf96477d8d0c46395c1e032763bdd7e02708f9eb62db81618ee164a0c`

This is an uncommitted source fingerprint, not a Git revision.

## Automated checks

- `GOWORK=off go test -count=1 ./...` passed, including interrupted SQLite transaction rollback, scoped staging recovery, active-view preservation after partial failure, concurrent readers and two contending writers. The storage package also passed a ten-run contention repeat and `go test -race -count=1 ./internal/storage`.
- `GOWORK=off go vet ./...` passed.
- `python3 scripts/validate_spec.py` passed: 21 schemas, 228 decisions, 30 requirements, 27 features, 27 acceptance criteria, fixture validation, cross-references and roadmap DAG.
- Phase 01–04 black-box acceptance regressions passed 15, 32, 12 and 19 schema-validated CLI invocations respectively.
- `scripts/acceptance_phase05.py` originally passed 25 schema-validated CLI invocations covering local branch pin selection, source/manifest/mapping freshness, mapping-only activation, single-repository reanalysis, reuse of retained snapshots, stale mapping detection, malformed-gateway rollback and scoped recovery. The 2026-12-09 Gate C Test 03.2 regression extended this to 27 invocations, including an unregistered lookalike mapping edit and explicit snapshot-ID reuse checks; see [the Test 03.2 investigation](gate-c-test03-2.md).
- The five shell blocks in `docs/testing/gate-c-human.md` were executed together against the staged binary: 32 JSON responses, with the expected `ANALYSIS_FAILED` and successful recovery. The commands are intended for disposable synthetic repositories.

`knowledge status` reports semantic content as `not_indexed` and runtime/remote freshness as not checked. Recovery removes only inactive staging views; active and retired views are retained. No human Gate C result is claimed.
