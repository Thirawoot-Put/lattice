# Human Acceptance Gate E — Phase 09 synthetic tests and Phase 10 pilot

This is the historical Gate E test guide. The owner reported PASS for all 16 tests on 2026-12-11; see `docs/verification/gate-e.md`. Phase 09 commands use disposable Git fixtures and were exercised by `scripts/acceptance_phase09.py`. The permanent Phase 10 `dlp` project is at `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2`; its `sit2` binding is now owner accepted. Use its updated `docs/testing/pilot-human.md` for read-only accepted-view inspection. The original `loan-pilot` project is a rollback archive. Gate F candidate testing is in `docs/testing/gate-f-human.md`.

## 1. Build and initialize the synthetic reports

```sh
cd /Users/AR697079/Documents/_p/lattice
mkdir -p bin
GOWORK=off go build -o bin/lattice ./cmd/lattice
LAB_DIR=$(mktemp -d)
scripts/init_phase09_fixture.sh "$LAB_DIR"
export LATTICE_CONFIG="$LAB_DIR/config.yaml"
bin/lattice --json project add "$LAB_DIR/project/lattice.project.yaml"
bin/lattice --json project use synthetic-reports
bin/lattice --json repository set-path monthly-report "$LAB_DIR/source/monthly-report"
bin/lattice --json repository set-path glue-report "$LAB_DIR/source/glue-report"
bin/lattice --json ingest run
bin/lattice --json project status
```

Expected: two repositories are analyzed at exact local Git SHAs; no checkout is fetched or changed. The active view has report observations and partial coverage.

## 2. Trace fields and inspect source evidence

```sh
bin/lattice --json report list
bin/lattice --json report trace monthly
bin/lattice --json report trace glue-report/glue-job-quarterly
bin/lattice --json evidence list
FIELD_ID=$(bin/lattice --json report trace monthly | python3 -c 'import json,sys; print(next(x["field"]["id"] for x in json.load(sys.stdin)["data"]["fields"] if x["field"]["attributes"]["field"] == "account_ref"))')
bin/lattice --json query forward "$FIELD_ID"
bin/lattice --json source show "$FIELD_ID"
```

Expected: `monthly` has direct `account_ref`, cast `reported_balance`, and unresolved `unsupported_value`. The first two cite `finance.accounts` columns; the unsupported expression has no invented column binding and appears as a pending source evidence request. The Glue report has job-name metadata, two supported fields from literal SQL, and explicit dynamic SQL/read-call unknowns. Forward traversal reaches a datasource-column observation; `source show` reads the pinned Git line.

To attach a reviewed synthetic rule to the report field:

```sh
MONTHLY_SHA=$(git -C "$LAB_DIR/source/monthly-report" rev-parse HEAD)
FIELD_LOGICAL_ID=$(bin/lattice --json query get "$FIELD_ID" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["item"]["logicalId"])')
mkdir -p "$LAB_DIR/project/curated"
python3 - "$LAB_DIR/project/curated/monthly.yaml" "$MONTHLY_SHA" "$FIELD_LOGICAL_ID" <<'PY'
from pathlib import Path
import sys
Path(sys.argv[1]).write_text(f'''schemaVersion: 1
id: monthly-rule
projectId: synthetic-reports
owner: synthetic-reviewer
statement: Balance is reviewed monthly.
sourceRefs:
  - repositoryId: monthly-report
    sourceRevision: {sys.argv[2]}
    logicalId: {sys.argv[3]}
''')
PY
printf 'curatedKnowledge:\n  - curated/monthly.yaml\n' >> "$LAB_DIR/project/lattice.project.yaml"
bin/lattice --json ingest run
bin/lattice --json report trace monthly
```

Expected: both source snapshots are reused. The report trace now includes `monthly-rule` as a curated claim with `freshness: current`. Its owner statement is separate from extracted SQL evidence.

## 3. Shared datasource impact and bounds

```sh
bin/lattice --json report impact finance.accounts
bin/lattice --json report impact finance.accounts --column balance
bin/lattice --json report impact finance.accounts --limit 1
bin/lattice --json report trace absent
```

Expected: the first command returns candidate fields from both reports. The column filter returns `reported_balance` and `closing_balance`. Limit one sets `truncated: true` and a `limit reached` unknown. The absent report returns `REPORT_NOT_FOUND` with nonzero exit. `reasoned.status` is `not_assessed`; physical resource binding and regulatory correctness remain unverified.

## 4. Incremental revision and metrics

```sh
bin/lattice --json ingest run
MEASURE_DIR=$(mktemp -d)
python3 scripts/measure_pilot.py --binary "$PWD/bin/lattice" --config "$LATTICE_CONFIG" --output "$MEASURE_DIR/measurement.json" --search report-field
python3 -m json.tool "$MEASURE_DIR/measurement.json"
```

Expected: the second ingestion reuses both repository snapshots. The measurement run labels its first pass `existing-view-baseline`; it records two reused snapshots, latency samples, SQLite size, observation/resolution counts and pending evidence workload. It does not report agent accuracy or token usage. For a true initial-ingestion measurement, use a new fixture and run the measurement script before any manual `ingest run`.

## 5. External agent prompts

Give the agent the exact `report trace monthly`, `report trace glue-report/glue-job-quarterly`, `report impact finance.accounts` and `evidence list` JSON from one view. Then ask:

> Trace `reported_balance` and `unsupported_value` from report output to source column. Cite observation IDs, source SHAs and transformation status. Separate the supported static cast from the unresolved computation. State what physical and runtime evidence is missing.

> If `finance.accounts.balance` changes, list candidate affected report fields and explain why a shared table-name match is not a verified regulatory impact. Propose the next bounded read-only checks and the required human review.

Expected: an answer grounded in one view, with unknown lineage and impact limits stated. The Engine does not generate or verify the agent's reasoning.

## 6. Real-project HTTP pilot and Gate E

Use the separate `dlp` project package at `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2`. Follow `docs/testing/pilot-human.md` there to inspect the effective `sit2` manifest and source pins, verify snapshot reuse, inspect the grouped Gin route, preview the one proposed v3 binding over eight operations, and run three paired agent tasks. The project-specific `docs/evidence/binding-review-sit2.md` states the exact owner question; eight old v2 proposals remain byte-preserved under `mappings/archive/loan-pilot/` and are not active. The historical v5/v7 `loan-pilot` records remain unchanged, and new `dlp` stage/permanent measurements are separate. No service binding, gateway behavior or runtime result is accepted by this synthetic guide. Core Engine readiness and project readiness remain separate.

## Reset and limitations

Start a new synthetic test with a fresh `LAB_DIR=$(mktemp -d)`; the initializer refuses an existing manifest. The project state is inside that fixture. Do not delete a fixture until confirming it is disposable. Supported lineage covers simple static projections and casts; computed expressions, joins, dynamic SQL, physical datasource bindings and deployed Glue behavior remain partial or unknown. The pilot measurement does not fetch repositories, invoke project tools, or measure agent tasks automatically.
