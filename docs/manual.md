# Lattice user manual

## Available in Phase 01

Build the canonical `lattice` binary as shown in the repository README. `lat` is an optional future installer alias and is not installed by this source tree. Use `--json` for one structured response on stdout. Errors use stable codes and a nonzero exit status.

A project repository contains `lattice.project.yaml`, mappings and curated knowledge. Shared paths are relative to the manifest and cannot escape its directory. Local checkout paths live in `~/.config/lattice/config.yaml` (or `LATTICE_CONFIG`), separately from shared project files. The manifest and local configuration reject unknown or duplicate YAML keys.

```sh
lattice --json project add /path/to/project/lattice.project.yaml
lattice --json project use project-id
lattice --json repository set-path repository-id /absolute/git/root
lattice --json project status
lattice --json storage init
lattice --json storage info
lattice --json doctor
```

`--project /absolute/path/lattice.project.yaml` overrides the active project for one command; it does not alter the active registry. Registration and selection change machine-local configuration. `storage init` creates a local derived SQLite database in `<project-root>/.state/knowledge.db` and enables WAL. It does not ingest source or activate a knowledge view. `repository set-path` checks that the path is an existing Git root; status resolves the desired ref to an exact local SHA without fetch, pull, checkout or reset. A dirty working tree is left untouched.

`project status` reports desired revision separately from the active analyzed revision. Before ingestion, `activeRevision` and `knowledgeViewId` are null. `doctor` reports missing checkouts, source refs, storage, and the still-unimplemented analyzer/runtime adapters. An overall `partial` result after storage initialization is expected until later phases activate a view.

If no project is selected, project-scoped commands return `PROJECT_NOT_SELECTED`; `doctor` can still return a blocked diagnostic. Missing storage returns `STORAGE_NOT_INITIALIZED`; a newer SQLite schema fails with `STORAGE_SCHEMA_UNSUPPORTED`. A malformed or escaping manifest returns `INVALID_MANIFEST`. See the [human testing guide](testing/phase01-human.md) for exact commands and expected results.

## Planned for later phases

```sh
lattice sync --all --json
lattice search 'account balance' --json
lattice query flow --service account-api --json
lattice query impact --table accounts --json
lattice evidence list --pending --json
lattice evidence provide EVR-001 --file mapping.yaml
lattice tool list --capability logs.search --json
```

These commands are specification examples and do **not** work in the Phase 01 binary. Later workflows must preserve provenance, partial results, unresolved dependencies and read-only runtime inquiry defaults.
