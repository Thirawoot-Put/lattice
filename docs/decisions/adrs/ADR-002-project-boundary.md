# ADR-002 — Separate reusable engine from project knowledge

Status: accepted design. Decisions: D-018–D-031, D-176–D-190.

The engine is reusable and contains no project facts. Each project has its own manifest, curated knowledge, mappings, adapters and local derived state. Repository and service identities remain separate. Shared configuration uses relative paths; machine-local checkout mappings and credentials do not enter Git. A project selection must be explicit or use a visible local active-project registry. The synthetic fixture demonstrates this boundary without requiring sibling directories.
