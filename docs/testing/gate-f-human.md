# Human Acceptance Gate F — Phase 11 V1 candidate

Gate F was formally **accepted on 2026-12-14**. This guide preserves the historical local `v1.0.0-rc.1` candidate exercise in a temporary copy of the owner-accepted `dlp` package. It does not change `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2/.state`, the accepted Gate E view or source repositories. `v1.0.0-rc.1` is a candidate stamp, not a published release. The host build requires Go 1.27.4 or compatible Go, CGO and a C compiler.

## 1. Install and inspect the candidate

```sh
ENGINE=/Users/AR697079/Documents/_p/lattice
SOURCE=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2
LAB_DIR=$(mktemp -d)
"$ENGINE/scripts/install.sh" --prefix "$LAB_DIR/bin" --version v1.0.0-rc.1 --alias
BIN="$LAB_DIR/bin/lattice"
"$BIN" --json version
"$LAB_DIR/bin/lat" --json version
```

Expected: both names report `engineVersion: v1.0.0-rc.1`, `analyzerVersion: source-knowledge-v8`, manifest/storage schema 1 and mapping schemas 1–3. The response includes VCS revision and modified flag. A pre-existing unrelated `lat` must be left unchanged; `scripts/acceptance_phase11.py` verifies that failure mode. `scripts/package.sh --version v1.0.0-rc.1 --output-dir /absolute/output` builds a host archive from a clean tree; add `--allow-dirty` only for an internal test candidate. Verify the generated `.sha256` before installing an archive.

## 2. Confirm old-view compatibility without mutation

```sh
export LATTICE_CONFIG="$SOURCE/config.local.yaml"
"$BIN" --json project inspect
"$BIN" --json knowledge status
```

Expected: project `dlp`, `sit2`, the three `develop2` revisions and the existing accepted view `view-40a9d65d1ff5b81c` remain readable. `analyzerFreshness` is `stale` under the new v8 binary; this is an upgrade signal, not a request to mutate the accepted view now. `mappingFreshness` should remain current if the authoritative mapping has not changed.

## 3. Rebuild an isolated copy and measure reuse

```sh
mkdir -p "$LAB_DIR/project"
rsync -a --exclude='/.state/' --exclude='/config.local.yaml' "$SOURCE/" "$LAB_DIR/project/"
export LATTICE_CONFIG="$LAB_DIR/project/config.local.yaml"
"$BIN" --json project add "$LAB_DIR/project/lattice.project.yaml"
"$BIN" --json project use dlp
"$BIN" --json repository set-path orch-lending-disbursement /Users/AR697079/Documents/dlp/ktb/orches/orch-lending-disbursement
"$BIN" --json repository set-path proc-lending-account /Users/AR697079/Documents/dlp/ktb/procs/proc-lending-account
"$BIN" --json repository set-path consumer-account-statistic /Users/AR697079/Documents/dlp/ktb/procs/consumer-account-statistic
"$BIN" --json project inspect
python3 "$ENGINE/scripts/measure_pilot.py" --binary "$BIN" --config "$LATTICE_CONFIG" --output "$LAB_DIR/measurement.json" --search 'failed to get sub account statistics summary' --query-runs 5
"$BIN" --json knowledge status
"$BIN" --json mapping preview "$LAB_DIR/project/mappings/sit2-proc-account-service.yaml"
```

Expected: fresh ingestion analyzes all three repositories, the next pass reuses all three without reanalysis, and the v8 view is current. The isolated rehearsal observed 14,678 observations, 767 diagnostic observations, 10 pending mapping requests and an accepted binding preview of eight resolved operations with `wouldChange: false`; counts may change if the pinned source or candidate binary changes, so compare source SHAs. No runtime service is called. The recorded rehearsal used 6,570.990 ms for fresh ingestion and 355.285 ms for reuse; these are measurements, not pass/fail performance targets.

## 4. Search source-backed diagnostics and unresolved report impact

```sh
"$BIN" --json query search 'failed to get sub account statistics summary' --limit 20
python3 -m venv "$LAB_DIR/venv"
"$LAB_DIR/venv/bin/python" -m pip install -r "$ENGINE/requirements-spec.txt"
"$LAB_DIR/venv/bin/python" "$ENGINE/scripts/acceptance_phase09.py"
```

Expected in the isolated `dlp` copy: two `go-diagnostic` observations for `errx.Wrap` and `errx.New` at `adapter/proc_lending_account/adapter.go:221,233`, with pinned source revision `d8a1f2ee282c331e3f41087d44345a34cdd0115b` and `quality: partial`. These are static message templates, not proof of a runtime failure or root cause. The Phase 09 synthetic acceptance script checks that `report impact finance.accounts --column balance` returns resolved candidate fields and identifies the unresolved `unsupported_value` field in `unknowns` without claiming a resolved dependency.

## 5. Release candidate check and external agent exercise

```sh
python3 "$ENGINE/scripts/release_check.py" --binary "$BIN" --config "$LATTICE_CONFIG" --project-id dlp --measurement "$LAB_DIR/measurement.json" --require-binding-id bind-8d47cfb0c6d8e8a2 --min-resolved-operations 8
"$BIN" --json tool list
```

Expected: `candidateReadyForGateF: true`, `releaseReady: false`, project `dlp`, current candidate view, and distinct boundaries for Core Engine, pilot, full platform, runtime providers and real reports. At the time of this historical rc.1 exercise, formal Gate F acceptance and representative thresholds were pending; both were subsequently accepted on 2026-12-14. `tool list` reports local availability; it must not claim an unconfigured runtime provider was invoked.

For an external coding agent, use this prompt with the temporary project config and the Engine's `skills/lattice-workflows/SKILL.md`:

> In the `dlp` `sit2` candidate view, find the source paths that can produce “failed to get sub account statistics summary.” Run `version`, `project inspect` and `knowledge status` once. Use bounded search and pinned `source show` evidence. Distinguish the two source error constructors, the accepted static HTTP binding, and any runtime hypothesis. Do not claim that a production request failed. Record the view ID and source SHAs.

The reviewer should check source citations, uncertainty, number of startup calls and whether the agent avoids repeating context queries. This is an operational exercise; no token or elapsed-time superiority is expected.

## Gate F checklist and limitations

- Confirm version/schema diagnostics, collision-safe installation and host package checksum.
- Confirm project/ref/environment visibility and the isolated v8 rebuild/reuse without changing the Gate E view.
- Confirm accepted eight-operation binding preview, two exact error-helper source observations and unresolved report-impact visibility.
- Review self-service onboarding and external-agent workflow for usable commands and explicit uncertainty.
- Review [readiness boundaries](../release/readiness.md), missing approved performance thresholds and the proposed release scope before accepting Gate F.

If a command fails, inspect `lattice --json version`, `project inspect`, `doctor` and `knowledge status`; do not delete authoritative mappings or the accepted project state. The temporary `LAB_DIR` may be discarded after recording its measurement and view ID. Dynamic messages, unsupported log helpers, unresolved call graphs, non-revisioned Kustomize, real runtime/provider behavior, full DLP adoption and real regulatory reports remain outside this candidate. The owner formally accepted Gate F on 2026-12-14; this remains the historical human test procedure.
