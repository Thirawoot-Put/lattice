# Human Acceptance Gate D — Phases 06–08

Gate D was accepted by the owner on 2026-12-09. These steps use disposable synthetic Git repositories and a local mock runtime adapter. Run from `/Users/AR697079/Documents/_p/lattice`. Required: Go 1.27.4 or compatible, Git, Python 3, CGO and a C compiler.

## 1. Build and initialize

```sh
cd /Users/AR697079/Documents/_p/lattice
mkdir -p bin
GOWORK=off go build -tags sqlite_fts5 -o bin/lattice ./cmd/lattice
LAB_DIR=$(mktemp -d)
scripts/init_gate_d_fixture.sh "$LAB_DIR"
export LATTICE_CONFIG="$LAB_DIR/config.yaml"
bin/lattice --json project add "$LAB_DIR/project/lattice.project.yaml"
bin/lattice --json project use synthetic-platform
bin/lattice --json repository set-path account-api "$LAB_DIR/source/account-api"
bin/lattice --json repository set-path report-worker "$LAB_DIR/source/report-worker"
bin/lattice --json ingest run
bin/lattice --json project status
bin/lattice --json project inspect
bin/lattice --json knowledge status
```

Expected: both repositories are analyzed once; `project status` shows the active view and exact source SHAs. `project inspect` shows the effective config, manifest, mapping, extension and checkout paths, so edits can be matched to the selected project. `knowledge status` reports current local source, manifest and mapping freshness. It reports semantic `not_indexed` until a curated claim is listed. The setup does not fetch or modify either checkout.

## 2. Search and bounded queries

```sh
bin/lattice --json query search go-function --limit 2
bin/lattice --json query search go-function --limit 1
OUTBOUND_ID=$(bin/lattice --json evidence list | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["requests"][0]["subjectId"])')
ROUTE_ID=$(bin/lattice --json evidence list | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["requests"][0]["candidateIds"][0])')
bin/lattice --json query get "$OUTBOUND_ID"
bin/lattice --json source show "$OUTBOUND_ID"
```

Expected: search returns indexed observation metadata from FTS5. `--limit 1` returns one item with `truncated: true` and `limit reached`. The outbound observation and pinned source line cite a source SHA. No full Git source body is indexed by FTS5.

## 3. Mapping preview, submission and impact

```sh
python3 - "$LAB_DIR/project/mappings/http.yaml" "$OUTBOUND_ID" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
assert s.count('obs-pending') == 1
p.write_text(s.replace('obs-pending', sys.argv[2]))
PY
bin/lattice --json mapping preview "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json knowledge status
bin/lattice --json evidence submit "$LAB_DIR/project/mappings/http.yaml"
python3 - "$LAB_DIR/project/mappings/http.yaml" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
assert s.count('status: proposed') == 1
p.write_text(s.replace('status: proposed', 'status: accepted'))
PY
bin/lattice --json mapping preview "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json evidence preview
bin/lattice --json evidence submit "$LAB_DIR/project/mappings/http.yaml"
bin/lattice --json evidence submit-batch
bin/lattice --json knowledge status
bin/lattice --json query forward "$OUTBOUND_ID" --max-depth 2
bin/lattice --json query reverse "$ROUTE_ID" --max-depth 2
bin/lattice --json query forward "$OUTBOUND_ID" --max-depth 0
bin/lattice --json query impact "$ROUTE_ID" --max-depth 2
```

Expected: proposed preview shows current `unresolved`, projected `resolved` and `requiresAcceptedSubmission: true`; it does not activate a view. Freshness becomes `stale` after editing. The premature submission returns `INVALID_MAPPING`. Accepted preview and batch preview show the projected resolution without conflicts. Single-file and batch submissions each activate a new view with both snapshots reused and none reanalyzed. Freshness returns to `current`. Forward and reverse queries contain the accepted edge. Depth zero returns `truncated: true` with `maxDepth reached`. Impact shows structural incoming reachability and `reasoned.status: not_assessed`.

## 4. Tool discovery, permissions and runtime mock

