# `loan-pilot` → `dlp` project identity migration

**Completed 2026-12-11 with owner authorization. Gate E remains open.** Permanent project root: `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2`. The original `loan-pilot` package, local config, nine mapping files, historical measurements and SQLite state are preserved byte-for-byte at `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2.loan-pilot-archive-20261211`. No SQL rows were rewritten and no source checkout was mutated.

## Technical reason for staged re-ingestion

The current `.state/knowledge.db` has one active-view pointer per database, not a project-keyed pointer. Observation, logical entity, snapshot, resolution and request identities were created under `loan-pilot`; merely editing `projectId` in place would mix project scopes. The original local config also keyed its registration and repository paths by `loan-pilot`. The migration therefore created a fresh derived database and local config under `dlp`, verified them in a temporary staging root, then moved the old directory to an archive and the staged directory to the preferred permanent path. A fresh final config was generated with the permanent manifest path and three unchanged repository paths.

## Mapping disposition

The single active v3 file is still `proposed`. Its ID is the deterministic `bind-8d47cfb0c6d8e8a2`, whose canonical binding tuple does not include project ID. It supersedes manual ID `bind-sit2-orch-proc-account` only in the new `dlp` project; the original file remains in the `loan-pilot` archive. The target, configuration scope and evidence are unchanged. Eight v2 operation files were preserved byte-for-byte under `mappings/archive/loan-pilot/` in the new package and remain in the complete rollback archive. They are unlisted in the `dlp` manifest because their observation and logical IDs are absent from the new state. Their eight method/path pairs equal the eight operations projected by the proposed v3 binding; no distinct override was found. Historical `loan-pilot` measurement and verification JSON/Markdown records were not relabeled as `dlp`.

## Verified procedure and evidence

The migration used `measure_pilot.py` with `--search http-outbound --query-runs 5` and `scripts/verify_dlp_migration.py` in the project package. Fresh staging ingestion analyzed all three pinned `develop2` repositories in 6,054.022 ms; second ingestion reused all three in 341.824 ms. The package was moved to the permanent root, and the final two ingestion runs reused all three in 342.033 ms and 338.435 ms. Final active view: `view-44c9a94bf72e9a19`; 13,911 observations; 11 pending requests; eight hypothetical exact endpoint matches; zero accepted HTTP bindings. `project inspect` verified the final config and manifest paths. The archived package's 32-file hash inventory matched pre-move bytes, its database passed integrity check, and explicit `--project` inspection returned old view `view-59f3f107382e56ac`. The new database passed integrity check. See [the detailed project verification record](/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2/docs/verification/phase10-dlp-migration.md) and the two new `measurement-dlp-*.json` files there.

## Rollback

The archive's preserved `config.local.yaml` points to the original permanent path. For read-only recovery inspection **without changing the active `dlp` project**, use:

```sh
ARCHIVE=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2.loan-pilot-archive-20261211
LATTICE_CONFIG="$ARCHIVE/config.local.yaml" "$ARCHIVE/.state/bin/lattice" --json --project "$ARCHIVE/lattice.project.yaml" project inspect
```

This inspection was executed successfully. For actual rollback, stop Lattice commands, verify the suspended destination does not exist, then move the permanent `dlp` root aside and move the archive back. The original local config then resolves the restored manifest at its original path. Verify the old view before using it:

```sh
ROOT=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2
ARCHIVE=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2.loan-pilot-archive-20261211
SUSPENDED=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2.dlp-suspended
test ! -e "$SUSPENDED" || exit 1
mv "$ROOT" "$SUSPENDED"
mv "$ARCHIVE" "$ROOT"
LATTICE_CONFIG="$ROOT/config.local.yaml" "$ROOT/.state/bin/lattice" --json project inspect
LATTICE_CONFIG="$ROOT/config.local.yaml" "$ROOT/.state/bin/lattice" --json knowledge status
```

To return to `dlp`, stop Lattice commands and reverse the directory moves, keeping both packages intact. The rollback moves are instructions, not an executed test. Neither forward migration nor rollback requires a Git fetch, checkout, reset, source edit or SQL rewrite. Owner review of the `sit2` binding remains the next Gate E action.
