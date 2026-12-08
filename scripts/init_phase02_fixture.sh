#!/bin/sh
set -eu
if [ "$#" -ne 1 ]; then echo 'usage: init_phase02_fixture.sh <empty-lab-directory>' >&2; exit 2; fi
lab=$1
if [ -e "$lab/project/lattice.project.yaml" ]; then echo 'fixture already exists' >&2; exit 2; fi
mkdir -p "$lab/source/account-api" "$lab/source/report-worker" "$lab/project/mappings"
base=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
for repo in account-api report-worker; do
 cp "$base/examples/synthetic-platform/source/$repo/"*.go "$lab/source/$repo/"
 if [ -f "$base/examples/synthetic-platform/source/$repo/gateway.routes.yaml" ]; then cp "$base/examples/synthetic-platform/source/$repo/gateway.routes.yaml" "$lab/source/$repo/"; fi
 git -C "$lab/source/$repo" init -q
 git -C "$lab/source/$repo" config user.email fixture@example.invalid
 git -C "$lab/source/$repo" config user.name Fixture
 git -C "$lab/source/$repo" add .
 git -C "$lab/source/$repo" commit -qm 'Phase 02 synthetic source'
done
cat > "$lab/project/lattice.project.yaml" <<'YAML'
schemaVersion: 1
projectId: synthetic-platform
name: Synthetic Platform
repositories:
  - id: account-api
    source: https://example.invalid/account-api.git
    desiredRef: HEAD
    language: go
    services: [account-service]
  - id: report-worker
    source: https://example.invalid/report-worker.git
    desiredRef: HEAD
    language: go
    services: [report-worker]
mappings:
  - mappings/http.yaml
YAML
cat > "$lab/project/mappings/http.yaml" <<'YAML'
schemaVersion: 1
id: map-account-api
projectId: synthetic-platform
environment: synthetic
observationId: obs-pending
targetId: account-service
status: proposed
evidence:
  - synthetic:human-review
YAML
printf 'LAB_DIR=%s\n' "$lab"
