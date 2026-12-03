# ADR-005 — Human YAML and machine JSON boundaries

Status: consolidated design, awaiting human review. Decisions: D-012, D-027, D-130, D-144, D-150, D-183, D-192.

YAML is used for human-managed manifest, mapping and governance registries. Native Go components exchange typed structs. SQLite alone persists extracted knowledge. JSON is used for versioned external protocols, CLI machine output, schema contracts and inspection/export. YAML files are parsed and validated against the applicable v1 JSON Schema. A schema change that breaks existing consumers requires a new contract version and migration note.
