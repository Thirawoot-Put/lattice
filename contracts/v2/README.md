# Version 2 mapping contract

`mapping.schema.json` adds a logical HTTP subject identity to the v1 mapping contract. `logicalId`, `subjectMethod` and `subjectPath` are required for schema version 2; `observationId` is optional review provenance. A mapping applies only to an active outbound observation with exactly that logical ID, method and path. A source revision may change the observation ID without changing applicability. A changed method/path makes the accepted mapping stale and requires review. The v1 observation-specific contract remains supported.

`impact-result.schema.json` separates resolved structural reachability from reasoned effects. The current Engine reports reasoned effects as `not_assessed`; agent or human interpretation must cite the structural evidence separately.

`tool.schema.json` and `tool-registry.schema.json` define a project tool descriptor and registry. The Engine currently checks descriptor fields and local schema file paths, then checks a minimal redacted JSON output envelope. Full evaluation of arbitrary project input/output schemas is pending.

`evidence-preview.schema.json` describes a read-only batch preview. Invalid proposals and conflicting resolutions remain visible. Batch activation rejects accepted conflicts before switching the active view.

`project-inspect.schema.json` reports effective project and local paths without changing the v1 project-status shape.
