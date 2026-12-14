# Lattice

**Software System Intelligence Engine** — Connect. Understand. Engineer.

Phases 00–10 and Human Acceptance Gates A–E passed at their defined milestone scopes; Gate E was owner-reported on 2026-12-11 (16/16 tests). The `dlp` pilot has one owner-accepted `sit2` configuration binding. Formal Gate F passed on 2026-12-14; the owner approved the local V1 pilot release after the clean three-repository benchmark passed. Broader feature scopes stay partial where recorded. `lattice` is the canonical command; `scripts/install.sh --alias` can add `lat` when that name is free.

## Build and try Lattice

Requires Go 1.27.4 or a compatible version, CGO and a C compiler for the SQLite driver. From this repository:

```sh
mkdir -p bin
go build -o bin/lattice ./cmd/lattice
bin/lattice help
bin/lattice --json project add /path/to/project/lattice.project.yaml
bin/lattice --json project use <project-id>
bin/lattice --json project status
bin/lattice --json storage init
bin/lattice --json storage info
bin/lattice --json doctor
```

Build with `go build -tags sqlite_fts5 -o bin/lattice ./cmd/lattice` to enable indexed FTS5 observation search; the ordinary build reports an explicit fallback.

For a local V1 source install, run `scripts/install.sh --prefix "$HOME/.local/bin" --version v1.0.0 --alias`. The script builds before replacing files, refuses to overwrite an existing `lattice` unless `--force` is passed, and leaves an unrelated `lat` command untouched. Run `lattice --json version` to inspect the binary's version, source revision, analyzer and schema compatibility before using a project. The local V1 release is not a remote publication or production deployment.

`project add` registers a manifest in `~/.config/lattice/config.yaml`. Use `LATTICE_CONFIG=/absolute/path/config.yaml` for an isolated local registry. To inspect a repository's desired revision, first register its existing checkout with `repository set-path <repository-id> <absolute-git-root>`. This never fetches or changes the checkout. `storage init` creates `<project-root>/.state/knowledge.db`; project repositories should ignore `.state/`.

For the Local V1 release, follow the [Gate F guide](docs/testing/gate-f-human.md) and [developer onboarding](docs/onboarding/developer.md). The [Gate E](docs/testing/gate-e-human.md), [Gate D](docs/testing/gate-d-human.md), [Gate A](docs/testing/phase01-human.md), [Gate B](docs/testing/phase02-human.md) and [Gate C](docs/testing/gate-c-human.md) guides remain available as historical regression references.

## Design and status

- [Technical specification](docs/technical-specification.md) and [public contracts](contracts/v1/README.md)
- [Decision registry](docs/decisions/registry.yaml), [requirements](docs/requirements/registry.yaml), [feature status](docs/features/registry.yaml), and [acceptance criteria](docs/acceptance/registry.yaml)
- [Roadmap](docs/roadmap.md), [manual](docs/manual.md), and [known gaps](docs/open-questions.md)
- [Phase 01 automated evidence](docs/verification/phase01.md), [Phase 02](docs/verification/phase02.md), [Phase 03](docs/verification/phase03.md), [Phase 04](docs/verification/phase04.md), [Phase 05](docs/verification/phase05.md), [Gate D acceptance](docs/verification/gate-d.md), and [Phase 09 synthetic evidence](docs/verification/phase09.md)
- [Gate E owner acceptance](docs/verification/gate-e.md), [Phase 11 candidate evidence](docs/verification/phase11.md), [formal Gate F approval](docs/verification/gate-f-approval.md), and [release readiness boundaries](docs/release/readiness.md)

The reusable Engine and each real project have independent repositories. Legacy `nexus-engine` remains reference material only. No project data, credentials, source bodies or generated knowledge database belong in the Engine repository.

## Re-run checks

```sh
go test -count=1 ./...
go vet ./...
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements-spec.txt
.venv/bin/python scripts/validate_spec.py
.venv/bin/python scripts/acceptance_phase01.py
.venv/bin/python scripts/acceptance_phase02.py
.venv/bin/python scripts/acceptance_phase03.py
.venv/bin/python scripts/acceptance_phase04.py
.venv/bin/python scripts/acceptance_phase05.py
.venv/bin/python scripts/acceptance_phase06.py
.venv/bin/python scripts/acceptance_phase07.py
.venv/bin/python scripts/acceptance_phase08.py
.venv/bin/python scripts/acceptance_phase09.py
```

Structural specification validation, automated implementation tests, formal Gate F acceptance and local release artifact checks are distinct. Feature and AC status reflect this separation.
