# ADR-003 — Preserve observations, mappings and uncertainty

Status: accepted design. Decisions: D-056–D-058, D-081–D-084, D-087–D-117.

Analyzers emit deterministic observations tied to immutable source revisions. Human mappings and runtime observations are separate evidence. Resolution records candidates, accepted bindings, conflicts and unresolved dependencies. Query results disclose provenance, freshness, coverage and truncation. Expected behavior, implemented behavior and runtime behavior are different claims. No automatic promotion from one claim class to another.
