# Gate C Test 03.2 — mapping freshness investigation

This investigation used read-only inspection of the existing synthetic fixtures on 2026-12-09; no human fixture was edited. The owner later accepted Gate C after a clean-fixture retest; see `gate-c.md`.

## Root cause

The active `view-b85e566b796505fe` is stored in `tmp.D1nuVOW63m/project/.state/knowledge.db`. Its `config.yaml` registers the manifest in `tmp.D1nuVOW63m/project`, but registers both source checkouts in `tmp.vJkbC4JcYZ/source`. The authoritative mapping path for that active manifest is therefore `tmp.D1nuVOW63m/project/mappings/http.yaml`, regardless of the source checkout paths.

That authoritative mapping still contains `obs-bf4d334f7534db3c`. Its calculated SHA-256 mapping fingerprint is `c520bc1c42c922c8ca5f41856f56a0ab526a570643532b487b2b060bfcffccca`, exactly the fingerprint persisted for the active view. `mappingFreshness: current` is correct for this registered project. The active view's pending request refers to `obs-9bf8fb5299509088`; the old mapping observation is absent from the active view, so `staleMappings: ["map-account-api"]` is also correct. These fields answer different questions: file freshness versus observation-reference validity.

The mapping containing `obs-9bf8fb5299509088` is in `tmp.vJkbC4JcYZ/project/mappings/http.yaml`, a different fixture with no local `config.yaml` or SQLite knowledge database. Its fingerprint is `1d57b9bcaefb2f11736dfb4a4b0734b39ccbe5655aeb86b25f88faff86d98021`. Editing it did not change the authoritative file selected by the active config. This is a test fixture path prerequisite error, not a demonstrated Lattice freshness calculation defect.

## Corrective verification

The Gate C guide now checks the active config, manifest, repository paths and mapping location before editing. The Phase 05 acceptance case now checks initial current freshness, an unregistered lookalike edit remaining current, authoritative edits becoming stale before submission, valid submission returning current, no repository reanalysis, and unchanged IDs for both reused source snapshots. The same checks run again after the source-revision change.

On a staged copy of the repository, `go test -count=1 ./...`, `go vet ./...`, `scripts/validate_spec.py`, and acceptance scripts for Phases 01–05 all passed. The Phase 05 run reported 27 schema-validated CLI invocations. The fixture guard passed on a clean disposable fixture and rejected the reported mixed-path fixture with a checkout-path mismatch. These checks do not constitute human Gate C acceptance.
