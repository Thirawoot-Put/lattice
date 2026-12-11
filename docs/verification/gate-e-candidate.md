# Gate E candidate — Phase 09 synthetic, Phase 10 source pilot measured

As of 2026-12-09, Phase 09 has an automated synthetic regulatory report candidate. Phase 10 has a source-only pilot on three owner-supplied local repositories at pinned `develop2` commits, plus an onboarding checklist and measurement procedure. The owner selected `sit2` and `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2`; three Kustomize sources and eight proposed HTTP mappings are documented there. Human review of the proposed bindings, paired agent results and project readiness evidence remain pending. Gate E remains open; this record does not claim project readiness or real runtime verification. Project-specific measurements and source pins stay outside the reusable Engine repository.

## Source fingerprint

SHA-256 over sorted relative paths and bytes of 32 `.go` files plus `go.mod` and `go.sum`, with NUL separators after each path and body:

`042ec8d7666e6d89383abfaadf20d1e64d61d2300dfdd9fef95b4b7b4277584f`

The target repository HEAD before this work was `cfaca58e2f99273594930186ca20d3619f7b59a7`. The fingerprint describes this uncommitted candidate, not a new Git revision.

## Automated verification

- `go test -count=1 ./...` and `go test -tags sqlite_fts5 -count=1 ./...` passed.
- `go vet ./...` and Python compilation of the new acceptance and measurement scripts passed.
- `scripts/validate_spec.py` passed: 30 schemas, 228 decisions, 30 requirements, 27 features, 27 acceptance criteria, contract fixtures, references and roadmap DAG.
- Phase 01–09 acceptance scripts passed respectively 15, 32, 12, 19, 27, 45, 14, 15 and 23 contract-validated CLI invocations, totaling 202.
- The five shell blocks in Gate E guide sections 1–4 ran in a disposable staged fixture. Expected report lineage, curated linkage, candidate impact, typed `REPORT_NOT_FOUND` and `existing-view-baseline` measurement were observed.
- The pilot measurement script was separately exercised on a fresh disposable fixture. It labeled the initial run `fresh-initial`, recorded two analyzed repositories, and recorded two reused snapshots on the immediate repeat.
- A real source-only pilot exposed an analyzer-upgrade snapshot collision: the pre-fix active view reported more observations than were persisted. Observation IDs now include the analyzer version; activation rejects collisions across snapshots and reuses complete existing snapshots without rewriting them. A regression test verifies failure preserves the active view and a new versioned snapshot remains complete. A fresh project state with the corrected analyzer produced equal observation counts on initial and repeat ingestion.

## Scope and open evidence

The static SQL/Python/Glue extractor supports direct projection, alias and simple cast from one table. The report trace includes source SHA/line, static field-to-column resolution, linked curated claims and explicit unknowns. Shared table/column impact is structural candidate analysis. Dynamic SQL, joins, computed expressions, physical datasource bindings and runtime execution are not verified. The legacy Nexus Glue extractor was inspected for overlap; no legacy artifact was imported as a Lattice fact.

Phase 10 has a durable source-only project package, project instructions, an empty tool inventory, `sit2` deployment-source evidence, eight proposed mappings and two prepared paired agent tasks. Its first ingestion measured 6,197.084 ms for 13,909 observations; immediate repeat measured 339.322 ms with all three source snapshots reused. See `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2/docs/verification/source-pilot.md` and `measurement-durable.json`. Bindings remain unaccepted and unresolved in the Engine view. Gateway, physical resource authority, paired agent observations and runtime adapter evidence remain unavailable. The `go-common` checkout was read only as a wrapper reference and is not a fourth pilot repository. No production system, repository fetch or external runtime tool was invoked. Core Engine readiness and Loan Project readiness remain separate.
