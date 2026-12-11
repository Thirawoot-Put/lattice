# Lattice technical specification

## Purpose and design authority

Lattice is a local-first, reusable software system intelligence engine for developers and AI agents. It connects source structure, curated business knowledge, human mappings, and runtime evidence while preserving their provenance and uncertainty. Go is the first supported language; the model and analyzer interface are language independent. The engine is a modular monolith with CLI and optional agent-facing interfaces, not an embedded AI agent. See D-008–D-011, D-018–D-027, D-043–D-050, D-087–D-105, D-152–D-175.

## Ownership and deployment

An engine repository owns CLI, analyzers, storage/query implementation, contracts, generic workflows, and skills. An independent project repository owns `lattice.project.yaml`, mappings, curated business knowledge, project instructions and adapters. A machine-local registry selects an active project; every project-aware command also accepts an explicit project path. The current directory must not silently choose a project. Shared paths are relative to the manifest, while checkout paths and credentials are local overrides. Physical sibling layout is optional. See D-018–D-031, D-176–D-190.

Project state is stored in local `.state/knowledge.db` (SQLite). YAML is used for human-authored manifests, mappings and governance registries; Markdown/YAML is used for curated knowledge. Typed Go structs connect native components. JSON is used for external protocols, CLI machine output, versioned contracts, inspection and export. JSON extraction artifacts are not a second persistent knowledge store. The database is derived and rebuildable from authoritative files and pinned source revisions. WAL supports concurrent readers; writes and snapshot activation are serialized under a project lock. See D-012, D-125–D-151. The exact text of several IDs in this range is unavailable; the consolidated storage rule reflects later explicit amendment.

## Source acquisition and ingestion

Repository identity is distinct from service identity. The manifest registers repositories; a local override maps each to a checkout. Default analysis uses a remote-tracking Git ref and resolves an immutable commit. Source acquisition must never mutate the working tree by implicit pull, checkout, or reset. Fetch, when explicitly allowed, is separate from analysis. Working tree overlay is outside v1. Ingestion runs bounded parallel analysis into an inactive snapshot, records source SHA and analyzer fingerprints, then atomically activates a consistent project view. Repository-level incremental rebuild is v1; changed repository evidence triggers affected cross-repository resolution. Failed staging leaves the active snapshot intact. See D-032–D-040, D-052–D-070.

## Knowledge model

Logical entities have stable project-scoped identities; entity versions bind them to source revision and evidence. Core types include repository, service, API operation, event operation, job, datastore object, config resource, symbol, report field, evidence, and unresolved dependency. Typed relationships have registered source/target types and provenance. An analyzer emits observations, never silently final bindings. Resolution links observations to physical resources and logical entities with explicit candidates, conflict and unknown states. Expected, implemented, and runtime behavior are separate claims. Project queries operate on one activated project knowledge view, which references repository snapshots, and return the view ID and coverage metadata. Traversal has configurable depth, node, edge, time and result limits; truncation is visible. See D-071–D-117.

## Evidence and safety

Every claim is traceable to source revision and location, curated file revision, human mapping, or bounded runtime observation. Evidence requests are typed, deduplicated, previewable, and can be fulfilled interactively or in batch. Binding is environment aware and has a lifecycle independent of ingestion. Conflicting evidence remains visible. Runtime inquiry is read-only by default, provider neutral, and requires an explicit trusted adapter and permissions. Exclude credentials, production payloads and raw sensitive logs from persistent task artifacts. Coverage, staleness, partial and unsupported states must be returned rather than guessed away. See D-056–D-058, D-081–D-084, D-092–D-117, D-118–D-122, D-161–D-175.

## Public behavior

The CLI, tools and workflows share query primitives and a structured response envelope. Machine output is stable JSON with error code, project, snapshot, provenance, coverage, unknowns, warnings and truncation fields. A tool descriptor declares capability, input/output contracts, prerequisites, trust and invocation mode. Generic workflows support system Q&A, source search, flow and impact analysis, hypothesis-driven debugging, implementation planning, and regulatory report tracing. Reasoned impact must be labeled separately from structural reachability. Actions that alter external state require action-specific approval. See D-118–D-124 and D-152–D-175.

