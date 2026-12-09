#!/bin/sh
set -eu
if [ "$#" -ne 1 ]; then echo 'usage: init_gate_d_fixture.sh <empty-lab-directory>' >&2; exit 2; fi
lab=$1
base=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
"$base/scripts/init_phase02_fixture.sh" "$lab"
cat >> "$lab/project/lattice.project.yaml" <<'YAML'
extensions:
  - tools.yaml
  - agent.instructions.md
YAML
cat > "$lab/project/input.schema.json" <<'JSON'
{"type":"object","required":["operation","environment"]}
JSON
cat > "$lab/project/output.schema.json" <<'JSON'
{"type":"object","required":["schemaVersion","redacted","kind"]}
JSON
cat > "$lab/project/tools.yaml" <<'YAML'
schemaVersion: 1
tools:
  - schemaVersion: 2
    id: synthetic-health
    capability: runtime.health
    mode: engine-managed
    trust: read-only
    inputSchema: input.schema.json
    outputSchema: output.schema.json
    prerequisites: []
    timeoutMs: 2000
    maxOutputBytes: 4096
  - schemaVersion: 2
    id: agent-query
    capability: agent.query
    mode: agent-managed
    trust: read-only
    inputSchema: input.schema.json
    outputSchema: output.schema.json
    prerequisites: []
    timeoutMs: 2000
    maxOutputBytes: 4096
  - schemaVersion: 2
    id: external-change
    capability: runtime.change
    mode: engine-managed
    trust: external-write
    inputSchema: input.schema.json
    outputSchema: output.schema.json
    prerequisites: []
    timeoutMs: 2000
    maxOutputBytes: 4096
  - schemaVersion: 2
    id: missing-provider
    capability: runtime.missing
    mode: engine-managed
    trust: read-only
    inputSchema: input.schema.json
    outputSchema: output.schema.json
    prerequisites:
      - env:LATTICE_TEST_PROVIDER
    timeoutMs: 2000
    maxOutputBytes: 4096
YAML
cat > "$lab/project/agent.instructions.md" <<'MD'
# Synthetic project instructions

Use only synthetic source and the read-only mock adapter. Cite observation IDs and source SHAs. Do not treat a candidate edge or a tool observation as an extracted source fact.
MD
cat > "$lab/tool-request.json" <<'JSON'
{"operation":"health","environment":"synthetic"}
JSON
printf 'GATE_D_LAB_DIR=%s\n' "$lab"
