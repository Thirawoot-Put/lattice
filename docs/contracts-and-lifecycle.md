# Implementation contracts and lifecycle

This document makes the v1 schema shapes operational. It is a design contract, not an implementation report. The JSON schemas under `contracts/v1` govern serialized payloads.

## Persistent model

One project database contains the following logical tables. Migration scripts may choose physical names and indexes, but must preserve these keys and constraints.

| Logical record | Key and required links | Invariant |
| --- | --- | --- |
| `repository` | `(project_id, repository_id)` | Repository ID is stable; service ID is independent. |
| `source_pin` | `(repository_id, revision_sha)` | Exact immutable SHA and desired ref are both recorded. |
| `repository_snapshot` | `snapshot_id`, `repository_id`, revision, state | Only a fully built snapshot can be referenced by an active view.
| `knowledge_view` | `knowledge_view_id`, `project_id`, repository snapshot set | One consistent project-wide query generation. |
| `active_knowledge_view` | `project_id -> knowledge_view_id` | One active project view, switched transactionally. |
| `logical_entity` | `(project_id, entity_type, logical_id)` | Identity independent of evidence revision. |
| `entity_version` | `(knowledge_view_id, logical_id, evidence_fingerprint)` | Version links to exact observation and source pin. |
| `observation` | `observation_id`, analyzer, revision, location | Deterministic extraction is separate from binding. |
| `relationship` | `(knowledge_view_id, source_id, type, target_id, evidence_id)` | Type must be registered; unresolved edge has explicit state. |
| `binding` | mapping ID, environment, target, status | Human mapping targets are explicit and reviewable.
| `resolution` | resolution ID, observations, candidate IDs, status | Unresolved, ambiguous and conflicting results never invent a target. |
| `evidence_request` | request ID, dedupe key, status | Request lifecycle is independent of ingestion. |
| `curated_claim` | claim ID, file revision, provenance | Human-authored truth is never overwritten by extraction. |

Use foreign keys for project, snapshot and evidence references. FTS5 indexes searchable labels and source text metadata; source bodies remain in the pinned repository. Derived rows can be rebuilt from authoritative files and source revisions. Do not persist credentials or raw runtime payloads in the knowledge database.

## Ingestion transaction

1. Resolve each desired ref to a SHA and record the acquisition mode; fail with `SOURCE_REVISION_UNAVAILABLE` when it is not locally available and fetch is disallowed.
2. Compare source, analyzer, manifest and mapping fingerprints. Rebuild changed repositories into an inactive snapshot using bounded workers.
3. Validate observations, identities, relationship types and evidence links. Preserve explicit `partial`, `unsupported`, `conflict` and `unresolved` states.
4. Re-resolve affected cross-repository dependencies against the full candidate view; never infer a unique binding from ambiguous candidates.
5. Under a project mutation lock, commit all derived rows and switch `active_knowledge_view` in one SQLite transaction. On failure, roll back and keep the previous active snapshot.
6. Report old/new snapshot IDs, changed repositories, resolution changes, coverage and errors. Cleanup may remove only unreferenced staging data; retention policy is unresolved.

Readers pin the active snapshot at query start and never mix versions inside one answer. A desired ref moving does not silently make the old snapshot current; status reports desired revision, active revision and `remoteNotChecked` separately. Mapping changes can trigger resolution without source re-extraction.

## Query and response semantics

`query.schema.json` permits `search`, `get`, `flow`, `impact` and `traverse`. `search` returns ranked references and source locations; `get` returns one stable ID; `flow` and `impact` return bounded typed graph paths. Traversal must report `truncated: true` if depth, nodes, edges, time or result limit stops expansion. No result does not imply no dependency when coverage is `partial` or `unknown`.

Every response validates against `response.schema.json` and identifies its `operation`. Query success requires a non-null project and knowledge-view ID; setup/status/doctor success may have no active view. `knowledgeViewId` identifies the consistent view; `repositorySnapshotIds` identify its source components. An error before context resolution may omit or set project/view fields to null. `coverage` is complete only within the declared scope and supported analyzers. `unknowns` lists missing inputs or unsupported patterns. `provenance` points to source SHA/location, curated file revision, human mapping or runtime observation. Stable error codes for v1 start with: `PROJECT_NOT_SELECTED`, `INVALID_MANIFEST`, `SOURCE_REVISION_UNAVAILABLE`, `ANALYZER_UNAVAILABLE`, `SNAPSHOT_UNAVAILABLE`, `QUERY_LIMIT`, `EVIDENCE_CONFLICT`, `TOOL_UNAVAILABLE`, `PERMISSION_REQUIRED`, `CONTRACT_VERSION_UNSUPPORTED`. Future codes may be added without changing existing code meanings.

