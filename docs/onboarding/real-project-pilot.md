# Representative real-project pilot — preparation

Phase 10's three-repository `dlp` source pilot at `/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2` passed Gate E at its defined scope on 2026-12-11; the reviewed `sit2` HTTP binding is accepted. This document remains a preparation checklist for **other** representative pilots. For day-to-day CLI operation, use [developer self-service](developer.md). For a new pilot, start with 2–4 repositories: one caller, one service or integration implementation, and one report repository if report value is part of the pilot. Keep the project manifest, mappings, tool descriptors and agent instructions in a separate project directory. Do not place credentials, runtime payloads or customer records in these files or in measurement artifacts.

## Required inputs from the project owner

1. Absolute paths to existing **local** Git checkouts, each repository ID, intended branch/ref, and permission to read those exact commits. Identify the 2–4 pilot repositories; do not expand to the full platform yet.
2. Project ID and approved local directory for the manifest and derived `.state` database. Supply repository language/profile and service IDs. State which environment is in scope; do not assume production.
3. Existing authoritative service/resource mapping files and the owner of each. Supply gateway and Kustomize source paths, branches and relevant environment overlays. Missing evidence is an explicit unknown.
4. Existing project-specific tools or adapters, if any: descriptor paths, local executable paths, trust mode, prerequisites and permitted read-only actions. Do not send credentials. Tool invocation and repository fetch require separate explicit authorization.
5. Project instructions or agent skill paths that the pilot agent should follow, plus two or more bounded representative tasks and expected review owner. Include one query/impact task and one report task if regulatory reporting is in scope.
6. Data handling boundaries: which local source paths may be read and which identifiers or sample data must be excluded from stored knowledge and exported evaluation artifacts.

## Onboarding sequence

1. Review the selected manifest, source refs, local paths and authority paths with `project inspect` and `project status`. Confirm that `repository set-path` points to existing local checkouts. No command implicitly fetches, checks out or resets Git.
2. Run `doctor` and `ingest run` in a separate local config and project state. Record exact source SHAs, analyzed versus reused repositories, coverage, unknowns and pending evidence requests.
3. Review source evidence with `query get`, `source show`, `query forward|reverse`, and, where relevant, `report trace|impact`. Preview authoritative HTTP mappings before accepted submission. Record physical PostgreSQL, Redis and Kafka bindings as unknown until supported project evidence establishes them.
4. Review gateway/Kustomize and environment applicability against the selected source revisions. Current extraction supports only documented gateway shapes; Kustomize and physical resource binding may require project-specific evidence and remain partial.
5. Inspect tools before any invocation. The current Engine permits only explicitly configured, permissioned local read-only adapters. A production provider adapter is not bundled. Do not invoke an external provider or mutation as part of preparation.
6. Measure initial and repeat ingestion, snapshot reuse, SQLite size, query latency, observation/resolution counts and evidence workload with `scripts/measure_pilot.py`. Use a fresh project state for an actual initial-ingestion measurement. An existing state is labeled `existing-view-baseline`.
7. Compare paired agent tasks with and without Lattice. Give both runs the same task, source access, model, time budget and acceptance rubric. Record start/end time and token usage only if the agent system exposes them; otherwise mark them unavailable. Review claim accuracy and evidence quality manually against pinned source and mapping evidence.

## Separate readiness reports

**Core Engine readiness** is based on synthetic contracts, regression results, explicit limits and source revision. **Loan Project readiness** additionally requires approved real repository pins, environment/mapping authority, source coverage, representative tasks, data handling review, project-specific adapter availability and human verification. Gate E cannot be accepted from synthetic evidence alone.

## Paired task record

For each task, record: task ID, exact prompt, repository/ref set, context view ID (Lattice run), agent/model/version, allowed tools, start/end times, token use if exposed, expected facts, correct facts, unsupported claims, cited facts with valid source SHA or mapping reference, missing evidence requests, and reviewer result. Run the baseline without Lattice on the same source snapshot. Do not treat a synthetic adapter result as a production runtime observation.