## Planned implementation shape

`cmd/lattice/` is the Go entry point; `internal/` packages emerge by responsibility through vertical slices. A single SQLite storage implementation and shared query layer avoid duplicate data paths. Public schemas live under `contracts/v1`; contract changes require versioning and migration notes. Unit tests live beside Go packages; integration tests use only synthetic project data. No empty modules or speculative infrastructure. See D-176–D-200 and D-228.

## Contract rules

The `contracts/v1` schemas define the public wire shape and validate YAML configuration as parsed data. Observable feature status is recorded in `docs/features/registry.yaml` and must match implemented and verified behavior. `schemaVersion` is `1`; unknown top-level fields are rejected at this version. IDs are stable and opaque. Timestamps are RFC 3339 UTC. `sourceRevision` is a 40-character Git SHA. Successful responses use `ok: true`, `data`, and no `error`; failures use `ok: false` and a typed `error`, with `data` absent. A successful query response identifies the project knowledge view and source coverage; setup/status/doctor success can precede view activation, and early errors may have no project or view context. No schema implies a command has been implemented. Breaking changes require `/v2/` rather than silently changing `/v1/`.

## Migration boundary

Inventory legacy analyzers, tools, contracts and acceptance behavior before porting any implementation. Compare against Lattice capability IDs and contracts, then migrate one vertical slice at a time with synthetic acceptance. Legacy project-specific data or MCP behavior does not become Lattice authority. See D-101, D-124, D-221–D-227; exact wording for D-201–D-227 is unavailable in the referenced thread and must be recovered before locking migration details.

## Behavioral coverage contracts

The following sections are normative behavior boundaries. They specify observable outcomes, evidence and failure states without prescribing private Go package design. Each decision's semantic audit points to a section or states a remaining gap.

### BC-01 — Project registration, selection and isolation

Lattice is the Go modular-monolith Engine with canonical `lattice` CLI and optional collision-safe `lat` alias. Its core does not require an LLM. A local registry records project ID and absolute manifest location, not extracted knowledge. Registering an ID or manifest path that conflicts with an existing registration fails without replacing the registration. An explicit `--project` path wins over the active project; without either, project-aware commands fail with `PROJECT_NOT_SELECTED`. Switching the active project changes local selection only. Every response and state lookup is scoped to the resolved project ID; a project mismatch fails closed. The engine and each project have independent Git ownership. Shared manifest/mapping/curated paths are relative to the manifest directory, while checkout locations and credentials are machine-local. See BC-21 for Phase 01 path rules.

### BC-02 — Git revisions and working-tree safety

Each repository has an identity independent of service identity and records a desired ref separately from the active analyzed revision. The default ref may be a remote-tracking ref, resolved to an immutable commit at ingest start. Fetch is explicit; ingestion never implicitly pulls, checks out, resets or reads dirty working-tree changes as confirmed source. Branch switching changes desired ref and requires a new ingestion before knowledge becomes current. Source retrieval uses the exact analyzed commit and reports unavailable content instead of silently reading the current checkout. Working-tree overlay and named baselines remain outside v1.

### BC-03 — Ingestion, fingerprints and activation

Support projects with 50+ repositories through bounded analysis; numeric performance targets require representative benchmarks. Fingerprint source SHA, analyzer version/options, manifest version, curated input and mapping input separately. Reanalyze changed repositories at repository granularity; unchanged observations may be reused only when all relevant fingerprints match. Stage an inactive project knowledge view built from repository snapshots, then re-resolve affected cross-repository dependencies against the candidate view. A single project mutation lock serializes persistence and activation; readers stay on their pinned view. Failed analysis, resolution, migration or activation preserves the prior active view. Scoped cleanup removes only unreferenced derived staging state, never authoritative files or the active view. Freshness reports source, analyzer, mapping, semantic and runtime dimensions independently; remote freshness may be `not_checked`.

