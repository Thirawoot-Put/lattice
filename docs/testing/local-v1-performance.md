# Local V1 release benchmark and permanent upgrade runbook

**Do not run the permanent upgrade section until the owner separately authorizes it.** The benchmark uses copies of the permanent project and reads the three pinned source checkouts; it never fetches or checks out source. Gate F functional review and formal acceptance passed; the approved performance workload passed on clean candidate b5e6aca. The procedure below validates a final local package independently.

## Clean package and benchmark

Run after an authorized release commit has made the Engine tree clean. These commands use the approved workload in `docs/release/pilot-search-workload.json` and a new temporary output directory:

```sh
ENGINE=/Users/AR697079/Documents/_p/lattice
PROJECT=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2
LAB_DIR=$(mktemp -d)
REV=$(git -C "$ENGINE" rev-parse HEAD)
test -z "$(git -C "$ENGINE" status --porcelain)"
"$ENGINE/scripts/package.sh" --version v1.0.0 --output-dir "$LAB_DIR/packages"
cd "$LAB_DIR/packages"
shasum -a 256 -c ./*.sha256
mkdir -p "$LAB_DIR/install"
tar -xzf ./lattice_v1.0.0_darwin_arm64.tar.gz -C "$LAB_DIR/install"
"$LAB_DIR/install/lattice" --json version
go version -m "$LAB_DIR/install/lattice"
python3 "$ENGINE/scripts/benchmark_release.py" \
  --binary "$LAB_DIR/install/lattice" \
  --expected-revision "$REV" \
  --project-template "$PROJECT" \
  --workload "$ENGINE/docs/release/pilot-search-workload.json" \
  --repository orch-lending-disbursement=/Users/AR697079/Documents/dlp/ktb/orches/orch-lending-disbursement \
  --repository proc-lending-account=/Users/AR697079/Documents/dlp/ktb/procs/proc-lending-account \
  --repository consumer-account-statistic=/Users/AR697079/Documents/dlp/ktb/procs/consumer-account-statistic \
  --output "$LAB_DIR/benchmark.json"
python3 "$ENGINE/scripts/release_check.py" \
  --binary "$LAB_DIR/install/lattice" \
  --config "$LAB_DIR/fixtures/cold-05/config.local.yaml" \
  --project-id dlp \
  --benchmark "$LAB_DIR/benchmark.json" \
  --approval "$ENGINE/docs/verification/gate-f-approval.json" \
  --accepted-benchmark /Users/AR697079/Documents/_p/lattice-release-evidence/b5e6aca/benchmark.json \
  --package "$LAB_DIR/packages/lattice_v1.0.0_darwin_arm64.tar.gz" \
  --checksum "$LAB_DIR/packages/lattice_v1.0.0_darwin_arm64.tar.gz.sha256" \
  --require-binding-id bind-8d47cfb0c6d8e8a2 \
  --min-resolved-operations 8
```

Expected identity: `vcsRevision` equals `$REV`, `vcsModified` is `false`, analyzer `source-knowledge-v8`, mapping schemas 1–3. The benchmark records 5 cold, 20 unchanged incremental and 30 search raw samples under `"$LAB_DIR/benchmark.json"`; it returns nonzero if any approved threshold or correctness check fails. Each cold sample has its own fixture under `"$LAB_DIR/fixtures"`. Nearest-rank cold p95 is the maximum of five observed samples and is not a robust population estimate. Preserve the JSON and fixture directory for review. The release check recomputes thresholds and correctness from all raw samples, verifies the tracked formal owner approval and package identity, and should report `performanceReady: true`, `candidateReadyForGateF: true`, `releaseReady: true` only when every final local-release check passes. Run the existing Go, FTS5, vet, validator and acceptance checks against `$REV` before formal Gate F consideration. Do not interpret database size, CPU or RAM as pass/fail targets.

## Permanent DLP upgrade and rollback — authorization required

First stop all Lattice writers and verify no command is ingesting this project. Preserve the approved clean v7 binary separately. During an authorized maintenance window, back up the **entire** permanent package and state while quiesced. The following commands are a proposed procedure; check the backup path does not already exist before executing:

```sh
ROOT=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2
BACKUP=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2-pre-v8-backup
test ! -e "$BACKUP"
mkdir -m 700 "$BACKUP"
rsync -a "$ROOT/" "$BACKUP/"
sqlite3 "$BACKUP/.state/knowledge.db" 'PRAGMA integrity_check;'
shasum -a 256 "$ROOT/mappings/sit2-proc-account-service.yaml" "$BACKUP/mappings/sit2-proc-account-service.yaml"
```

Both mapping hashes must match and SQLite must report `ok`. Keep the backup and old binary untouched. After separate owner authorization for the upgrade, use the clean release binary with `LATTICE_CONFIG="$ROOT/config.local.yaml"`: inspect `version`, `project inspect`, `knowledge status` (expect analyzer freshness `stale` under v8), then run `ingest run` once and verify all three pinned revisions, mapping freshness, eight resolved operations and evidence. Run `ingest run` again and verify 3/3 snapshot reuse. Do not fetch or alter source repositories.

If upgrade verification fails, stop writers again and retain the failed root for diagnosis. Restore the backup only to the same absolute root, with no competing Lattice process:

```sh
ROOT=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2
BACKUP=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2-pre-v8-backup
FAILED=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2-failed-v8
test -d "$BACKUP/.state"
test ! -e "$FAILED"
mv "$ROOT" "$FAILED"
mkdir -m 700 "$ROOT"
rsync -a "$BACKUP/" "$ROOT/"
sqlite3 "$ROOT/.state/knowledge.db" 'PRAGMA integrity_check;'
LATTICE_CONFIG="$ROOT/config.local.yaml" "$BACKUP/.state/bin/lattice" --json knowledge status
```

Expected rollback: SQLite `ok`, old active Gate E view `view-40a9d65d1ff5b81c`, current authoritative mapping under the preserved v7 binary copied from the current `.state/bin/lattice`. Retain `$FAILED` and the backup until owner review.
