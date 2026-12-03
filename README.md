# Lattice

**Software System Intelligence Engine** — Connect. Understand. Engineer.

Phase 00 specification and governance are the approved design baseline. Phase 01 provides a working Go CLI for project registration/selection, YAML manifest and local configuration validation, local Git revision inspection, one SQLite knowledge store per project, and diagnostics. Ingestion, graph queries and runtime adapters remain planned. The canonical command is `lattice`; the optional `lat` installation alias is a later release task.

## Build and try Phase 01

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

For a disposable end-to-end setup and expected output, follow the [Gate A human testing guide](docs/testing/phase01-human.md). The synthetic project in `examples/` is a contract fixture without working source repositories.

## Design and status

- [Technical specification](docs/technical-specification.md) and [public contracts](contracts/v1/README.md)
- [Decision registry](docs/decisions/registry.yaml), [requirements](docs/requirements/registry.yaml), [feature status](docs/features/registry.yaml), and [acceptance criteria](docs/acceptance/registry.yaml)
- [Roadmap](docs/roadmap.md), [manual](docs/manual.md), and [known gaps](docs/open-questions.md)
- [Phase 01 automated evidence](docs/verification/phase01.md)

The reusable Engine and each real project have independent repositories. Legacy `nexus-engine` remains reference material only. No project data, credentials, source bodies or generated knowledge database belong in the Engine repository.

## Re-run checks

```sh
go test -count=1 ./...
go vet ./...
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements-spec.txt
.venv/bin/python scripts/validate_spec.py
.venv/bin/python scripts/acceptance_phase01.py
```

Structural specification validation, automated implementation tests, and Human Acceptance Gate A are distinct. Feature and AC status reflect this separation.
