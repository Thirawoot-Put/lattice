# Human Acceptance Gate A — Phase 01

This guide tests the working foundation in disposable local directories. It does not need a real company project, credentials or a running database server. Run from `/Users/AR697079/Documents/_p/lattice` with Go, Git, CGO and a C compiler available. The commands create a binary in ignored `bin/` and test data under a temporary directory.

## 1. Build and prepare source

```sh
cd /Users/AR697079/Documents/_p/lattice
mkdir -p bin
go build -o bin/lattice ./cmd/lattice
LAB_DIR=$(mktemp -d)
mkdir -p "$LAB_DIR/source" "$LAB_DIR/project"
git -C "$LAB_DIR/source" init -q
git -C "$LAB_DIR/source" config user.email fixture@example.invalid
git -C "$LAB_DIR/source" config user.name Fixture
printf 'package fixture\n' > "$LAB_DIR/source/main.go"
git -C "$LAB_DIR/source" add main.go
git -C "$LAB_DIR/source" commit -qm fixture
cat > "$LAB_DIR/project/lattice.project.yaml" <<'YAML'
schemaVersion: 1
projectId: gate-a
name: Gate A Fixture
repositories:
  - id: api
    source: https://example.invalid/api.git
    desiredRef: HEAD
YAML
export LATTICE_CONFIG="$LAB_DIR/config.yaml"
```

Expected: `go build` and the Git commit succeed. `LATTICE_CONFIG` keeps this test separate from your normal project registry.

## 2. Exercise project selection and Git safety

```sh
bin/lattice --json project status
bin/lattice --json doctor
bin/lattice --json project add "$LAB_DIR/project/lattice.project.yaml"
bin/lattice --json project use gate-a
bin/lattice --json repository set-path api "$LAB_DIR/source"
printf '// local change\n' >> "$LAB_DIR/source/main.go"
git -C "$LAB_DIR/source" status --short
bin/lattice --json project status
git -C "$LAB_DIR/source" status --short
```

Expected: the first `project status` exits nonzero with `PROJECT_NOT_SELECTED`; `doctor` returns a blocked diagnostic. After registration, `project status` reports project `gate-a`, a 40-character `desiredRevision`, null `activeRevision` and null `knowledgeViewId`. Both Git status outputs show the same local modification. Lattice does not fetch, checkout, reset or overwrite it.

## 3. Exercise SQLite and diagnostics

```sh
bin/lattice --json storage info
bin/lattice --json storage init
bin/lattice --json storage init
bin/lattice --json doctor
```

Expected: the first `storage info` exits nonzero with `STORAGE_NOT_INITIALIZED`. After initialization, `storage info` reports `schemaVersion: 1`, `walMode: true`, a path under `$LAB_DIR/project/.state/`, null `knowledgeViewId` and `recoveryState: clean`. `doctor` reports project/Git/storage checks and overall `partial`: ingestion, analyzers and runtime adapters are later-phase work.

## 4. Negative manifest check

```sh
cat > "$LAB_DIR/bad.yaml" <<'YAML'
schemaVersion: 1
projectId: first
projectId: second
name: Bad Fixture
repositories:
  - id: api
    source: https://example.invalid/api.git
    desiredRef: HEAD
YAML
bin/lattice --json project add "$LAB_DIR/bad.yaml"
```

Expected: nonzero exit, `ok: false`, `error.code: INVALID_MANIFEST`; the existing `gate-a` registration remains usable.

## Gate A decision

Please confirm whether these observed results are acceptable for the Phase 01 foundation. Report any command that differs, along with its JSON output and `go version`. Phase 02 then adds disposable source fixtures, Go analysis, SQLite observations, resolution and a consistent query view. The current foundation makes no claim that those capabilities work yet.