### BC-04 — Identity, evidence and relationship model

Model system, integration, implementation and reviewed business granularity without duplicating source bodies. A logical entity ID is stable within project and entity type; versions record source revision and evidence fingerprint. An observation records what an analyzer found; a human binding records reviewed intent; a resolution records candidates and outcome. Typed relationship definitions constrain source/target kinds and direction. First-class integration operations identify API, event, data and job interactions. Unresolved, ambiguous and conflicting dependencies retain candidates and explanation; they do not receive invented target IDs. Expected, implemented and runtime behavior are distinct claims with independent provenance. Exact identity normalization and complete relationship-type enumeration require reviewed fixtures before implementation of each analyzer.

### BC-05 — Go implementation knowledge

The Go analyzer emits package, type, interface, function/method, symbol, call-edge, API route, configuration reference, error/log statement and source-location observations at an exact revision. A call graph is best effort: dynamic dispatch, reflection, generated code and unsupported framework patterns remain partial or unknown. API and event field metadata is emitted only when deterministically recoverable. Analysis profiles identify supported patterns, analyzer version and unavailable prerequisites. Raw source bodies stay in the pinned repository; indexed knowledge references locations. Technology-specific observations for HTTP, data, messaging and gateway follow BC-06–BC-10. Golden fixtures and codebase sampling determine supported patterns, rather than a universal completeness claim.

### BC-06 — Outbound HTTP and Resty

For supported Go Resty call patterns, record HTTP method, path template, base-URL/config reference, call site and revision. Distinguish literal route evidence from constructed or unresolved values. Resolve a destination operation only after environment-aware base URL and gateway rewriting evidence establish a unique target; otherwise emit candidate or unresolved resolution. A caller relationship is source evidence, not proof that the call ran or that a replacement is compatible. Other HTTP clients may be added through the analyzer contract without changing shared knowledge types.

### BC-07 — PostgreSQL and SQL knowledge

Extract datasource references, query/operation kind, tables, columns and source location where statically recoverable. SQL assembled dynamically or hidden behind helpers remains partial, with its contributing source references. Logical datastore identity is separate from physical host/database/schema binding, which is environment aware and evidence driven. A database adapter is optional for read-only runtime/schema inquiry; its absence must not block source ingestion. Existing psql connection mechanisms may be adapted only after contract and credential-safety review.

### BC-08 — Redis resource knowledge

Record configured Redis resource identity, key patterns and read/write/delete or other observed operation kinds with source provenance. Dynamic keys remain patterns or unresolved observations; do not claim a concrete key inventory. Logical resource and physical environment binding are separate. Redis availability is not a core Engine prerequisite.

### BC-09 — Kafka messaging knowledge

Record producer/consumer operations, topic/config references, message field metadata when deterministically available and source locations. Resolve a logical topic to cluster/environment-specific physical topic only through configuration and mapping evidence. Multiple candidates remain ambiguous. Runtime topic inquiry is a separate read-only adapter and does not silently promote observed traffic to expected behavior. Kafka availability is not a core Engine prerequisite.

### BC-10 — Gateway discovery and route rewriting

Collect gateway routes from supported configuration/source evidence and preserve source revision and environment. Model public route, rewrite rule and upstream destination as distinct observations. Resolution may combine source, gateway and human evidence; ambiguous or conflicting rewrites remain visible. A rewritten route must not be equated with a backend operation without method/path compatibility evidence. Unsupported gateway patterns report partial coverage.

### BC-11 — Human evidence and resolution lifecycle

