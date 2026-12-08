# Phase 04 automated verification — Gate C candidate

The Phase 04 integration observation slice was checked on 2026-12-08. Human Gate C acceptance remains open. F-020–F-024 and cross-repository F-007 remain `in_progress` where physical or broader binding is unresolved.

## Source fingerprint

SHA-256 of the final Phase 03–05 Go files, synthetic Go fixtures, `go.mod` and `go.sum` using sorted paths and NUL separators:

`e40ed04bf96477d8d0c46395c1e032763bdd7e02708f9eb62db81618ee164a0c`

## Automated checks

`GOWORK=off go test -count=1 ./...`, `GOWORK=off go vet ./...` and `python3 scripts/validate_spec.py` passed in the final `/Users/AR697079/Documents/_p/lattice` repository. `scripts/acceptance_phase04.py` passed 19 schema-validated CLI invocations. It checked simple SQL operation/table/column evidence, partial dynamic SQL, Redis literal/dynamic keys, Kafka producer and consumer topic candidates, a configured gateway public/upstream rewrite, unique endpoint resolution, and explicit ambiguity when a second compatible route or topic consumer appears. No Kafka physical cluster binding was claimed. Phase 01–03 acceptance regressions also passed.

Supported patterns and limitations are recorded in `docs/manual.md`. No human Gate C result is claimed.
