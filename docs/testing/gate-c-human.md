# Human Acceptance Gate C — Phases 03–05

## What this guide checks

This guide exercises new Go package/type/interface/function and direct-call observations; static SQL table/column evidence, Redis key patterns, Kafka topic candidates and gateway route rewrites; then revision changes, branch selection, incremental repository reuse, stale mapping detection, one-view consistency and failure recovery. It uses two disposable local Git repositories. Lattice does not fetch, checkout or reset them.

## 1. Build and initialize the synthetic project

Run from `/Users/AR697079/Documents/_p/lattice` with Go 1.27.4 or compatible, Git, CGO, a C compiler and Python 3 available.

```sh
cd /Users/AR697079/Documents/_p/lattice
mkdir -p bin
GOWORK=off go build -o bin/lattice ./cmd/lattice
LAB_DIR=$(mktemp -d)
scripts/init_phase02_fixture.sh "$LAB_DIR"
export LATTICE_CONFIG="$LAB_DIR/config.yaml"
bin/lattice --json project add "$LAB_DIR/project/lattice.project.yaml"
bin/lattice --json project use synthetic-platform
bin/lattice --json repository set-path account-api "$LAB_DIR/source/account-api"
bin/lattice --json repository set-path report-worker "$LAB_DIR/source/report-worker"
bin/lattice --json ingest run
bin/lattice --json knowledge status
python3 scripts/check_gate_c_fixture.py "$LAB_DIR"
```

Expected: ingestion activates a view and reports both repositories analyzed. `knowledge status` reports both source revisions current, mapping/manifest/analyzer current, semantic `not_indexed`, runtime `not_checked`, and `remoteNotChecked: true` for both repositories.

## 2. Inspect Go and integration knowledge

```sh
bin/lattice --json query search go-function
bin/lattice --json query search go-type
bin/lattice --json query search go-interface
bin/lattice --json query search go-call
bin/lattice --json query search sql-operation
bin/lattice --json query search redis-operation
bin/lattice --json query search kafka-operation
bin/lattice --json query search gateway-route
GATEWAY_ID=$(bin/lattice --json query search gateway-route | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["items"][0]["id"])')
bin/lattice --json query get "$GATEWAY_ID"
bin/lattice --json query forward "$GATEWAY_ID"
```

Expected: `go-function` includes `listAccounts` and `loadAccount`; type/interface queries include `AccountRecord` and `Account`. A direct `loadAccount` call has a resolved function target; selector calls retain partial quality. SQL includes table `accounts` and columns `id`, `balance`, while dynamic SQL is partial. Redis includes literal `account:42` and a partial dynamic key. Kafka producer/consumer topic observations have source SHA; a literal topic match is a candidate, not a physical binding. The gateway record preserves `/v1/accounts` separately from upstream `/accounts`; its unique configured route resolves to the account API route. Forward traversal is one edge, not a general graph proof.

## 3. Accept a human HTTP mapping

Before changing the mapping, run the fixture check again. It verifies that `LATTICE_CONFIG`, the active manifest, both registered source paths and the mapping file all belong to `$LAB_DIR`. A new `LAB_DIR=$(mktemp -d)` does not switch the active project by itself.

```sh
python3 scripts/check_gate_c_fixture.py "$LAB_DIR"
OUTBOUND_ID=$(bin/lattice --json evidence list | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["requests"][0]["subjectId"])')
python3 - "$LAB_DIR/project/mappings/http.yaml" "$OUTBOUND_ID" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace('obs-pending', sys.argv[2]).replace('status: proposed', 'status: accepted'))
PY
bin/lattice --json knowledge status
bin/lattice --json evidence submit "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json knowledge status
```

Expected: editing the authoritative mapping makes mapping freshness `stale`. Submission creates a new view, reports both repositories reused and none analyzed, then mapping freshness is `current`.

## 4. Select a new branch and ingest incrementally

```sh
BASE_BRANCH=$(git -C "$LAB_DIR/source/report-worker" symbolic-ref --short HEAD)
git -C "$LAB_DIR/source/report-worker" checkout -qb feature
python3 - "$LAB_DIR/source/report-worker/client.go" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace('Get("/accounts")', 'Post("/accounts")'))
PY
git -C "$LAB_DIR/source/report-worker" add client.go
git -C "$LAB_DIR/source/report-worker" commit -qm 'feature POST'
git -C "$LAB_DIR/source/report-worker" checkout -q "$BASE_BRANCH"
python3 - "$LAB_DIR/project/lattice.project.yaml" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
old = 'desiredRef: HEAD'
last = s.rfind(old)
p.write_text(s[:last] + 'desiredRef: refs/heads/feature' + s[last + len(old):])
PY
bin/lattice --json knowledge status
bin/lattice --json source show "$OUTBOUND_ID"
bin/lattice --json ingest run
bin/lattice --json knowledge status
bin/lattice --json evidence list
```

