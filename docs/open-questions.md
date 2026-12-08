# Open questions and review classifications

## Resolved in this reconciliation

- The owner recovered 38 missing decision titles and consolidated meanings. They are recorded in `decisions/registry.yaml` as **non-verbatim** summaries.
- D-012, D-013 and D-101 are recorded in `decisions/amendments.md`.
- Human-managed manifests, mappings and registries use YAML. JSON Schema remains the machine-readable contract.
- `EVR-001` is the evidence-request ID form. A project knowledge view is distinct from repository snapshots. Early errors may lack project/view context. Resolution records carry unresolved, ambiguous and conflict states separately from human mappings.
- Phase 00–11 milestones are restored in `roadmap.md`.

## Deferred capability detail after Phase 00 acceptance

1. No verbatim historical decision text is present in the registry; some older decisions retain title/summary-level coverage only. The owner accepted the consolidated baseline; preserve provenance and refine dependent details during their implementation phase.
2. Older decisions with only title/summary-level evidence need focused detail when their dependent capability is implemented, without reopening Phase 00.
3. Installer behavior for `lat` is specified as collision-safe symlink preference; exact platform-specific install/rollback behavior remains an implementation design decision.
4. Traversal, retention, ingestion concurrency and benchmark thresholds need representative measurements; do not invent numeric targets.
5. YAML manifest paths and local overrides have v1 structural schemas, but security policy for allowed filesystem roots and path normalization needs Phase 01 acceptance cases.
6. Runtime provider payload redaction and adapters need Phase 07 contracts and project-specific review.
7. The owner confirmed Phase 00 passed and accepted Human Acceptance Gate A on 2026-12-03; implementation evidence is tracked in the feature and AC registries.

## Behavioral audit findings

The per-decision classification is in `decisions/registry.yaml`. The following confirmed decisions remain **insufficiently specified** for their own capability; their exact missing information is recorded there:

- D-003: Jira issue input, issue-to-system mapping and impact result contract.
- D-089: logical ID normalization, rename and collision policy.
- D-090: complete relationship type/direction/endpoint registry.
- D-091: stable integration-operation identity and schema.
- D-110: batch evidence file format, transaction and partial failure.
- D-111: evidence preview payload, validation errors and side-effect boundary.
- D-119: project tool registry YAML format and precedence.
- D-145: external subprocess invocation/result schema, cancellation and secret fields.
- D-151: inspection/export command, payload and redaction rules.
- D-171: task artifact identity, lifecycle, storage and retention.
- D-185: mapping file grouping and sharding rules.
- D-191: skill/project workflow composition interface and precedence.

These are later-phase capability gaps except where Phase 01 uses logical identity or configuration. Phase 01 may define a provisional project/repository ID policy while the full entity identity registry is completed before Phase 02. The owner accepted Phase 00 with these classified later-phase gaps. Exact historical wording remains unavailable; the audit does not claim verbatim recovery.
