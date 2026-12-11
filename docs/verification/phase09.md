# Phase 09 — synthetic regulatory report candidate

The implementation uses the existing repository snapshots, observations, resolutions, evidence requests and active SQLite view. It does not execute SQL, Python or Glue jobs. This was the pre-Gate E candidate record; the owner subsequently accepted the Phase 09 synthetic milestone (7/7) on 2026-12-11, recorded in `gate-e.md`. Real-project report coverage remains open.

## Automated checks

- `scripts/acceptance_phase09.py` passed 23 contract-validated CLI invocations on disposable Git repositories. It checks exact source revisions, report metadata, direct and cast projections, an unsupported expression and dynamic Python SQL, pinned source lines, shared table and column impact, an evidence request, bounded output, curated claim linkage/freshness, unchanged snapshot reuse, and revision-specific reanalysis.
- `go test ./...`, tagged FTS5 tests, earlier acceptance regressions, specification validation and `go vet ./...` are recorded in `docs/verification/gate-e-candidate.md` after the final staged and repository runs.

The legacy Nexus Glue extractor at `/Users/AR697079/Documents/_p/nexus-engine/artifacts/extract/glue-report/analyze.py` was inspected for capability overlap. It recognizes Glue source and coarse SQL table candidates, but emits a Nexus artifact rather than Lattice observations and lacks field-level lineage. The Lattice extractor uses the same pinned-Git boundary and implements the Phase 09 field slice independently.

## Supported evidence and limits

The supported static pattern is a literal `SELECT` from one table with direct columns, aliases and `CAST(column AS type) AS alias` in a `.sql` file or literal `spark.sql(...)` call. Glue job-name JSON and recognized source-read calls become separate observations. A computed expression, join, dynamic SQL or unrecognized source becomes partial or unsupported evidence; no field is silently bound. Shared table-name impact is a candidate relationship, not a physical resource binding or regulatory correctness claim. Full report lineage and human review remain incomplete.
