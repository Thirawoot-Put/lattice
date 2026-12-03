# ADR-001 — SQLite is the primary derived knowledge store

Status: accepted design. Decisions: D-012, D-125–D-151, D-181.

Context: the initial discussion questioned whether JSON/YAML files alone could handle graph traversals, cross-repository joins, revision freshness and partial rebuilds. A later explicit user confirmation accepted SQLite.

Decision: one SQLite database per project stores derived, indexed knowledge; authoritative manifest, mappings and curated knowledge remain files. Use WAL, serialized mutation and atomic snapshot activation. JSON is a versioned interchange and inspection format, not a parallel persistent extraction store.

Consequences: implement migrations and rebuild paths, FTS5 search and bounded SQL/Go traversal. Keep DB files out of Git. Benchmark before choosing scale defaults. The exact wording of some related IDs is unavailable; see `../registry.yaml` and `../../open-questions.md`.