```sh
bin/lattice --json tool list
bin/lattice --json tool inspect synthetic-health
bin/lattice --json tool invoke synthetic-health "$LAB_DIR/tool-request.json"
export LATTICE_TOOL_SYNTHETIC_HEALTH_BIN="$PWD/scripts/mock_runtime_tool.py"
bin/lattice --json tool inspect synthetic-health
bin/lattice --json tool invoke synthetic-health "$LAB_DIR/tool-request.json"
export LATTICE_TOOL_SYNTHETIC_HEALTH_ALLOW=1
bin/lattice --json tool invoke synthetic-health "$LAB_DIR/tool-request.json"
bin/lattice --json tool inspect agent-query
bin/lattice --json tool invoke agent-query "$LAB_DIR/tool-request.json"
bin/lattice --json tool invoke external-change "$LAB_DIR/tool-request.json"
export LATTICE_TOOL_MISSING_PROVIDER_BIN="$PWD/scripts/mock_runtime_tool.py"
export LATTICE_TOOL_MISSING_PROVIDER_ALLOW=1
bin/lattice --json tool inspect missing-provider
bin/lattice --json tool invoke missing-provider "$LAB_DIR/tool-request.json"
```

Expected: the first synthetic-health invocation returns `TOOL_PERMISSION_DENIED`; inspection reports unavailable until the binary path is set. Invocation still needs explicit `ALLOW=1`, then returns `synthetic-runtime-observation`, `environment: synthetic`, `redacted: true` and mock evidence. The mock contacts no provider. `agent-query` reports agent-managed availability as unattested and returns `AGENT_MANAGED_TOOL` from Engine invocation. `external-change` returns `APPROVAL_REQUIRED`. `missing-provider` reports `env:LATTICE_TEST_PROVIDER` missing and returns `TOOL_UNAVAILABLE`.

## 5. Q&A, debugging, impact and planning context

```sh
bin/lattice --json workflow context qa "$OUTBOUND_ID"
bin/lattice --json workflow context debug "$OUTBOUND_ID"
python3 - "$LAB_DIR/hypotheses.json" "$OUTBOUND_ID" "$ROUTE_ID" <<'PY'
import json, sys
with open(sys.argv[1], 'w') as f:
    json.dump({'schemaVersion': 1, 'hypotheses': [{'id': 'h-1', 'claim': 'The outbound reaches the account route', 'supportingIds': [sys.argv[2], sys.argv[3]], 'contradictingIds': []}]}, f)
PY
bin/lattice --json workflow review "$OUTBOUND_ID" "$LAB_DIR/hypotheses.json"
bin/lattice --json workflow context impact "$ROUTE_ID"
bin/lattice --json workflow context plan "$OUTBOUND_ID"
printf '\n// uncommitted Gate D test change\n' >> "$LAB_DIR/source/report-worker/client.go"
bin/lattice --json workflow context plan "$OUTBOUND_ID"
```

Expected: each context packet carries one `knowledgeViewId`, pinned repository revisions, cited observations, resolved edges, partial coverage, runtime unknowns and the project instruction path. Q&A and impact context mark `reasoningStatus: not_assessed`. Review preserves the supplied hypothesis and support IDs with `assessment: unverified` and `rootCauseStatus: unverified`; it does not claim a root cause. The first plan context reports clean worktrees and an empty plan; the second reports `report-worker` dirty. No implementation action occurs.

## 6. Semantic freshness and context continuity

