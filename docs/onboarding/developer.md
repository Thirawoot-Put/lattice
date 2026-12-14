# Developer self-service: install, register and use Lattice

This workflow uses the installed `lattice` binary and a project package; routine project work does not require opening the Engine development workspace. A project owner supplies the manifest, reviewed mappings and instructions. Keep local checkout paths and generated `.state` outside shared authoritative files.

## 1. Install and identify the binary

For a source build, run `scripts/install.sh --prefix /absolute/bin --version v1.0.0` from the Engine checkout. Add `--alias` only if `lat` is desired; an unrelated `lat` is never overwritten. An existing `lattice` requires explicit `--force` to upgrade. The local V1 package contains `lattice`, `README.install.txt`, the compatible `skills/lattice-workflows/SKILL.md`, this guide and the manual; verify its `.sha256`, extract it and use `install -m 0755 lattice /absolute/bin/lattice`. This is a local host CGO/SQLite build; cross-platform distribution is not verified. In a developer shell:

```sh
export PATH="/absolute/bin:$PATH"
lattice --json version
```

Check `engineVersion`, `vcsRevision`, `vcsModified`, `analyzerVersion`, and supported manifest/storage/mapping schemas. A stale binary can reject a newer manifest; `version` works before selecting a project. `dev` or `vcsModified: true` means the binary is not a clean release artifact.

## 2. Register a project and local checkouts

For the accepted three-repository pilot, use the owner-maintained package. The following commands were exercised in isolated rehearsals; replace the config path only when setting up another machine:

```sh
PROJECT=/Users/AR697079/Documents/dlp/ktb/dlp-manifest-v2
export LATTICE_CONFIG="$PROJECT/config.local.yaml"
lattice --json project add "$PROJECT/lattice.project.yaml"
lattice --json project use dlp
lattice --json repository set-path orch-lending-disbursement /Users/AR697079/Documents/dlp/ktb/orches/orch-lending-disbursement
lattice --json repository set-path proc-lending-account /Users/AR697079/Documents/dlp/ktb/procs/proc-lending-account
lattice --json repository set-path consumer-account-statistic /Users/AR697079/Documents/dlp/ktb/procs/consumer-account-statistic
lattice --json project inspect
lattice --json project status
lattice --json doctor
```

If the project is already registered, `project add` is idempotent only for the same ID/path. `project inspect` shows the effective manifest, mapping, config, extension and checkout paths. Confirm project ID `dlp`, environment `sit2`, three desired refs `develop2` and the expected source SHAs before ingestion. `LATTICE_CONFIG` may point to a separate machine-local file; never copy credentials into the manifest.

To add one or many repositories to a different project, add each `repositories` entry to that project's `lattice.project.yaml` with a unique `id`, `source`, `desiredRef`, `language` and optional `services`, then run `repository set-path` for each new local Git root. There is no `repository add` CLI command in this version. To select another branch/ref, edit `desiredRef` in the manifest; to select another environment, edit `environment` and review mapping applicability. Run `project inspect` and `project status` after each edit, then `ingest run`. Ingestion resolves local Git refs to immutable commits and does not fetch, pull, checkout or reset source checkouts.

## 3. Ingest and inspect knowledge

```sh
lattice --json ingest run
lattice --json knowledge status
lattice --json evidence list
lattice --json query search 'sub-account-statistics-summary' --limit 20
```

Initial ingestion analyzes available repositories; unchanged subsequent ingestion reuses snapshots. `knowledge status` separates manifest, mapping, analyzer, source, semantic and runtime freshness. `query search` indexes extracted observations, not full source bodies. Use `query get <observation-id>`, `source show <observation-id>`, `query forward|reverse <id>` and `query impact <id>` for provenance and bounded structural relationships. A missing result under partial extraction is not proof that a dependency does not exist.

The `dlp` binding is already owner accepted. For a new authoritative mapping, add its path to `mappings` in the manifest, keep it `proposed` during review, then use `mapping validate <listed-absolute-file>` and `mapping preview <listed-absolute-file>`. After an authorized owner changes the file to `status: accepted`, run `evidence submit <listed-absolute-file>`. That creates a new view while reusing unchanged source snapshots. Do not submit archived `loan-pilot` v2 files as `dlp` mappings.

## 4. Agent and project tools

An external coding agent should run `version`, `project inspect` and `knowledge status` once per selected view, read manifest-listed project instructions, then use bounded `query search`, `query get`, `source show` and `workflow context qa|debug|impact|plan <id>` as needed. Carry the project/view ID and source pins into every handoff. The [generic workflow skill](../../skills/lattice-workflows/SKILL.md) explains evidence and uncertainty. `tool list` and `tool inspect <id>` show which project-owned tools are actually available. An approved engine-managed read-only tool requires a manifest-listed descriptor plus `LATTICE_TOOL_<ID>_BIN` and `LATTICE_TOOL_<ID>_ALLOW=1`; use `tool invoke <id> <json-input-file>` only under its declared permissions. An unavailable adapter is not a runtime observation.

## 5. Upgrade and recover

Before replacing a binary, record `version`, `project inspect`, `knowledge status`, source SHAs and a backup of the project package and `.state`. Install the new binary with explicit `--force`, run `version` and `doctor`, and compare supported schemas. If `analyzerFreshness: stale`, run `ingest run` deliberately; the new view may have new observation IDs. Keep the prior accepted view and measurements for audit until the upgrade is reviewed. `storage recover` removes only inactive staging views; it does not replace a project backup. A malformed registered manifest returns `INVALID_MANIFEST`; an unregistered selection returns `PROJECT_NOT_FOUND`; an unavailable source ref returns `SOURCE_REVISION_UNAVAILABLE`. Restore authoritative YAML from version control or backup before rebuilding derived state. Do not delete the project root as a reset method.

The owner-accepted Gate E view was not upgraded by Phase 11 development. [Gate F testing](../testing/gate-f-human.md) rehearses the candidate in a separate temporary project first.
