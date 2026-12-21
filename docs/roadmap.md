# Confirmed implementation roadmap

Phase 00 technical reconciliation and human acceptance passed on 2026-12-03. Phase 01 has a working foundation and Human Acceptance Gate A passed. Phase 02 and Human Acceptance Gate B passed on 2026-12-08. Phases 03–05 and Human Acceptance Gate C passed at their defined milestone scope on 2026-12-09, based on owner-reported clean-fixture tests. Phases 06–08 and Human Acceptance Gate D passed at their defined milestone scope on 2026-12-09, based on owner-reported tests. The owner reported PASS for all 16 Gate E tests on 2026-12-11: Phase 09 synthetic reports 7/7 and Phase 10 `dlp` pilot 9/9. The `sit2` configuration binding was accepted in view `view-40a9d65d1ff5b81c`; Gate E is closed at milestone scope. The owner reported Phase 11 functional review PASS 8/8 on 2026-12-12 and formally accepted Gate F and the Local V1 pilot scope on 2026-12-14. The approved 5/20/30 benchmark passed on clean candidate b5e6aca; Phase 11 is complete at its Local V1 release milestone after final local package checks. Broader F-015 dependencies remain in progress. Broader feature scopes remain partial where documented. Phases are milestones; S1–S7 are subordinate technical slices. Core Engine, project pilot, full platform, real runtime and real regulatory readiness are separate assessments. Local V1 pilot numeric thresholds were measured and passed on b5e6aca;  no agent performance superiority or full-platform threshold has been established.

Phase 10 identity hardening checks duplicate mapping IDs and v3 canonical binding conflicts before activation. With owner authorization, the source pilot migrated from `loan-pilot` to permanent project ID `dlp` at the same preferred root on 2026-12-11 using fresh derived state. The original project remains a verified rollback archive. The owner subsequently accepted the one v3 binding; eight old v2 proposals remain archived and unlisted because their project-scoped IDs are inapplicable to `dlp`. See `docs/migration/project-id-dlp.md`, `docs/verification/gate-e.md` and the project verification record.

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

## Broader registered scope after Local V1

Milestone acceptance does not close the broader features below. During Phase 10, test applicability and collect representative project evidence; unresolved scope remains a Phase 11 release-readiness issue unless the owner approves an explicit scope change.

| Remaining capability | Feature references | Current boundary |
| --- | --- | --- |
| Qualified Go package identity, type-aware calls, error/log knowledge | F-019, F-005 | Direct calls and selected symbols only |
| Physical PostgreSQL, Redis and Kafka bindings | F-021–F-023, F-007 | Source operations and candidates, no verified environment resource |
| Stable logical mapping reuse, evidence lifecycle/history | F-007, F-006 | v2 operation and v3 configuration-scoped HTTP mappings work; history and physical binding freshness are not durable |
| Explicit Git fetch/sync and snapshot retention | F-003, F-004 | Local pinned revisions and staging recovery work |
| Curated semantic knowledge and complete contract validation | F-025, F-027 | Curated YAML and bounded tool envelope; broader formats/schema evaluation partial |
| Durable agent task context, multi-hop integration and real runtime adapters | F-011, F-005, F-009 | View-scoped context, graph unit test and synthetic runtime only |
| Regulatory lineage and shared datasource impact | F-014, F-026 | Phase 09 synthetic scope accepted at Gate E; real report and physical datasource still unverified |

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

## Post-V1 P0 identity maintenance

The v8 duplicate `SetBaseURL` extraction blocker has a v9 patch candidate and isolated 29-repository ingestion evidence in `docs/verification/p0-observation-identity-2026-12-21.md`. The specification, acceptance, mapping and isolated scale checks passed. The owner accepted the scoped P0 patch results for v1.0.1 local release on 2026-12-21. Permanent KTB upgrade and remote publication remain separate decisions.