## Tool and workflow boundary

A tool descriptor is discoverable even when unavailable; prerequisites explain why. `engine-managed` tools are invoked through Lattice adapters; `agent-managed` tools expose a contract for an external agent to call. `read-only` trust may inspect source or configured runtime data. `local-write` may change derived state. `external-write` requires action-specific approval and must never be implied by a read-only workflow. Skills contain instructions, not an agent framework. Workflows are complete only when they report evidence, unknowns, validation and remaining work.

## Compatibility and change control

Patch changes within v1 may add an error code or optional field only if existing consumers remain valid. Required fields, enum removals or meaning changes require v2. Migrations record old/new schema version and rollback behavior. Each feature promotion updates the feature registry, manual, acceptance evidence and roadmap in the same change.

## Phase 01 observable contracts

The Phase 01 CLI is one binary named `lattice`; optional `lat` installation must detect collisions. Commands `project add`, `project use`, `project status`, `doctor` and `storage info` use the common JSON envelope with stable error codes. Human output may be formatted, but `--json` must emit one complete JSON object per invocation and must not mix progress text into standard output. Failures before project resolution omit or null project/view context. `project status`, `doctor` and `storage info` data validate against their respective v1 schemas.

Project selection precedence is explicit `--project` manifest path, then local active project. Working directory is never an implicit selection source. `project add` validates YAML structure and semantics before registry mutation: reject duplicate YAML keys, duplicate project or repository IDs, invalid schema version, unresolved shared paths, invalid desired refs and inaccessible local checkout overrides. Registering the same ID/path combination is idempotent; an ID/path conflict fails without replacing prior state. Local registry writes are atomic.

Shared manifest references are relative to the manifest directory. Normalize and resolve paths, reject `..` traversal and symlink escapes outside the project root. Machine-local checkout overrides must be absolute, normalized paths to existing repository roots; credentials stay outside shared files. Project identity must scope all local state, SQLite paths and query views. A project mismatch fails closed rather than reading another project's store.

SQLite initialization creates only project-scoped derived state. Before migration, inspect `schemaVersion`; unsupported newer versions fail closed, and failed migration preserves authoritative files and the prior valid store/view. `doctor` reports manifest validity, project selection, checkout and desired-ref availability, schema compatibility, active view freshness, analyzer availability and adapter prerequisites. `storage info` reports store path, schema version, WAL mode, active view ID and recovery state without exposing secrets. Phase 01 tests must include valid and invalid manifests, duplicate identifiers/keys, path escape, missing checkout/ref, project isolation, migration failure and early CLI errors. Phase 02 owns executable source golden fixtures.

The implemented local registry defaults to `~/.config/lattice/config.yaml`, with `LATTICE_CONFIG` for isolated testing. `repositoryPaths` keys are `<project-id>/<repository-id>`; values are canonical absolute Git roots. The manifest can be selected explicitly without being registered. `storage init` is idempotent for schema v1, rejects a newer or unknown unversioned database, and does not create an active knowledge view.

## Phase 02 observable contracts

`ingest run` uses machine-local checkout overrides and resolves each desired ref to an exact commit, without fetch or working-tree mutation. It reads Git blobs at that commit. A failed analyzer or invalid accepted mapping returns a typed error before activation, preserving the prior view. The development v1 SQLite store gains observation and resolution tables when first activated; existing Phase 01 stores remain usable. Project writes are serialized by a local file lock and SQLite transaction; readers capture the active view inside one read transaction.

`evidence list` returns deterministic `EVR-…` requests for unresolved outbound observations. `mapping validate <file>` and `evidence submit <file>` require a manifest-listed YAML file. The file is human-authored authority; submitting does not rewrite it. An accepted mapping must refer to an active outbound observation and a target service with a route. A new project view reuses repository snapshots and recalculates resolution. `source show <observation-id>` reads the source line from the observation's pinned SHA. `query forward`, `query reverse` and `query search` use the active view and accept bounded options. Their Phase 02 result shapes are in `contracts/v1/ingest-result.schema.json` and `contracts/v1/query-result.schema.json`. Coverage is partial because analyzer and graph support are limited.

## Phases 03–05 observable lifecycle