```sh
bin/lattice --json workflow context qa "$OUTBOUND_ID" > "$LAB_DIR/context-before.json"
SOURCE_SHA=$(git -C "$LAB_DIR/source/report-worker" rev-parse HEAD)
LOGICAL_ID=$(bin/lattice --json query get "$OUTBOUND_ID" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["item"]["logicalId"])')
mkdir -p "$LAB_DIR/project/curated"
python3 - "$LAB_DIR/project/curated/account-rule.yaml" "$SOURCE_SHA" "$LOGICAL_ID" <<'PY'
from pathlib import Path
import sys
Path(sys.argv[1]).write_text(f'''schemaVersion: 1
id: account-rule
projectId: synthetic-platform
owner: synthetic-reviewer
statement: The worker calls the account API.
sourceRefs:
  - repositoryId: report-worker
    sourceRevision: {sys.argv[2]}
    logicalId: {sys.argv[3]}
''')
PY
printf '\ncuratedKnowledge:\n  - curated/account-rule.yaml\n' >> "$LAB_DIR/project/lattice.project.yaml"
bin/lattice --json ingest run
bin/lattice --json semantic list
bin/lattice --json knowledge status
bin/lattice --json workflow context qa "$OUTBOUND_ID" > "$LAB_DIR/context-after.json"
python3 - "$LAB_DIR/context-before.json" "$LAB_DIR/context-after.json" <<'PY'
import json, sys
a, b = [json.load(open(p)) for p in sys.argv[1:]]
assert a['knowledgeViewId'] != b['knowledgeViewId']
assert a['data']['focus']['id'] == b['data']['focus']['id']
print('PASS: context view changed while focus identity stayed stable')
PY
git -C "$LAB_DIR/source/report-worker" add client.go
git -C "$LAB_DIR/source/report-worker" commit -qm 'Gate D synthetic revision'
bin/lattice --json ingest run
bin/lattice --json semantic list
bin/lattice --json knowledge status
```

Expected: adding the curated claim activates a new view while reusing both source snapshots. `semantic list` returns its owner, statement and exact source reference as `current`; semantic freshness is current. The two saved context packets have different view IDs, so an agent must not mix their citations. After the worker commit and ingestion, the claim remains visible as `stale` with `source revision changed: report-worker`. The old v1 mapping may also be stale because its observation ID is revision specific.

## 7. External AI coding agent prompts

Use these prompts with an external coding agent after supplying the saved context JSON and allowing it to read `skills/lattice-workflows/SKILL.md` and `$LAB_DIR/project/agent.instructions.md`:

> Answer what the synthetic worker calls and why the route is or is not resolved. Cite observation IDs, source SHAs, mapping evidence, unknowns and the context view ID. Separate curated claims and synthetic runtime observations from extracted source facts.

> Debug a hypothetical missing account response. Propose at least two hypotheses. For each, list supporting evidence, contradicting evidence, runtime facts still unavailable and the next bounded read-only check. Do not label a root cause verified without evidence.

> Assess the impact of changing the account route. Separate structurally reachable consumers from reasoned effects, identify partial graph limits, then draft a system-level plan and repository-level steps. Check worktree state, tests and approvals before any edit.

Expected: the agent's reasoning is a human-review artifact, not an Engine assertion. Keep its answer alongside the context view ID. If ingestion changes the view, regenerate the context and recheck citations.

## Troubleshooting and reset

- `no such module: fts5` or a search fallback: rebuild with `-tags sqlite_fts5` and run `ingest run` again.
- `INVALID_MAPPING`: preview the manifest-listed mapping and check its active observation, method/path and accepted status.
- `TOOL_UNAVAILABLE`: inspect missing prerequisites and the local binary path; do not place credentials in project YAML.
- `VIEW_CHANGED`: regenerate the workflow context and retry review against the new view.
- Begin a clean retest with a new `LAB_DIR=$(mktemp -d)` and rerun section 1. The initializer rejects an existing project manifest. Delete an old fixture only after checking that it is disposable.

## Known limitations

FTS5 indexes observation metadata rather than full source bodies and requires the SQLite build tag. Source analysis and the actual synthetic graph are partial; the synthetic graph usually exposes one resolved hop, though multi-hop cycle handling is unit tested. Persisted evidence-request history, Markdown curation, full project JSON Schema evaluation, real runtime providers, external-write approval, qualified type-aware Go resolution, physical Kafka/Redis/PostgreSQL binding, explicit Git fetch/sync and retention policy remain incomplete. Engine workflows supply context and validate references; an external agent and human must review reasoning and implementation plans.