Expected: before ingestion, the report-worker desired revision and manifest are stale while `source show` still reads the old pinned GET line. Ingestion analyzes only `report-worker`, reuses `account-api`, switches to a new view and reports `map-account-api` in `staleMappings`. Source freshness becomes current. The new POST call has a pending request; the old mapping is not silently rebound.

## 5. Repair mapping, select the original branch, and test recovery

```sh
python3 scripts/check_gate_c_fixture.py "$LAB_DIR"
NEW_OUTBOUND_ID=$(bin/lattice --json evidence list | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["requests"][0]["subjectId"])')
python3 - "$LAB_DIR/project/mappings/http.yaml" "$OUTBOUND_ID" "$NEW_OUTBOUND_ID" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace(sys.argv[2], sys.argv[3]))
PY
bin/lattice --json knowledge status
bin/lattice --json evidence submit "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json query forward "$NEW_OUTBOUND_ID"
python3 - "$LAB_DIR/project/lattice.project.yaml" "$BASE_BRANCH" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace('desiredRef: refs/heads/feature', 'desiredRef: refs/heads/' + sys.argv[2]))
PY
bin/lattice --json ingest run
bin/lattice --json source show "$OUTBOUND_ID"
VIEW_BEFORE=$(bin/lattice --json storage info | python3 -c 'import json,sys; print(json.load(sys.stdin)["knowledgeViewId"])')
printf '\nroutes: []\n' >> "$LAB_DIR/source/account-api/gateway.routes.yaml"
git -C "$LAB_DIR/source/account-api" add gateway.routes.yaml
git -C "$LAB_DIR/source/account-api" commit -qm 'invalid gateway config'
bin/lattice --json ingest run
bin/lattice --json storage info
bin/lattice --json storage recover
bin/lattice --json knowledge status
```

Expected: after editing the authoritative mapping and before submission, `mappingFreshness` is `stale` and `staleMappings` is empty because the new observation exists in the active view. Submission returns `analyzedRepositories: []` and both repositories in `reusedRepositories`; freshness returns to `current`. The accepted service mapping for POST still yields no GET endpoint; the forward query stays unresolved. Switching the desired ref back reuses both retained snapshots without reanalysis. `source show` returns the original GET line from its pinned commit. The malformed gateway YAML makes `ingest run` fail with `ANALYSIS_FAILED` and leaves `knowledgeViewId` equal to `$VIEW_BEFORE`. `storage recover` reports `clean` and preserves that view. The final status reports the now-changed account API desired revision as stale; the active view stays consistent.

## Troubleshooting and reset

- `SOURCE_REVISION_UNAVAILABLE`: check `git -C "$LAB_DIR/source/report-worker" branch --list` and the manifest's `desiredRef`.
- `INVALID_MAPPING`: an accepted mapping must refer to an outbound observation in the active view. Use `evidence list` after a revision change.
- If `mappingFreshness` stays `current` after an edit, run `python3 scripts/check_gate_c_fixture.py "$LAB_DIR"` and compare `project status`'s `manifestPath` with the file you edited. `staleMappings` checks whether accepted observation IDs exist in the active view; it does not mean the mapping file changed.
- `SNAPSHOT_UNAVAILABLE`: register both checkout paths and run `ingest run` first.
- Build failure at SQLite: check `go version`, CGO and the C compiler.
- Start a fresh run with a new `LAB_DIR=$(mktemp -d)` and `scripts/init_phase02_fixture.sh "$LAB_DIR"`. Delete an old `$LAB_DIR` only after confirming it is the disposable fixture directory.

## Known limitations

The Go analyzer recognizes selected AST/source patterns, not all framework behavior. SQL parsing covers simple literal table/column forms; dynamic SQL and keys remain partial. Kafka literal-topic matches are candidates without physical cluster binding. Gateway support covers the documented `gateway.routes.yaml` shape. Queries still traverse one edge; FTS5 and general bounded traversal remain later work. Remote freshness is never checked. Curated semantic content is not yet indexed. Recovery removes only inactive staging views; retired view retention policy remains open. No human Gate C result is claimed by this guide.
