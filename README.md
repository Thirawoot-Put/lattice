# Lattice

**Software System Intelligence Engine** — Connect. Understand. Engineer.

Phase 00 and Human Acceptance Gate A passed. Phase 01 provides project selection, Git pin inspection, SQLite and diagnostics. Phase 02 and Human Acceptance Gate B passed. Phases 03–05 add Go declarations and direct calls; static SQL, Redis, Kafka and gateway observations; separate freshness, incremental source reuse and scoped recovery. Human Acceptance Gate C remains open. General graph search and runtime adapters remain later milestones. The canonical command is `lattice`; the optional `lat` installation alias is a later release task.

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

`project add` registers a manifest in `~/.config/lattice/config.yaml`. Use `LATTICE_CONFIG=/absolute/path/config.yaml` for an isolated local registry. To inspect a repository's desired revision, first register its existing checkout with `repository set-path <repository-id> <absolute-git-root>`. This never fetches or changes the checkout. `storage init` creates `<project-root>/.state/knowledge.db`; project repositories should ignore `.state/`.

For a disposable end-to-end setup and expected output, follow the [Gate A human testing guide](docs/testing/phase01-human.md). For the new capabilities, follow the [Gate C guide](docs/testing/gate-c-human.md); it creates disposable Git repositories from the synthetic source fixtures. The [Gate B guide](docs/testing/phase02-human.md) remains available for regression testing.

## Design and status

- [Technical specification](docs/technical-specification.md) and [public contracts](contracts/v1/README.md)
- [Decision registry](docs/decisions/registry.yaml), [requirements](docs/requirements/registry.yaml), [feature status](docs/features/registry.yaml), and [acceptance criteria](docs/acceptance/registry.yaml)
- [Roadmap](docs/roadmap.md), [manual](docs/manual.md), and [known gaps](docs/open-questions.md)
- [Phase 01 automated evidence](docs/verification/phase01.md) and [Phase 02 automated evidence](docs/verification/phase02.md), [Phase 03](docs/verification/phase03.md), [Phase 04](docs/verification/phase04.md) and [Phase 05](docs/verification/phase05.md)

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
```

Structural specification validation, automated implementation tests, and Human Acceptance Gate C are distinct. Feature and AC status reflect this separation.
