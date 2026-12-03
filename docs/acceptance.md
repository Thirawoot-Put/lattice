# Acceptance and verification policy

`acceptance/registry.yaml` owns stable AC IDs and links. Phase 01 AC-001, AC-002, AC-004, AC-016, AC-017 and AC-018 have automated evidence recorded in `verification/phase01.md`; they remain `in_progress` until Human Acceptance Gate A. Other criteria remain planned. An implemented feature is distinct from a verified feature and from runtime capability availability.

The Phase 01 checks cover valid and invalid YAML, project precedence and isolation, path escapes, Git source pin lookup without working-tree mutation, SQLite initialization/WAL/schema rejection, early JSON errors and diagnostics. The SQLite and doctor features are partial: no ingestion, active knowledge view, analyzer or runtime adapter exists. Phase 02 owns reviewed executable Go source fixtures and activation tests.
