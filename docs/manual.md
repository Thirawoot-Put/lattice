# Lattice user manual

## Available in Phases 01–05

Build the canonical `lattice` binary as shown in the repository README. `lat` is an optional future installer alias and is not installed by this source tree. Use `--json` for one structured response on stdout. Errors use stable codes and a nonzero exit status.

A project repository contains `lattice.project.yaml`, mappings and curated knowledge. Shared paths are relative to the manifest and cannot escape its directory. Local checkout paths live in `~/.config/lattice/config.yaml` (or `LATTICE_CONFIG`), separately from shared project files. The manifest and local configuration reject unknown or duplicate YAML keys.

```sh
lattice --json project add /path/to/project/lattice.project.yaml
lattice --json project use project-id
lattice --json repository set-path repository-id /absolute/git/root
lattice --json project status
lattice --json storage init
lattice --json storage info
lattice --json doctor
```

`--project /absolute/path/lattice.project.yaml` overrides the active project for one command; it does not alter the active registry. Registration and selection change machine-local configuration. `storage init` creates a local derived SQLite database in `<project-root>/.state/knowledge.db` and enables WAL. `ingest run` reads exact local Git commits, extracts supported Go HTTP evidence, and atomically activates a view. `repository set-path` checks that the path is an existing Git root; status resolves the desired ref to an exact local SHA without fetch, pull, checkout or reset. A dirty working tree is left untouched.

`project status` reports desired revision separately from the active analyzed revision. Before ingestion, `activeRevision` and `knowledgeViewId` are null. After ingestion, status reports active and desired revisions separately. `doctor` reports the Go HTTP analyzer as available and runtime adapters as unknown; an overall `partial` result is expected.

If no project is selected, project-scoped commands return `PROJECT_NOT_SELECTED`; `doctor` can still return a blocked diagnostic. Missing storage returns `STORAGE_NOT_INITIALIZED`; a newer SQLite schema fails with `STORAGE_SCHEMA_UNSUPPORTED`. A malformed or escaping manifest returns `INVALID_MANIFEST`. See the [human testing guide](testing/phase01-human.md) for exact commands and expected results.

## Phase 02 source and evidence workflow

```sh
lattice --json ingest run
lattice --json evidence list
lattice --json mapping validate /path/to/project/mappings/http.yaml
lattice --json evidence submit /path/to/project/mappings/http.yaml
lattice --json query forward <outbound-observation-id> --max-depth 1
lattice --json query reverse <route-observation-id> --max-nodes 100
lattice --json query search /accounts --limit 20
lattice --json source show <observation-id>
```

The human edits a YAML file listed in `lattice.project.yaml` and sets `status: accepted` before submission. An accepted mapping names the outbound observation, target service, environment and evidence. `mapping validate` checks syntax, project scope and target availability without activating a new view. `evidence submit` validates the listed file, re-resolves endpoints and atomically switches to a new view while reusing unchanged repository snapshots; it does not edit the mapping file or source checkout. An invalid mapping leaves the old view active. `source show` reads the exact pinned Git blob, not the working tree. Query responses carry the view ID, partial coverage, unknowns and truncation. See [Gate B testing](testing/phase02-human.md) for exact reproducible commands.

## Scope beyond the Phase 02 slice

The Phase 02 syntax recognizer covers a narrow Chi-style route and Resty-style call pattern; this does not imply complete framework support. Later phase sections describe additional implemented slices and remaining limits.

## Phases 03–05 knowledge and lifecycle

```sh
lattice --json query search go-function
lattice --json query search sql-operation
lattice --json query search redis-operation
lattice --json query search kafka-operation
lattice --json query search gateway-route
lattice --json query get <observation-id>
lattice --json knowledge status
lattice --json storage recover
```

Go observations include package, type/interface, function/method and direct call evidence. A direct call may resolve to one analyzed function; selector or reflection calls remain partial. Integration observations record simple literal SQL table/columns, Redis operation and key pattern, Kafka producer/consumer topic references, and a strict `gateway.routes.yaml` route/rewrite shape. Topic matches remain candidate IDs without a physical cluster binding. A gateway route links to a backend route only for one matching service, method and upstream path.

`knowledge status` reports source pins per repository, manifest/mapping/analyzer freshness, semantic indexing state and `remoteNotChecked`. Changing a desired ref does not change the active view until `ingest run`. Unchanged snapshots are reused; up to four repositories can be analyzed concurrently. An accepted mapping tied to an older observation is reported in `staleMappings` after re-ingestion and is not silently rebound. `storage recover` removes only inactive staging views; it preserves the active view and retained historical snapshots. See [Gate C human testing](testing/gate-c-human.md) for verified branch, mapping and recovery commands.

Current limitations: source recognizers cover selected syntactic patterns; simple SQL metadata is not a full SQL parser; dynamic Redis keys are not concrete inventory; Kafka matches do not establish physical environment binding; gateway YAML is one supported format. General graph traversal, FTS5 source-text search, curated semantic indexing, remote freshness and runtime adapters remain incomplete.