Logical resource identity and physical environment binding are separate. Evidence requests have stable `EVR-001` style IDs, subject, question, deduplication key, candidate context and lifecycle. Interactive and batch submissions parse/validate YAML, preview effects and report conflicts before accepted bindings change. Accepted mappings are authoritative project files and may outlive a source re-ingestion; stale evidence is flagged when its subject changes. Automatic resolution is allowed only with sufficient unique evidence and records its explanation. Human mapping is never automatically rewritten from a runtime observation.

### BC-12 — Retrieval and query behavior

Exact identity lookup, indexed text/FTS5 search, typed graph traversal and revision-aware source retrieval are distinct strategies over one knowledge view. Domain queries (execution flow, impact, event and resource usage) select different relationship types over shared bounded traversal primitives. Path finding returns evidence for each hop and distinguishes shortest discovered path from proof of completeness. Every query enforces depth, nodes, edges, execution time and result limits, returning truncation, coverage and unknowns. No result under partial coverage cannot be interpreted as absence of dependency. Vector search is not a v1 dependency.

### BC-13 — Curated business semantics

Business rules and regulatory knowledge are curated Markdown/YAML with reviewed owner, source references and revision. Their freshness is assessed against source and mapping changes; stale rules remain visible with a reason and do not silently update from extraction. Business Q&A cites both curated claims and implemented/runtime evidence distinctly. On-demand semantic analysis may enrich an answer but may not become an authoritative fact without review.

### BC-14 — External analyzers and tools

Tool, adapter, workflow and skill are distinct responsibilities; no AI agent framework is embedded. CLI and tool invocations share a stable response envelope and error codes. Native components exchange typed Go structs. An external analyzer or tool communicates through a versioned JSON subprocess contract declaring capability, supported inputs, prerequisites, timeout, cancellation, output bound and error handling. Execute explicit binary plus argument vector; no shell interpolation of untrusted project text. Secrets remain in local provider configuration and are redacted from output. Unsupported language still yields partial repository/system knowledge. Tool discovery distinguishes installed runtime capabilities from planned registry entries and reports unavailable prerequisites.

### BC-15 — Project tools and runtime inquiry

A project owns adapter configuration and tool declarations; the Engine owns discovery, trust policy and response envelope. Engine-managed and agent-managed invocation modes are distinct. Runtime log, database or messaging inquiry is read-only by default, bounded and environment-scoped. Missing provider, credentials or permission returns a stable unavailable/error response without changing external state. External writes require action-specific human approval and a separately reviewed capability.

### BC-16 — Engineering workflows

System Q&A, debugging, impact and implementation planning use the same query primitives but distinct output contracts. Debugging records hypotheses, supporting and contradicting evidence. Impact separates structural reachability from reasoned effect and classifies direct, indirect, unknown and unsupported paths. Implementation plans show system-level then repository-level changes, check working trees before edits and record approvals for actions. Lightweight task artifacts include evidence, unknowns, verification and remaining work, excluding raw sensitive data. Agent-independent skills may compose generic and project-specific instructions without embedding an AI agent framework.

### BC-17 — Regulatory reporting

Report-field lineage connects source table/column, SQL or transformation, shared datasource and output field when supported evidence establishes each edge. The specialized workflow distinguishes static source, curated regulatory rule and runtime observation. Missing SQL, dynamic transformations or unbound datasource result in partial lineage and evidence requests, not a complete report claim. Shared datasource analysis can identify candidate impacts across reports; it does not infer regulatory correctness without human review.

### BC-18 — SQLite and recovery

One SQLite database per project is the only persistent extracted-knowledge store. WAL permits concurrent readers while one project mutation lock serializes writes. Migrations check schema compatibility before mutating; unsupported newer storage versions fail closed. Derived state can be rebuilt from authoritative YAML/Markdown and pinned source, preserving reviewed mappings. Crash recovery leaves one valid active project knowledge view; unreferenced staging rows can be cleaned by scoped policy. FTS5 and indexed adjacency support search and graph traversal. No server database, Redis, Kafka, vector store or LLM service is needed for core startup.

### BC-19 — Governance and migration