`query get` returns one observation and its current resolution, if any. `query search` can inspect the supported observation types; `query forward/reverse` still use one edge. `knowledge status` uses `contracts/v1/knowledge-status.schema.json`: source freshness is determined locally from exact desired SHA versus active SHA; manifest, mapping and analyzer fingerprints are separate; remote freshness is `not_checked`; curated semantics report `not_indexed` until indexed. Mapping-only changes activate a new view without source analysis. Source revision changes reanalyze only changed snapshots. Accepted mappings tied to absent observations are reported as stale and do not block new source activation or silently bind a new observation.

The project mutation lock and SQLite transaction serialize activation. A reader selects the active pointer inside its read transaction. A failed source analysis or activation leaves the prior view. `storage recover` deletes only inactive staging generations and reports `contracts/v1/recovery-result.schema.json`; it preserves active and retired views. The development v1 SQLite store adds derived metadata tables transactionally on first activation without changing public wire schema version. Full historical retention policy remains unresolved.

## Phases 06–08 observable contracts

A tagged SQLite build creates an FTS5 index over observation metadata during view activation. An untagged build returns an explicit loaded-observation search fallback. Bounded graph queries traverse only resolved relationships in one active view, avoid cycles, and report reached depth, node, edge, result and time limits. `query impact` uses the version 2 impact result: structural reverse reachability is separate from `reasoned.status: not_assessed`.

Version 2 HTTP mappings use logical ID plus reviewed method/path applicability, independent of revision-specific observation IDs. If method/path changes, the mapping is stale and does not auto-bind. `mapping preview` and `evidence preview` are read-only; `evidence submit-batch` and single-file submission reject accepted conflicts before activation. Curated YAML claims carry owner, statement and exact source SHA/logical ID references; they are stored with the active view and remain visible with staleness reasons after source or file changes.

Manifest-listed project tool descriptors are versioned separately from the Engine feature registry. `tool list` distinguishes declared, locally available and agent-managed capabilities. `tool invoke` reads a bounded JSON input file, requires a local permission flag, and runs an explicitly configured binary directly with timeout and output limit. Only read-only Engine-managed tools can run; write trust returns `APPROVAL_REQUIRED`. Mock output is synthetic runtime evidence, never an extracted source fact. The Engine does not yet evaluate arbitrary project input/output JSON Schema content.

`workflow context` returns one view-scoped packet of observations, resolutions, curated claims, tool availability, source revisions, worktree states and unknowns. `workflow review` validates cited evidence IDs against the active view and leaves hypotheses and root cause unverified. Generic agent skills and project instructions are outside the Engine. No LLM provider is required for ingestion or core queries.

## Phase 09 observable contracts

`report list|trace|impact` use the common v1 response envelope with `contracts/v1/report-result.schema.json` for the data payload. Report definitions, queries, fields, datasource tables/columns and Glue metadata are ordinary source observations with exact repository SHA and source line. Supported field-to-column projections are ordinary resolved edges; unsupported SQL and computed expressions are unresolved, with source evidence requests. Expressions are persisted as SHA-256 digests, not raw source text. A curated claim linked by logical ID appears separately with freshness. Shared datasource impact names candidate fields and leaves reasoned effects `not_assessed`. A physical datasource binding or verified regulatory interpretation is never inferred from matching table text.

## Phase 10 HTTP service binding extension

`contracts/v3/mapping.schema.json` adds a configuration-scoped human service binding with `sourceRepositoryId`, `sourceServiceId`, `configReference`, `environment` and `targetId`. The project manifest's optional `environment` selects applicability; older manifests and v1/v2 mapping files remain valid. The existing v1 resolution shape gains optional `serviceStatus`, `serviceTargetId` and `endpointStatus` fields without removing or changing existing fields. `status` and `targetId` still describe an endpoint edge, so bounded graph traversal follows only a resolved endpoint. An accepted service binding with no unique endpoint has `serviceStatus: resolved`, `status: unresolved` and no `targetId`. An accepted conflict is rejected before activation.

Configuration-level missing binding requests share a stable environment-scoped dedupe key and list associated outbound subject IDs. Source analysis gaps and missing endpoints use source evidence requests. Mapping-only activation reuses source snapshots; a new analyzer version invalidates them. `mapping preview` reports all operations affected by a v3 proposal and never promotes it to accepted. Project-specific Kustomize evidence remains a cited input, not an automatically ingested runtime or physical-resource observation.
