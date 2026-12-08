# Phase 02 automated verification — Gate B accepted

The project owner accepted Phase 00 and Human Acceptance Gate A. The Phase 02 HTTP vertical slice is implemented and automatically checked; The human owner accepted Gate B on 2026-12-08; see `gate-b.md`. This record concerns uncommitted local work, not a Git revision or human verification.

## Source fingerprint

SHA-256 over sorted relative paths and bytes of all `.go` files (including synthetic source fixtures) plus `go.mod` and `go.sum`, with NUL separators after each path and file body:

`9a65057a31bfb220a7930c00656d60c2692dd6db1ef61f392ad17c5f45287f76`

## Automated checks

Run in `/Users/AR697079/Documents/_p/lattice` with Go dependencies available and Python packages from `requirements-spec.txt` installed:

```sh
GOWORK=off go test -count=1 ./...
GOWORK=off go vet ./...
python3 scripts/validate_spec.py
GOWORK=off python3 scripts/acceptance_phase01.py
GOWORK=off python3 scripts/acceptance_phase02.py
```

Observed on 2026-12-03 from the final `/Users/AR697079/Documents/_p/lattice` repository after controlled sync (the same checks also passed in staging):

- Go unit and integration tests passed, including Phase 01 regressions and pinned-source/dynamic-pattern analyzer tests.
- `go vet ./...` passed.
- Structural validation passed: 19 JSON schemas, 228 decisions, 30 requirements, 27 features, 27 acceptance criteria, fixtures, references and roadmap dependency order.
- Phase 01 black-box regression passed 15 schema-validated CLI invocations.
- Phase 02 black-box acceptance passed 32 schema-validated CLI invocations. It tested missing mapping, invalid target, duplicate YAML key, accepted mapping, no source reanalysis on submission, both query directions, depth/node bounds, source from a pinned Git commit despite dirty worktree, changed revision, malformed-source rollback, recovery and an unresolved endpoint without an invented target.
- The shell command blocks in `docs/testing/phase02-human.md` were executed together against the staged binary; setup, missing/accepted mapping, forward/reverse and bounded queries, and pinned source inspection succeeded.

Coverage remains partial for the full F-003/F-004/F-005/F-006/F-007/F-018/F-019/F-020 capability scopes. See the Gate B guide for limitations. Human Gate B acceptance is owner-reported in `gate-b.md`; no command transcript was supplied.
