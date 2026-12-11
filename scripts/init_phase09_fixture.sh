#!/bin/sh
set -eu
if [ "$#" -ne 1 ]; then echo 'usage: init_phase09_fixture.sh <empty-lab-directory>' >&2; exit 2; fi
lab=$1
if [ -e "$lab/project/lattice.project.yaml" ]; then echo 'fixture already exists' >&2; exit 2; fi
mkdir -p "$lab/project" "$lab/source/monthly-report/reports" "$lab/source/glue-report/glue-job-quarterly/script" "$lab/source/glue-report/glue-job-quarterly/config"
cat > "$lab/project/lattice.project.yaml" <<'YAML'
schemaVersion: 1
projectId: synthetic-reports
name: Synthetic Regulatory Reports
repositories:
  - id: monthly-report
    source: synthetic:monthly-report
    desiredRef: HEAD
    language: sql
  - id: glue-report
    source: synthetic:glue-report
    desiredRef: HEAD
    language: python
YAML
cat > "$lab/source/monthly-report/reports/monthly.sql" <<'SQL'
SELECT account_id AS account_ref,
       CAST(balance AS DECIMAL) AS reported_balance,
       balance * 2 AS unsupported_value
FROM finance.accounts
SQL
cat > "$lab/source/glue-report/glue-job-quarterly/script/job.py" <<'PY'
from awsglue.context import GlueContext
query = """SELECT account_id AS account_ref, balance AS closing_balance
FROM finance.accounts"""
frame = spark.sql(query)
direct = spark.sql("SELECT account_id AS account_ref, balance AS closing_balance FROM finance.accounts")
source = read_postgresql_jdbc("finance.accounts")
PY
cat > "$lab/source/glue-report/glue-job-quarterly/config/job.json" <<'JSON'
{"jobConfig":{"name":"quarterly-synthetic-regulatory"}}
JSON
for repo in monthly-report glue-report; do
  git -C "$lab/source/$repo" init -q
  git -C "$lab/source/$repo" config user.name 'Lattice Fixture'
  git -C "$lab/source/$repo" config user.email 'fixture@lattice.local'
  git -C "$lab/source/$repo" add .
  git -C "$lab/source/$repo" commit -qm 'Synthetic report source'
done
printf 'PHASE09_LAB_DIR=%s\n' "$lab"
