# Phase 11 V1 release readiness — Gate F candidate

**Gate E: owner accepted. Gate F: functional review 8/8, formal approval pending. Release approval: pending.** `scripts/release_check.py` inspects a version-stamped binary and one isolated project view, and reports `candidateReadyForGateF` separately from `releaseReady`. A passing candidate check does not approve publication. Feature F-015 and AC-015 remain `in_progress` until their full release gate, including formal human approval and representative performance thresholds, is satisfied.

## Readiness boundaries

| Area | Current evidence | Boundary |
| --- | --- | --- |
| Core Engine candidate | Go/contract/acceptance regressions, version/schema identity, local installer, host package and error/diagnostic improvements | Gate F human review and a clean committed release revision are pending |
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

The owner-reported Gate E pre-acceptance measurement (v7) and exploratory paired-agent timings are preserved in `docs/verification/gate-e.md`; the assisted aggregate was 15.4% slower across four reported pairs. Phase 11 v8 measurements use a separate copy of the `dlp` package, not the owner-accepted active project. These measurements are not a representative target or statistically controlled performance comparison. The owner approved Local V1 pilot thresholds on 2026-12-13; they have not yet been measured against a clean candidate. The automated candidate check therefore always reports `releaseReady: false` pending Gate F human acceptance and threshold review. No claim of lower elapsed time, token use or cost is made.

This candidate is built from an uncommitted source tree because commit/push was not authorized. `v1.0.0-rc.1` is a local candidate stamp, not an official released version. `scripts/package.sh` refuses dirty source by default; `--allow-dirty` is only for isolated Gate F test artifacts. A clean committed release, signed distribution, cross-platform builds, real runtime and full-platform validation are outside this Gate F candidate.

The owner subsequently reported Gate F functional review PASS 8/8. The human-tested archive and raw measurement remain available and are recorded in [Gate F evidence](../verification/gate-f.md). The candidate's dirty VCS flag, approved but unmeasured scoped performance targets and formal release decision keep F-015/AC-015 in progress. [Final review](final-review.md) proposes one scoped release decision, a repeatable benchmark and a safe upgrade/rollback procedure. No published release or permanent project upgrade is claimed.

The approved local benchmark and predeclared search correctness cases are in [approved-local-v1-gate.md](approved-local-v1-gate.md) and [pilot-search-workload.json](pilot-search-workload.json). The three-repository boundary does not limit Engine repository count.
