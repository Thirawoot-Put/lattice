# Lattice agent instructions

Treat `docs/technical-specification.md` as architecture authority, `docs/decisions/registry.yaml` as decision status authority, and `docs/features/registry.yaml` as implementation status authority. Requirements and acceptance criteria are in `docs/requirements/registry.yaml` and `docs/acceptance/registry.yaml`. Feature status must reflect actual code and evidence. Do not describe planned specifications or synthetic fixtures as working software.

Before implementing a feature: check the registry, read linked decisions and contract, inspect the current repository and Git status, and identify acceptance criteria. Preserve user changes. Add packages only when a vertical slice needs them. Do not import legacy Nexus behavior without checking Lattice contracts.

Maintain stable IDs, provenance, revision, environment, freshness, coverage, and unresolved states. Never silently promote an observation to a verified fact. Keep credentials, raw sensitive runtime data, and generated state out of Git. Validate JSON against `contracts/v1` and test both success and explicit failure states. Update the manual, feature status, and roadmap only when implementation evidence justifies it.

Implement the approved roadmap one vertical slice at a time. Stop at defined Human Acceptance Gates; do not commit or push without authorization.
