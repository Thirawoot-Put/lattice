# Human Acceptance Gate B — Phase 02

## 1. Implemented scope

This slice reads exact local Git commits without changing a checkout; extracts literal Go HTTP routes, Resty-shaped outbound calls and base-URL environment references; stores source observations in a project SQLite view; reports a missing service binding; validates a human mapping; resolves a matching method/path endpoint; and queries the forward and reverse link. Source inspection reads the pinned Git commit, even if the working tree is dirty. Mapping submission creates a new knowledge view using the same repository snapshots and does not reanalyze source.

## 2. Build and create synthetic Git repositories

Run from `/Users/AR697079/Documents/_p/lattice`. Go 1.27.4 or compatible, Git, CGO and a C compiler are required. The fixture script creates two disposable Git repositories, a project manifest and a proposed mapping in a temporary directory. It never connects to `example.invalid`.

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
```

Expected: build and all registrations succeed. The two source repositories each have one local commit. The local registry and SQLite data stay inside `$LAB_DIR`.

## 3. Ingest and inspect the missing binding

```sh
bin/lattice --json ingest run
bin/lattice --json project status
bin/lattice --json evidence list
OUTBOUND_ID=$(bin/lattice --json evidence list | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["requests"][0]["subjectId"])')
ROUTE_ID=$(bin/lattice --json evidence list | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["requests"][0]["candidateIds"][0])')
bin/lattice --json query forward "$OUTBOUND_ID"
bin/lattice --json source show "$OUTBOUND_ID"
```

Expected: `ingest run` reports three observations, one resolution and both repositories in `analyzedRepositories`. `project status` shows exact 40-character active revisions. `evidence list` has one stable `EVR-…` request. Forward query has no edge and explains the missing accepted binding. `source show` cites the `report-worker` SHA and returns the committed `client.R().Get("/accounts")` line.

## 4. Reject an invalid human submission

```sh
cp "$LAB_DIR/project/mappings/http.yaml" "$LAB_DIR/mapping-backup.yaml"
python3 - "$LAB_DIR/project/mappings/http.yaml" "$OUTBOUND_ID" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace('obs-pending', sys.argv[2]).replace('account-service', 'missing-service').replace('status: proposed', 'status: accepted'))
PY
bin/lattice --json evidence submit "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json storage info
```

Expected: `evidence submit` exits nonzero with `INVALID_MAPPING` because `missing-service` has no route. `storage info` still reports the prior knowledge view. Restore the fixture mapping before continuing:

```sh
cp "$LAB_DIR/mapping-backup.yaml" "$LAB_DIR/project/mappings/http.yaml"
```

## 5. Submit evidence and query both directions

```sh
python3 - "$LAB_DIR/project/mappings/http.yaml" "$OUTBOUND_ID" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace('obs-pending', sys.argv[2]).replace('status: proposed', 'status: accepted'))
PY
bin/lattice --json mapping validate "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json evidence submit "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json evidence list
bin/lattice --json query forward "$OUTBOUND_ID"
bin/lattice --json query reverse "$ROUTE_ID"
bin/lattice --json query forward "$OUTBOUND_ID" --max-depth 0
bin/lattice --json query forward "$OUTBOUND_ID" --max-nodes 1
```

Expected: validation succeeds. Submission reports both repositories in `reusedRepositories`, an empty `analyzedRepositories`, and a new `knowledgeViewId`. The evidence request list is empty. Forward query links the outbound call to the route; reverse query links the route to the outbound call. Both bounded queries return no edge and `truncated: true`.

## 6. Check pinned evidence against a dirty working tree

```sh
printf '\n// uncommitted local edit\n' >> "$LAB_DIR/source/report-worker/client.go"
git -C "$LAB_DIR/source/report-worker" status --short
bin/lattice --json source show "$OUTBOUND_ID"
bin/lattice --json ingest run
```

Expected: Git shows a modified file. `source show` still displays the committed `Get("/accounts")` line. Re-ingestion reports both repositories reused because their commits did not change; the working-tree edit remains untouched.

## Troubleshooting and reset

- If build fails at `go-sqlite3`, confirm `go version`, CGO and a working C compiler.
- If `SOURCE_REVISION_UNAVAILABLE` appears, verify both checkout paths and `git -C "$LAB_DIR/source/report-worker" rev-parse HEAD`.
- If `INVALID_MAPPING` appears, confirm the mapping file is listed in the manifest, has `status: accepted`, uses the current outbound observation ID, and names the route's service.
- If `SNAPSHOT_UNAVAILABLE` appears, run `bin/lattice --json ingest run` after registration.
- For a clean reset, create a new `LAB_DIR` with `mktemp -d` and rerun the fixture commands. Once you have confirmed the old path is the disposable directory, you may delete that directory. The source checkout and Lattice repository are otherwise unchanged.

## Known limitations

The Go analyzer recognizes a narrow literal route/Resty call shape. Dynamic paths are recorded as partial observations; aliases, multiple base-URL clients per file, gateway rewrites, arbitrary Go call graphs and runtime traffic are outside this slice. Endpoint resolution requires an accepted mapping to a service and exact HTTP method/path match. Search covers stored observation attributes and is not yet FTS5 source-text search. HTTP queries traverse one edge, while depth, node, edge, result and time bounds are accepted. Coverage remains `partial`. The source fixtures contain imports for Chi and Resty but analysis parses Git source without building those fixture modules.

Report Gate B results with any differing command, JSON output and `go version`. Phase 03 broadens Go implementation knowledge after Gate B.
