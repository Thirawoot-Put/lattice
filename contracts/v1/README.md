# Public JSON contracts v1

JSON Schema Draft 2020-12 contracts govern machine payloads and parsed human YAML. `project-manifest`, `mapping`, `local-config`, and governance registry schemas validate YAML. `observation`, `resolution`, `knowledge-view`, `evidence-request`, `query`, `response` and `tool` are public data boundaries. Phase 01 CLI and local configuration/storage responses implement the relevant contracts. Other contracts are planned and do not imply working APIs. `scripts/validate_spec.py` validates every schema with a genuine Draft 2020-12 validator and checks positive/negative fixtures and references. Breaking changes require v2 and a migration record.

Phase 01 success `data` payloads have dedicated `project-status`, `doctor` and `storage-info` schemas. `response.schema.json` remains the common envelope; early failures may omit project and knowledge-view context. These payloads are public contracts, not implemented commands.

Phase 02 additions: `ingest-result.schema.json` validates activation and repository reuse; `query-result.schema.json` validates the bounded HTTP query data. The common `response.schema.json` remains the CLI envelope. `observation.schema.json`, `resolution.schema.json`, `evidence-request.schema.json` and `mapping.schema.json` validate the corresponding records.

Phase 05 adds `knowledge-status.schema.json` for separate source, manifest, mapping, analyzer, semantic and runtime freshness, and `recovery-result.schema.json` for scoped staging cleanup. `query-result.schema.json` now permits exact `get` results. The ingest result includes `staleMappings`; a stale accepted mapping never changes a new observation automatically.
