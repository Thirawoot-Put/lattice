# Local V1 release readiness — Gate F accepted

**Gate E and formal Gate F: owner accepted. Local V1 pilot release: authorized. Remote publication and permanent DLP upgrade: not authorized.** `scripts/release_check.py` derives `releaseReady` from the tracked owner approval, clean `v1.0.0` revision, package checksum/binary/skill/docs, current isolated project and raw approved benchmark; a candidate-only check does not approve release. AC-015 is verified at the Local V1 gate scope. F-015 remains `in_progress` for its broader registered agent-skill and legacy-migration dependencies.

## Readiness boundaries

| Area | Current evidence | Boundary |
| --- | --- | --- |
| Local V1 Core Engine | Gate F owner approval, clean b5e6aca candidate, Go/contract/acceptance regressions and approved pilot benchmark | Final clean v1.0.0 package checks precede the local tag; no remote publication |
| DLP three-repository pilot | Gate E owner accepted v7 view `view-40a9d65d1ff5b81c`; isolated v8 re-ingestion and accepted binding rehearsal | Candidate analyzer has not replaced the owner-accepted project view; deployment/runtime behavior remains unknown |
| Full DLP platform | Three selected source repositories only | Additional repositories, physical resource mappings and full dependency coverage unverified |
| Real runtime/providers | Synthetic/mock tool behavior only | Production provider availability and runtime observations unverified |
| Real regulatory reports | Phase 09 synthetic 7/7 human acceptance | Real report repository, physical datasource and regulatory correctness unverified |

## Gate E findings classified

| Finding | Phase 11 disposition | Evidence or remaining work |
| --- | --- | --- |
| E-OBS-01 stale binary | Addressed for candidate | `version` reports Engine/VCS/analyzer/schema identity; installer refuses implicit replacement; installation guide explains upgrade |
| E-OBS-02 manifest error code | Fixed | Registered malformed manifest now returns `INVALID_MANIFEST`; absent registration remains `PROJECT_NOT_FOUND`; regression test added |
| E-OBS-03 unresolved report impact | Fixed for supported static reports | Column-specific impact includes unresolved fields in `unknowns` when column dependency cannot be excluded; no false `candidateFields` edge |
| E-OBS-04 semantic correctness | Release limitation | Freshness is version/input consistency, not business or regulatory correctness; owner review remains distinct |
| E-OBS-05 error/log discovery | Partial improvement | Selected literal standard/helper error and log templates become pinned `go-diagnostic` observations; dynamic messages and unknown helpers remain partial |
| E-OBS-06 agent overhead | Operational improvement, performance claim deferred | Workflow skill avoids repeated startup/context calls and bounds initial search; Gate E paired tasks did not show time advantage |
| E-OBS-07 Go call graph coverage | Deferred follow-up | No aggregate-count chasing; representative unresolved internal calls need a focused importance review |
| E-OBS-08 Kustomize knowledge | Deferred follow-up | Reviewed `sit2` mapping evidence is accepted, but Kustomize is not an ingested revision-aware source snapshot |
| E-OBS-09 developer onboarding | Addressed for current CLI | `docs/onboarding/developer.md` covers installed binary, project/ref/environment setup, ingestion, evidence, agent/tools and upgrade |

## Performance and governance limits

The owner-approved Local V1 benchmark on clean candidate `b5e6aca` passed: fresh ingestion p95 6,274.704 ms (5 runs, threshold 15,000), unchanged reuse p95 382.244 ms (20 runs, threshold 1,000), and search p95 119.339 ms (30 runs, threshold 250). Every incremental run reused 3/3 snapshots; every verified view resolved 8/8 accepted HTTP operations; functional failures were zero. The raw sample file, host conditions and checksum are recorded in [formal Gate F approval](../verification/gate-f-approval.md) and held outside the Engine repository. With five cold samples nearest-rank p95 is the observed maximum and is not a robust population estimate. Database size, CPU and RAM are informational, not acceptance targets.

The final `v1.0.0` local package must be built from a clean committed revision with the same Go-source fingerprint and rerun applicable checks after packaging changes. The package includes the compatible operational skill and manual/onboarding files. The release check verifies actual final binary/package identity and benchmark evidence with the tracked owner decision before reporting `releaseReady: true`. Local release readiness does not imply push, remote publication, production runtime, real regulatory correctness, full DLP adoption, large-scale performance or agent time/token/cost superiority. The permanent owner-accepted DLP view is not upgraded by release finalization.

The pre-acceptance Gate E paired-agent aggregate was 15.4% slower for the Lattice-assisted runs; no agent performance advantage is claimed. The [Local V1 benchmark contract](approved-local-v1-gate.md), [owner decision](../verification/gate-f-approval.md), [developer onboarding](../onboarding/developer.md) and [upgrade/rollback plan](../testing/local-v1-performance.md) define the usable local boundary.
