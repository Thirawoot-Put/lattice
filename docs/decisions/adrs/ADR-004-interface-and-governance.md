# ADR-004 — CLI and contract-first vertical slices

Status: accepted design. Decisions: D-152–D-175, D-176–D-200, D-228.

`lattice` is canonical, `lat` is an optional conflict-safe alias, and `cmd/lattice/` is the entry point. Build one vertical slice at a time, adding packages only when needed. Public CLI and tool outputs share versioned contracts. Keep feature state in the registry; promote from planned only with implementation and acceptance evidence. Agent skills orchestrate engine capabilities and do not embed an agent framework.