The human manual records workflows, prerequisites, side effects, expected outcomes and troubleshooting. Feature changes, contracts and documentation have one owner in the repository. The feature registry describes planned, in-progress, implemented, verified, blocked and deprecated capabilities separately from runtime-discovered binary capabilities. A feature is done only with applicable implementation, contract, tests, documentation, limitations and revision-aware verification evidence. Existing capability checks precede new implementation. Architecture amendments require human approval; public contract changes require versioning. Legacy tools are inventoried and classified reuse/adapt/replace/retire against Lattice contracts, but legacy source is not a blocking dependency. Release readiness requires core and project readiness reports, performance measurements and human acceptance.

### BC-20 — Deferred boundaries

Named baselines, knowledge export/import and dynamic plugin loading are deferred decisions. Working-tree overlay, vector search and advanced analysis are confirmed decisions to defer those capabilities from v1, not additional deferred decision statuses. Future shared knowledge begins with portable validated artifacts before centralized infrastructure is considered.

## Phase 01 implementation boundary

The implemented foundation provides `project add/use/status`, `repository set-path`, `storage init/info`, `doctor`, YAML validation and versioned JSON responses. It does not ingest source, activate a knowledge view or answer graph queries. The local registry defaults to `~/.config/lattice/config.yaml` and may be redirected by `LATTICE_CONFIG`; the derived SQLite store is `<project-root>/.state/knowledge.db`. See `docs/verification/phase01.md` for actual checks and limitations.

## Phase 02 implementation boundary

The Phase 02 implementation reads exact local Git commits, recognizes literal Chi-style `Get/Post/…` routes, Resty-style `R().Get/Post/…` outbound calls and `os.Getenv` base-URL references, and stores deterministic observations with source SHA and line. A project view atomically references repository snapshots. Missing accepted service binding produces a stable evidence request. A listed human YAML mapping with `status: accepted` binds an outbound observation to a service; exact method/path picks a unique route, otherwise resolution remains unresolved or ambiguous. Submission reuses unchanged snapshots. Forward and reverse queries cover one HTTP edge and report partial coverage and bounds. This slice does not claim full Go analysis, arbitrary framework support, FTS5 source search or general graph traversal.

## Phases 03–05 implementation boundary

The Phase 03–05 analyzer adds package, type/interface, function/method and direct-call observations. Statically matched package functions can resolve; selector calls remain partial. Integration extraction covers simple SQL literal tables/columns, Redis literal and dynamic key references, Kafka topic references, and strict `gateway.routes.yaml` public/upstream routes. Kafka literal-topic matches are candidates, not physical bindings. Gateway resolution requires one explicit service/method/path match. All observations cite exact source commits and locations.

Repository snapshots are keyed by source SHA, analyzer version and relevant manifest profile. Ingestion analyzes at most four repositories concurrently and activates only after all succeed. A new view records manifest, mapping and curated-input fingerprints separately. `knowledge status` compares current files and desired local Git refs with the active view, reports remote freshness as not checked, and identifies accepted mappings whose observation ID became stale. Readers pin one SQLite view in a read transaction. Scoped recovery removes only inactive staging generations; active and retired views remain. These capabilities do not complete general graph traversal, FTS5 search, physical Kafka/DB/Redis bindings, semantic indexing or a retention policy.

## Phases 06–08 implementation boundary

Phase 06 adds FTS5 indexing of observation metadata when built with the SQLite FTS5 tag, bounded multi-hop traversal over resolved edges, structural impact output separate from unassessed reasoned effects, v2 logical HTTP mappings with method/path applicability, single and batch mapping preview/submission with conflict rejection, and view-scoped curated YAML claims with source-revision staleness. The untagged build uses an explicit loaded-observation search fallback. The real synthetic source graph still has one resolved hop; multi-hop cycles are verified with a dedicated graph fixture.

