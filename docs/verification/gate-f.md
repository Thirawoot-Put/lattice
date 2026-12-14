# Gate F functional review — owner report, 2026-12-12

The owner **formally accepted Gate F and authorized Local V1 release on 2026-12-14**; see `gate-f-approval.md`. The 2026-12-12 functional review below is owner-reported, not an independently witnessed transcript. The owner reported PASS for F-01 installation/version, F-02 package integrity/installer safety, F-03 old view compatibility, F-04 isolated ingestion/reuse, F-05 binding preservation, F-06 diagnostics/report impact, F-07 release check/agent exercise and F-08 operational docs: **8/8**.

## Owner-reported functional acceptance

The human-tested candidate identified itself as `v1.0.0-rc.1`, analyzer `source-knowledge-v8`, Go `go1.27.4`, manifest/storage/response schema 1, mapping schemas 1–3, VCS revision `d470f28f41c4e3d1c6050592026c07edafc911d8` and `vcs.modified: true`. The isolated `dlp`/`sit2` view was `view-5cfdf4c6465a4a82`. The accepted binding `bind-8d47cfb0c6d8e8a2` remained current and resolved eight operations, services and endpoints; preview said `applicableEnvironment: true`, `requiresAcceptedSubmission: false`, `wouldChange: false`. Exact diagnostic search returned two partial source observations, `obs-384c815bdc65d76c` (`errx.Wrap`, line 221) and `obs-a8998de367aa8eca` (`errx.New`, line 233), pinned to `orch-lending-disbursement@d8a1f2ee282c331e3f41087d44345a34cdd0115b`. Phase 09 regression passed 23 contract-validated CLI calls. Release check reported `candidateReadyForGateF: true`, `releaseReady: false`, `resolvedOperations: 8`, `blockers: []`; no runtime providers were configured.

The external agent correctly used one startup `version`, `project inspect` and `knowledge status` each, one debug workflow context, pinned source inspection and an accepted HTTP resolution. It distinguished static source facts from three unverified runtime/root-cause hypotheses. No reliable token count, elapsed-time improvement, production call or runtime observation is claimed.

## Preserved human measurement

The owner's raw `measurement.json` remains available at the owner's isolated Gate F test directory and was preserved byte-for-byte at `/private/tmp/lattice-gatef-human-measurement-preserved.json`, SHA-256 `4be6c7b0ac90d1c9310b3aa33f02516b937eb08c5741906072c3b5afca3017d8`. This private project measurement is excluded from the Engine release commit. It pins the same three source revisions as Gate E. It reports 14,678 observations, 767 diagnostics, 10,269 resolutions (518 resolved, 9,751 unresolved), 10 pending requests, fresh ingestion 5,825.891 ms (3 analyzed), incremental ingestion 333.901 ms (3 reused), and exact search median 85.667 ms over five runs with two results. Database size was 35,762,176 bytes, WAL 0. These are one pilot run and five query samples, not representative approved thresholds. The smaller v8 database relative to v7 is an observation only; lifecycle/retention was not controlled.

## Candidate revision reconciliation

The earlier automated record used Engine HEAD `1755c39009297067454e3ef2a84f003904886828` plus uncommitted Phase 11 files. The resulting Go-source/go.mod/go.sum fingerprint was SHA-256 `e7205d4e13ddb195d76257468377b965606874a6f1077f4b7dc232cc13f775ff` using the method in `phase11.md`. Current Engine history is `1755c390` → `d470f28f41c4e3d1c6050592026c07edafc911d8` (committed Gate E/Phase 11 implementation) → `af31ca571c296ad1e7bfecb4243c72ae9e6117b5` (adds only `test-result.txt`). The current 41 Go files plus go.mod/go.sum reproduce that fingerprint; `git diff d470f28 af31ca5 -- '*.go' go.mod go.sum` is empty. Thus the reviewed source implementation matches the earlier verified source set, while `vcs.modified: true` prevents proof that the human binary was built from that exact clean tree solely from its version metadata.

The human-installed binary SHA-256 is `9768d90d54cc31d1818de5214594e5c1d7b6019482d99ce9b061292ca499594b`; the `lattice` member of the human package is byte-identical, and the package checksum passed. Package SHA-256 is `1c693fc1316633b51744739297ec32b8880bc09bdb1efad5ff997be03a1f5fdc`. `go version -m` confirms the reported d470 revision, dirty flag, Go version, FTS5 tag and darwin/arm64 build. A clean release rebuild and targeted verification remain mandatory before binary identity and release approval can be asserted.

The permanent Gate E view was checked read-only after the human test: `view-40a9d65d1ff5b81c`, project `dlp`, mapping freshness `current`; analyzer freshness is `stale` under v8 as expected. No permanent project upgrade was performed.

Targeted regression on current Engine HEAD `af31ca571c296ad1e7bfecb4243c72ae9e6117b5` passed: `GOCACHE=/private/tmp/lattice-gatef-go-cache go test -tags sqlite_fts5 -count=1 ./cmd/lattice ./internal/knowledge ./internal/project ./tests`. After the Gate F documentation/registry update, `scripts/validate_spec.py` passed 32 schemas, 228 decisions, 30 requirements, 27 features, 27 acceptance criteria and reference/dependency checks; `git diff --check` passed. The only working-tree changes from this review are documentation, registry evidence links and the preserved measurement JSON; no Engine source file changed.

## Findings

- F-OBS-01: revision difference is explained by commit history and identical tracked source; dirty binary is a release identity blocker until clean rebuild/verification.
- F-OBS-02: database size difference is informational; no efficiency claim.
- F-OBS-03: historical project agent prompts still say proposed; prepare a dynamic-state operational correction outside the permanent project. See `../release/project-instructions-correction.md`.
- F-OBS-04: one broad endpoint search hit its 20-result bound; exact diagnostic search did not. Query usability follow-up, not a demonstrated correctness defect.
- F-OBS-05: new-project example, simpler repository onboarding, rollback walkthrough and separately distributed agent skill are follow-ups; existing owner-maintained project guide passed functional review.

The remaining gate conditions and release plan are in `../release/final-review.md`.

On 2026-12-13 the owner approved the Local V1 pilot workload and numeric criteria in `../release/approved-local-v1-gate.md`. No clean-candidate benchmark or formal Gate F decision is claimed yet. The stale instruction correction was executed in an isolated project copy and returned current mapping, accepted status and eight resolved operations; the permanent project instructions were not edited.

The 2026-12-14 owner decision accepted the clean b5e6aca benchmark and resolved the formal-approval condition described in the earlier findings. This historical record is preserved; final release artifact evidence is separate.
