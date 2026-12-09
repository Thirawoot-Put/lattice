# Human Acceptance Gate D — automated candidate

As of 2026-12-09, Phases 06–08 satisfy their roadmap milestone exit checks with synthetic/local evidence. Gate D human acceptance remains open. Broader feature scopes remain `in_progress` or `planned` as recorded in the registries.

## Source fingerprint

SHA-256 over sorted relative paths and bytes of all `.go` files plus `go.mod` and `go.sum`, with NUL separators after each path and body:

`77747ecb22fea48f65dbe432fa76b007efb77eefab35608ce2e97c4cc6721608`

The repository HEAD before this work was `7ce879a39cbc9b14a4f409c0aca6adc5d96bf62f`. The fingerprint describes uncommitted files, not a new Git revision.

## Automated verification

- `GOWORK=off go test -count=1 ./...` passed.
- `GOWORK=off go test -tags sqlite_fts5 -count=1 ./...` passed.
- `GOWORK=off go vet ./...` passed.
- `python3 scripts/validate_spec.py` passed: 29 versioned schemas, 228 decisions, 30 requirements, 27 features, 27 acceptance criteria, positive/negative contract fixtures, cross-references and roadmap dependency DAG.
- Phase 01–08 acceptance scripts passed respectively 15, 32, 12, 19, 27, 45, 14 and 15 contract-validated CLI invocations.
- The six shell blocks of `docs/testing/gate-d-human.md` were executed together in a disposable fixture using the staged binary: 47 JSON CLI responses, the six expected typed errors (`INVALID_MAPPING`, two `TOOL_PERMISSION_DENIED`, `AGENT_MANAGED_TOOL`, `APPROVAL_REQUIRED`, `TOOL_UNAVAILABLE`) and a passing view-continuity assertion. The guide uses an explicit synthetic adapter only.

## Scope and limitations

Phase 06 adds tagged FTS5 observation search, multi-hop bounded traversal, versioned logical HTTP mappings, single and batch preview/submission with conflict rejection, curated YAML claims and structural impact output. Phase 07 adds effective path inspection, project tool discovery, explicit local read-only invocation, permission/prerequisite/timeout/output boundaries and a synthetic runtime mock. Phase 08 adds agent-independent context packets, project instruction paths, hypothesis evidence validation, worktree visibility and a generic skill. Reasoned impact, root cause and plans remain explicitly unassessed or unverified by the Engine.

FTS5 does not index full source bodies and needs a tagged build. The real synthetic graph has one resolved hop; multi-hop/cycle logic has unit coverage. Persisted evidence-request history, full project JSON Schema evaluation, real runtime providers, external write approval, curated Markdown, qualified type-aware Go resolution, physical Kafka/Redis/PostgreSQL binding, explicit Git fetch/sync and snapshot retention policy remain incomplete. These are tracked under the broader feature/acceptance scopes and known limitations; this candidate does not claim them verified.