Phase 07 adds `project inspect` for effective authority paths, manifest-listed project tool descriptors, availability and prerequisite reporting, local permission checks, direct read-only subprocess invocation, and a synthetic runtime mock. Missing provider, unauthorized action, agent-managed invocation and external-write attempts fail explicitly. Arbitrary project JSON Schema contents are not yet fully evaluated; real runtime providers are unavailable.

Phase 08 adds bounded context packets for Q&A, debugging, impact and planning; project instruction paths; worktree visibility; hypothesis evidence-ID checks; and an agent-independent skill. The Engine does not generate AI reasoning, verify root cause or execute implementation plans. Gate D passed at milestone scope on owner-reported tests; broader registered feature limitations remain in the feature registry and Gate D testing guide.

## Phase 09 implementation boundary

Repositories declared with `language: sql` or `language: python` are analyzed at exact local Git commits. The Phase 09 extractor records report definitions, Glue job-name metadata, SQL queries, datasource tables and columns, output fields, supported projections and source locations as ordinary project observations. A supported direct column, alias or simple cast creates one static field-to-column resolution within the same repository snapshot. Dynamic Python SQL, joins, computed expressions, unsupported statements and unbound physical datasources remain partial or unresolved. An evidence request can identify an unresolved output field.

`report trace` and `report impact` query the active shared knowledge view. Shared table names identify candidate report impacts; they do not establish a physical connection, regulatory correctness or runtime execution. Expressions are stored as digests rather than raw SQL text. Source retrieval remains pinned to the original Git commit. The Engine does not execute report code or introduce a separate regulatory store.

## Phase 10 source pilot implementation boundary

The owner-supplied source-only pilot exercises three local `develop2` Go repositories; the common library is a read-only reference, not an active project repository. Analyzer v7 recognizes supported chained Resty calls with file-level string constants and associates each outbound operation with its configured client identity and source configuration reference. Static nested Gin groups and RouterGroup propagation across functions/files produce effective method/path, handler identity and contributing source lines. Dynamic group prefixes remain partial; multiple legitimate registration call sites produce separate routes. Unresolved client configurations are not borrowed from another client in the same file. These are source facts, not environment or runtime observations.

A schemaVersion 3 HTTP mapping binds one source repository/service configuration reference to one logical target service in the selected manifest environment. It may apply to multiple outbound operations and survives source revision and method/path changes while applicability remains valid. v1 observation and v2 operation mappings remain readable. The resolver records service binding status separately from endpoint match status. An accepted service binding may therefore coexist with an unresolved endpoint. Exact method/path matching uses extracted target routes; unsupported URL base paths, gateway rewrites, dynamic dispatch and physical resource identity remain explicit limits. Proposed mappings are never auto-accepted. Evidence requests deduplicate missing service bindings by configuration identity and environment, while endpoint gaps remain operation-specific source requests. The project-specific `sit2` Kustomize configuration is cited in the proposed binding but is not ingested as a revision-aware snapshot or checked at runtime.

Mapping IDs are unique within a project across all supported mapping versions; identical IDs in different projects are independent. For v3 HTTP service bindings, one logical identity is the binding type, environment, source repository, source service and configuration reference. A second file with that scope is a duplicate, or a conflict if its target differs, even if it uses another ID or remains proposed. The environment key constrains applicability but does not name a new logical binding; source revision, observation, operation, evidence, status and target are not identity fields. A deterministic suggested ID uses the existing stable hash helper, but existing user IDs remain valid. Project ID changes require a new local state root and re-ingestion because `.state/knowledge.db` has one active-view pointer, not project-keyed active views. Preserve old project state and verification history; see `docs/migration/project-id-dlp.md`.

Observation IDs include the analyzer version so distinct snapshots cannot silently share a global observation row. Activation rejects cross-snapshot observation-ID collisions and verifies stored observation counts before reusing a snapshot. When an FTS5 index is first created for an existing store, stored observations are backfilled once. These safeguards preserve one complete active view across analyzer upgrades; clients must refresh observation IDs and context after a new analyzer version is ingested.
