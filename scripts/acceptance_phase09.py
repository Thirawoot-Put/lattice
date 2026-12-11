#!/usr/bin/env python3
"""Synthetic regulatory report integration and contract checks."""

import json
import os
from pathlib import Path
import subprocess
import tempfile

from jsonschema import Draft202012Validator
from referencing import Registry, Resource

ROOT = Path(__file__).resolve().parents[1]


def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase09-") as directory:
        lab = Path(directory)
        binary = lab / "lattice"
        subprocess.run(["go", "build", "-o", str(binary), "./cmd/lattice"], cwd=ROOT, check=True)
        subprocess.run([str(ROOT / "scripts/init_phase09_fixture.sh"), directory], check=True, capture_output=True)
        env = {**os.environ, "LATTICE_CONFIG": str(lab / "config.yaml")}
        envelope = Draft202012Validator(json.loads((ROOT / "contracts/v1/response.schema.json").read_text()))
        registry = Registry()
        for name in ("observation", "resolution", "curated-claim"):
            document = json.loads((ROOT / f"contracts/v1/{name}.schema.json").read_text())
            registry = registry.with_resource(document["$id"], Resource.from_contents(document))
        report = Draft202012Validator(json.loads((ROOT / "contracts/v1/report-result.schema.json").read_text()), registry=registry)
        evidence = Draft202012Validator(json.loads((ROOT / "contracts/v1/evidence-request.schema.json").read_text()))
        calls = 0

        def call(*args, error=None):
            nonlocal calls
            p = subprocess.run([str(binary), "--json", *map(str, args)], env=env, text=True, capture_output=True)
            calls += 1
            result = json.loads(p.stdout)
            envelope.validate(result)
            assert (p.returncode == 0) == (error is None), (args, result, p.stderr)
            if error:
                assert result["error"]["code"] == error, (args, result)
            return result

        manifest = lab / "project/lattice.project.yaml"
        call("project", "add", manifest)
        call("project", "use", "synthetic-reports")
        for repo in ("monthly-report", "glue-report"):
            call("repository", "set-path", repo, lab / "source" / repo)
        first = call("ingest", "run")["data"]
        assert sorted(first["analyzedRepositories"]) == ["glue-report", "monthly-report"]
        assert first["reusedRepositories"] == []
        listed = call("report", "list")
        report.validate(listed["data"])
        assert {x["attributes"]["reportId"] for x in listed["data"]["reports"]} == {"monthly", "glue-job-quarterly"}
        monthly = call("report", "trace", "monthly")
        report.validate(monthly["data"])
        fields = {x["field"]["attributes"]["field"]: x for x in monthly["data"]["fields"]}
        assert fields["account_ref"]["resolution"]["status"] == "resolved"
        assert fields["reported_balance"]["field"]["attributes"]["transformation"] == "cast:decimal"
        assert fields["unsupported_value"]["resolution"]["status"] == "unresolved"
        assert fields["account_ref"]["source"]["attributes"]["column"] == "account_id"
        assert fields["reported_balance"]["field"]["provenance"][0]["line"] == 2
        assert fields["unsupported_value"]["field"]["provenance"][0]["line"] == 3
        assert monthly["data"]["curatedClaims"] == []
        monthly_sha = next(x["sourceRevision"] for x in first["repositorySnapshots"] if x["repositoryId"] == "monthly-report")
        claim_path = lab / "project/curated/monthly.yaml"
        claim_path.parent.mkdir()
        claim_path.write_text(f"schemaVersion: 1\nid: monthly-rule\nprojectId: synthetic-reports\nowner: synthetic-reviewer\nstatement: Balance is reviewed monthly.\nsourceRefs:\n  - repositoryId: monthly-report\n    sourceRevision: {monthly_sha}\n    logicalId: {fields['account_ref']['field']['logicalId']}\n")
        manifest.write_text(manifest.read_text() + "curatedKnowledge:\n  - curated/monthly.yaml\n")
        curated_ingest = call("ingest", "run")["data"]
        assert sorted(curated_ingest["reusedRepositories"]) == ["glue-report", "monthly-report"]
        current_report = call("report", "trace", "monthly")["data"]
        report.validate(current_report)
        claim_current = current_report["curatedClaims"]
        assert len(claim_current) == 1 and claim_current[0]["freshness"] == "current"
        claim_path.write_text(claim_path.read_text().replace("reviewed monthly", "reviewed quarterly"))
        stale_report = call("report", "trace", "monthly")["data"]
        report.validate(stale_report)
        claim_stale = stale_report["curatedClaims"]
        assert claim_stale[0]["freshness"] == "stale"
        assert fields["account_ref"]["field"]["sourceRevision"] == first["repositorySnapshots"][1]["sourceRevision"] or fields["account_ref"]["field"]["sourceRevision"] == first["repositorySnapshots"][0]["sourceRevision"]
        report_field_id = fields["account_ref"]["field"]["id"]
        forward = call("query", "forward", report_field_id)
        assert forward["data"]["edges"][0]["targetId"] == fields["account_ref"]["source"]["id"]
        assert call("source", "show", report_field_id)["data"]["sourceLine"].strip().startswith("SELECT")
        glue = call("report", "trace", "glue-report/glue-job-quarterly")
        report.validate(glue["data"])
        assert len(glue["data"]["fields"]) == 2
        assert any(x["attributes"]["sqlKnown"] is False for x in glue["data"]["queries"] if x["entityType"] == "report-query")
        assert glue["data"]["metadata"][0]["attributes"]["jobName"] == "quarterly-synthetic-regulatory"
        impact = call("report", "impact", "finance.accounts")
        report.validate(impact["data"])
        assert {x["field"]["attributes"]["reportId"] for x in impact["data"]["candidateFields"]} == {"monthly", "glue-job-quarterly"}
        assert impact["data"]["reasoned"]["status"] == "not_assessed"
        column_impact = call("report", "impact", "finance.accounts", "--column", "balance")
        assert {x["field"]["attributes"]["field"] for x in column_impact["data"]["candidateFields"]} == {"reported_balance", "closing_balance"}
        assert any(fields["unsupported_value"]["field"]["id"] in unknown and "cannot be excluded" in unknown for unknown in column_impact["unknowns"])
        limited = call("report", "impact", "finance.accounts", "--limit", "1")
        assert limited["truncated"] and "limit reached" in limited["unknowns"]
        requests = call("evidence", "list")["data"]["requests"]
        assert len(requests) == 1
        evidence.validate(requests[0])
        assert requests[0]["subjectId"] == fields["unsupported_value"]["field"]["id"]
        call("report", "trace", "absent", error="REPORT_NOT_FOUND")
        call("report", "impact", "finance.accounts", "--limit", "0", error="INVALID_ARGUMENT")
        again = call("ingest", "run")["data"]
        assert again["analyzedRepositories"] == [] and sorted(again["reusedRepositories"]) == ["glue-report", "monthly-report"]
        assert again["repositorySnapshots"] == first["repositorySnapshots"]
        sql_file = lab / "source/monthly-report/reports/monthly.sql"
        sql_file.write_text(sql_file.read_text().replace("balance * 2 AS unsupported_value", "balance AS supported_value"))
        subprocess.run(["git", "-C", str(sql_file.parent.parent), "add", "."], check=True)
        subprocess.run(["git", "-C", str(sql_file.parent.parent), "commit", "-qm", "Resolve synthetic expression"], check=True)
        changed = call("ingest", "run")["data"]
        assert changed["analyzedRepositories"] == ["monthly-report"] and changed["reusedRepositories"] == ["glue-report"]
        updated = call("report", "trace", "monthly")["data"]
        assert all(x["resolution"]["status"] == "resolved" for x in updated["fields"])
        assert updated["curatedClaims"][0]["freshness"] == "stale"
        assert len(call("evidence", "list")["data"]["requests"]) == 0
        print(f"PASS Phase 09 report slice: {calls} contract-validated CLI invocations; pinned SQL/Python/Glue, partial lineage, shared impact, evidence requests, reuse and revision change")


if __name__ == "__main__":
    main()
