# Phase 10 HTTP pilot — implementation and verification record

Gate E remains open. This phase extends the real-project source pilot at pinned local revisions and does not claim an accepted service binding or runtime call. Phase 09's synthetic report verification is recorded separately in `phase09.md`.

## Scope

- Analyzer v7 records Resty client identity and configuration reference per outbound, and composes supported static nested Gin groups across files and registration functions. Multiple registration call sites are retained; unsupported dynamic groups remain partial.
- The v3 mapping contract scopes a logical service binding to source repository, service, configuration reference and selected manifest environment. v1/v2 mappings remain supported. Resolution exposes separate service and endpoint statuses. Missing binding requests group operations by configuration identity and environment. Single and batch previews retain proposed status and report all affected operations.
- A direct local handler containing exactly one outbound supports a source-backed route-to-outbound graph continuation. Cross-package methods, dynamic dispatch and handlers with multiple outbounds remain unresolved instead of generating a false edge.

## Source fingerprint

SHA-256 over sorted relative paths and bytes of 37 `.go` files plus `go.mod` and `go.sum`, with NUL separators after each path and body: `55547f36cc006f1b51527cc15e5eaee7a53d74a56a6a341252329ada180d2dd2`. This describes an uncommitted candidate on top of Engine HEAD `c39816a7da4068b3fa574349a24c5740f7fe3c44`.

## Automated verification

The staged implementation uses an isolated Python virtual environment with repository-pinned `PyYAML==6.0.4` and `jsonschema==4.26.0`, and `GOCACHE=/private/tmp/lattice-go-build`.

- `go test -count=1 ./...`, `go test -tags sqlite_fts5 -count=1 ./...` and `go vet ./...` passed on the final staged candidate.
- `scripts/acceptance_phase01.py` through `scripts/acceptance_phase09.py` passed: 202 contract-validated CLI invocations. `scripts/acceptance_phase10.py` passed 27; `scripts/acceptance_phase10_multihop.py` passed 14. The full final regression rerun passed 243 contract-validated CLI invocations in total.
- `scripts/validate_spec.py` passed with 31 schemas, 228 decisions, 30 requirements, 27 features and 27 acceptance criteria after registry/contract updates. The final rerun passed, including references and roadmap dependency checks.
- A disposable copy of the three real source repositories at pinned local commits was ingested with analyzer v7. The account-statistics route resolved to full path `POST /dcb/lending-internal/v1/proc-account/sub-account-statistics-summary` and handler `subAccountHandler.SubAccountStatisticsSummary`, citing `routes/routes.go:10,15` and `routes/ktb_router.go:134-135,224`. All eight preserved proposals had exactly one same-method/full-path target route. Two Resty client identities shared one configuration reference identity. The single proposed v3 binding preview covered eight operations and projected eight endpoint matches; no real mapping was accepted.
- A copied analyzer-v5 project state was upgraded in `/private/tmp`: first pass reanalyzed all three repositories in 6,335.426 ms; immediate repeat reused all three in 351.861 ms. It stored 13,911 active observations, 36 HTTP outbounds, 56 routes and 11 deduplicated mapping requests. The copied-state record and Engine fingerprint are in `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2/docs/verification/measurement-phase10-rehearsal.json` once synced.

## Real-project state and limitations

The previous analyzer-v5 durable measurements remain in the project package and are not replaced by v7 figures. The approved project directory was upgraded separately: three repositories reanalyzed in 6,648.988 ms; immediate repeat reused all three in 343.225 ms. Active view `view-59f3f107382e56ac` held 13,911 observations, 36 HTTP outbounds, 56 routes and 11 deduplicated binding requests. The v3 proposal preview projected eight unique endpoint matches, while current service and endpoint statuses stayed unresolved. The copied-state rehearsal and approved-directory measurements are separate from the original v5 baseline. Source commits were read without fetch or checkout mutation. Physical URL values, secrets and runtime payloads were not persisted. The Kustomize configuration was not ingested as a revision-aware source snapshot; changes to it require owner review. Gateway, physical PostgreSQL/Redis/Kafka bindings and runtime reachability remain unknown. Paired agent tasks are prepared, not measured.
