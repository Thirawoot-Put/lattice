# Lattice user manual

## Available in Phases 01–02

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

`--project /absolute/path/lattice.project.yaml` overrides the active project for one command; it does not alter the active registry. Registration and selection change machine-local configuration. `storage init` creates a local derived SQLite database in `<project-root>/.state/knowledge.db` and enables WAL. `ingest run` reads exact local Git commits, extracts supported Go HTTP evidence, and atomically activates a view. `repository set-path` checks that the path is an existing Git root; status resolves the desired ref to an exact local SHA without fetch, pull, checkout or reset. A dirty working tree is left untouched.

`project status` reports desired revision separately from the active analyzed revision. Before ingestion, `activeRevision` and `knowledgeViewId` are null. After ingestion, status reports active and desired revisions separately. `doctor` reports the Go HTTP analyzer as available and runtime adapters as unknown; an overall `partial` result is expected.

If no project is selected, project-scoped commands return `PROJECT_NOT_SELECTED`; `doctor` can still return a blocked diagnostic. Missing storage returns `STORAGE_NOT_INITIALIZED`; a newer SQLite schema fails with `STORAGE_SCHEMA_UNSUPPORTED`. A malformed or escaping manifest returns `INVALID_MANIFEST`. See the [human testing guide](testing/phase01-human.md) for exact commands and expected results.

## Phase 02 source and evidence workflow

```sh
lattice --json ingest run
lattice --json evidence list
lattice --json mapping validate /path/to/project/mappings/http.yaml
lattice --json evidence submit /path/to/project/mappings/http.yaml
lattice --json query forward <outbound-observation-id> --max-depth 1
lattice --json query reverse <route-observation-id> --max-nodes 100
lattice --json query search /accounts --limit 20
lattice --json source show <observation-id>
```

The human edits a YAML file listed in `lattice.project.yaml` and sets `status: accepted` before submission. An accepted mapping names the outbound observation, target service, environment and evidence. `mapping validate` checks syntax, project scope and target availability without activating a new view. `evidence submit` validates the listed file, re-resolves endpoints and atomically switches to a new view while reusing unchanged repository snapshots; it does not edit the mapping file or source checkout. An invalid mapping leaves the old view active. `source show` reads the exact pinned Git blob, not the working tree. Query responses carry the view ID, partial coverage, unknowns and truncation. See [Gate B testing](testing/phase02-human.md) for exact reproducible commands.

## Planned for later phases

Full Go symbol/call knowledge, FTS5 source-text search, broader graph traversal, batch evidence preview, technology adapters, runtime inquiry and workflows remain planned or partial. The Phase 02 syntax recognizer covers a narrow Chi-style route and Resty-style call pattern; this does not imply complete framework support.
