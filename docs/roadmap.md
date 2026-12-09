# Confirmed implementation roadmap

Phase 00 technical reconciliation and human acceptance passed on 2026-12-03. Phase 01 has a working foundation and Human Acceptance Gate A passed. Phase 02 and Human Acceptance Gate B passed on 2026-12-08. Phases 03–05 and Human Acceptance Gate C passed at their defined milestone scope on 2026-12-09, based on owner-reported clean-fixture tests. Phases 06–08 have automated Gate D candidate slices as of 2026-12-09; Human Acceptance Gate D remains open. Broader feature scopes remain in progress where documented. Phases are milestones; S1–S7 are subordinate technical slices, not replacements for the confirmed roadmap. Human acceptance is milestone-based. Core Engine readiness and project integration readiness are separate reports. Numeric performance thresholds require representative measurements.

| Phase | Prerequisites | Feature references | Deliverables | Measurable exit criteria |
| --- | --- | --- | --- | --- |
| Phase 00 Specification & Governance Bootstrap | Confirmed decisions and owner brief | F-001–F-027 (spec only) | Decision, requirement, feature, AC, contract and governance baseline | Reproducible structural validation passed; content gaps classified; owner approved the baseline for implementation |
| Phase 01 Engine & Project Foundation | Phase 00 human approval; independent Git boundary | F-016, F-017, F-001, F-002, F-004, F-018 | CLI, YAML manifest/local config, project registry, SQLite and doctor contracts | Automated Phase 01 checks pass; Human Acceptance Gate A confirms the working foundation |
| Phase 02 First End-to-end Vertical Slice | Phase 01 | F-003, F-004, F-005, F-007 | Disposable Git fixtures, Go acquisition→analysis→SQLite→resolution→query | One reviewed golden fixture and failure recovery path pass end to end |
| Phase 03 Go Implementation Knowledge | Phase 02 | F-003, F-019, F-005 | Go package, route, symbol and call knowledge | Reviewed expected outputs and unsupported patterns reported |
| Phase 04 Data & Messaging Integrations | Phase 03 | F-020, F-021, F-022, F-023, F-024, F-007 | Resty, PostgreSQL, Redis, Kafka and Gateway observations and bindings | Distinct observations and candidate resolution validated |
| Phase 05 Knowledge Lifecycle & Reliability | Phase 02–04 | F-003, F-004, F-007 | Incremental rebuild, freshness, retention, recovery | Crash/partial failure/contention tests preserve active view |
| Phase 06 Query & Human Evidence Experience | Phase 05 | F-005, F-006, F-010, F-025 | Search, bounded traversal, evidence requests, mappings and semantic freshness | Query and mapping contract tests pass, partial results visible |
| Phase 07 Project Tools & Runtime Inquiry | Phase 06 | F-008, F-009, F-027 | Capability registry, external analyzer/tool contract, adapters and runtime inquiry | Availability and permission failures explicit; read-only default |
| Phase 08 Agent Workflows | Phase 07 | F-011, F-013 | Agent-independent skills, debug and implementation workflows | Evidence, unknowns and limitations included in output |
| Phase 09 Regulatory Report Integration | Phase 08 | F-014, F-026 | Report field lineage, shared datasource analysis and specialized workflow | Synthetic lineage and human acceptance evidence |
| Phase 10 Real Project Adoption | Phase 09 | F-012 | Project-specific integration, optional legacy migration | Core/project readiness reported separately; migration parity evidence |
| Phase 11 V1 Release Readiness | Phase 10 | F-015 | Binary distribution, compatibility, performance and release record | Functional/technical/human evidence and measured thresholds accepted |

Earlier S1–S7 map approximately to Phases 01–08; only the phase table is milestone authority. Full executable synthetic source fixtures are a Phase 02 deliverable. Phase 01 needs their contract and planned scenarios, not their implementation.

## Subordinate slice mapping

The feature registry retains the earlier slice IDs. They are work packages within the canonical phases, not independent milestone gates.

| Slice | Primary phase(s) | Features |
| --- | --- | --- |
| S1 | Phase 01 | F-016, F-017, F-001, F-002, F-018 |
| S2 | Phase 01–02 | F-003, F-004 |
| S3 | Phase 03 and Phase 06 | F-005, F-019 |
| S4 | Phase 04 and Phase 06 | F-006, F-007, F-020, F-021, F-022, F-023, F-024, F-025 |
| S5 | Phase 07 | F-008, F-027 |
| S6 | Phase 07–09 | F-009, F-010, F-013, F-014, F-026 |
| S7 | Phase 08–11 | F-011, F-012, F-015 |