## Phase 06 query and evidence slice in progress

Build with `GOWORK=off go build -tags sqlite_fts5 -o bin/lattice ./cmd/lattice` to enable FTS5 indexing. Re-run `ingest run` after switching an existing store to this build so its observations are indexed. `query search <text>` then searches indexed observation metadata in the active view. It does not index full source bodies. An ordinary build remains usable and reports an explicit loaded-observation fallback in `unknowns`.

`query forward|reverse <id> --max-depth N --max-nodes N --max-edges N --limit N --timeout-ms N` now traverses multiple resolved edges in one pinned view, avoids cycles, and reports reached limits in `unknowns` with `truncated: true`. The current synthetic source graph usually contains one resolved hop; a multi-hop cycle fixture is covered by a unit test. Unresolved edges remain unknown, not inferred links.

`query impact <id>` follows resolved incoming edges within the same limits. Its version 2 result separates `structural` reachability from `reasoned` effects. The latter reports `not_assessed`; Lattice does not infer business impact from a partial graph. Each returned edge carries its stored resolution evidence.

`mapping preview <listed-file>` reads the authoritative YAML and current view without activation. For a proposed mapping it shows the projected accepted resolution and `requiresAcceptedSubmission: true`; it does not change the file or view. `evidence preview` checks all manifest mappings and reports invalid proposals and conflicts. `evidence submit` requires `status: accepted` for the specified file; `evidence submit-batch` activates all accepted manifest mappings and rejects conflicts before activation. Both reuse source snapshots. Persisted evidence-request history remains incomplete.

Version 2 mappings use `logicalId`, `subjectMethod` and `subjectPath` in place of a required revision-specific `observationId`. They continue to apply when a new observation has the same logical ID, HTTP method and path. A changed method or path marks the mapping stale and leaves the new request unresolved. The accepted mapping file remains authoritative; Lattice does not rewrite it. See `contracts/v2/mapping.schema.json`.

Curated YAML claims listed under `curatedKnowledge` in the manifest carry an owner, statement and exact source SHA/logical-ID references. Ingestion stores them with the active view. `semantic list` returns the claims with `freshness` and `staleReasons`; `knowledge status` reports semantic freshness separately. Editing a curated file before ingestion makes it stale. Changing a cited source revision after ingestion also makes the claim stale; Lattice does not rewrite the claim. This slice supports YAML claims with source references. Curated Markdown, richer business reasoning and semantic search remain outside it.

## Phase 07 project tools in progress

A project can list `tools.yaml` under its manifest `extensions`. The file contains version 2 tool descriptors with capability, invocation mode, trust, relative input/output schema paths, prerequisites, timeout and output limit. `tool list` and `tool inspect <id>` report actual local availability. An `agent-managed` descriptor is visible but is not asserted to be installed by the Engine.

`project inspect` reports the effective selection source, local config path, authoritative manifest and mapping paths, curated and extension paths, registered checkout paths and active view ID. It is read-only and does not expose credential values. Use it before editing a mapping or running a project-specific tool to avoid mixing temporary fixtures.

For an `engine-managed` descriptor, set `LATTICE_TOOL_<ID>_BIN` to an absolute local executable path and `LATTICE_TOOL_<ID>_ALLOW=1` for that action. Hyphens and dots in the tool ID become underscores. Run `tool invoke <id> <json-input-file>`. The Engine calls the executable directly, without a shell, passes bounded JSON on stdin, enforces the descriptor timeout/output limit and requires a `schemaVersion: 1`, `redacted: true` JSON response. The tool output is a provider observation, not an extracted source fact. Write-capable descriptors return `APPROVAL_REQUIRED`; a real external mutation path is not implemented.

The reproducible synthetic adapter is `scripts/mock_runtime_tool.py`. It is explicitly synthetic and read-only. Real provider credentials, provider adapters and full validation of project-specific input/output JSON Schema content are not available in this slice.

## Phase 08 agent workflows in progress

Use `workflow context qa|debug|impact|plan <observation-id>` to collect a bounded context packet with project/view identity, source revisions, cited observations and resolved edges, curated claims, available tool descriptors, worktree state, unknowns and manifest-listed project instruction paths. The Engine marks reasoning `not_assessed` and leaves plans `not_proposed`. A coding agent can use [the generic workflow skill](../skills/lattice-workflows/SKILL.md) with project-specific instructions to produce an evidence-based answer or plan.

For debugging, create a JSON file with `schemaVersion: 1` and a nonempty `hypotheses` array. Each entry needs `id`, `claim`, `supportingIds` and `contradictingIds`. `workflow review <observation-id> <file>` checks that every cited observation exists in the active view and returns `assessment: unverified` and `rootCauseStatus: unverified`. The Engine never promotes the supplied hypothesis to a verified root cause. If the view changes during review, it fails with `VIEW_CHANGED` so the agent can refresh context.
