#!/usr/bin/env python3
"""Phase 06 indexed search, bounded query and mapping preview acceptance slice."""

import json
import os
from pathlib import Path
import subprocess
import tempfile

from jsonschema import Draft202012Validator, FormatChecker

ROOT = Path(__file__).resolve().parents[1]


def validate(value, name):
    schema = json.loads((ROOT / "contracts/v1" / f"{name}.schema.json").read_text())
    Draft202012Validator(schema, format_checker=FormatChecker()).validate(value)


def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase06-") as directory:
        lab = Path(directory)
        binary = lab / "lattice"
        subprocess.run(["go", "build", "-tags", "sqlite_fts5", "-o", str(binary), "./cmd/lattice"], cwd=ROOT, check=True)
        subprocess.run([str(ROOT / "scripts/init_phase02_fixture.sh"), directory], check=True, capture_output=True)
        env = {**os.environ, "LATTICE_CONFIG": str(lab / "config.yaml")}
        calls = 0

        def call(*args, error=None):
            nonlocal calls
            process = subprocess.run([str(binary), "--json", *map(str, args)], env=env, text=True, capture_output=True)
            calls += 1
            result = json.loads(process.stdout)
            validate(result, "response")
            assert (process.returncode == 0) == (error is None), (args, result, process.stderr)
            if error:
                assert result["error"]["code"] == error, (args, result)
            return result

        manifest = lab / "project/lattice.project.yaml"
        mapping = lab / "project/mappings/http.yaml"
        call("project", "add", manifest)
        call("project", "use", "synthetic-platform")
        for repo in ("account-api", "report-worker"):
            call("repository", "set-path", repo, lab / "source" / repo)
        initial = call("ingest", "run")
        query = call("query", "search", "go-function")
        validate(query["data"], "query-result")
        assert query["data"]["items"] and query["unknowns"][0].startswith("FTS5 indexes")
        limited = call("query", "search", "go-function", "--limit", "1")
        assert len(limited["data"]["items"]) == 1 and limited["truncated"] and "limit reached" in limited["unknowns"]
        request = call("evidence", "list")["data"]["requests"][0]
        outbound = request["subjectId"]
        body = mapping.read_text()
        assert body.count("obs-pending") == 1
        mapping.write_text(body.replace("obs-pending", outbound))
        proposed = call("mapping", "preview", mapping)
        assert proposed["knowledgeViewId"] == initial["knowledgeViewId"]
        assert proposed["data"]["current"]["status"] == "unresolved"
        assert proposed["data"]["projected"]["status"] == "resolved"
        assert proposed["data"]["wouldChange"] and proposed["data"]["requiresAcceptedSubmission"]
        assert call("knowledge", "status")["data"]["mappingFreshness"] == "stale"
        call("evidence", "submit", mapping, error="INVALID_MAPPING")
        assert call("storage", "info")["knowledgeViewId"] == initial["knowledgeViewId"]
        mapping.write_text(mapping.read_text().replace("status: proposed", "status: accepted"))
        accepted = call("mapping", "preview", mapping)
        assert accepted["data"]["projected"]["status"] == "resolved" and not accepted["data"]["requiresAcceptedSubmission"]
        submitted = call("evidence", "submit", mapping)
        assert submitted["data"]["analyzedRepositories"] == []
        assert sorted(submitted["data"]["reusedRepositories"]) == ["account-api", "report-worker"]
        assert call("knowledge", "status")["data"]["mappingFreshness"] == "current"
        route = accepted["data"]["projected"]["targetId"]
        forward = call("query", "forward", outbound, "--max-depth", "2")
        assert [o["id"] for o in forward["data"]["nodes"]] == [outbound, route]
        assert len(forward["data"]["edges"]) == 1
        bounded = call("query", "forward", outbound, "--max-depth", "0")
        assert bounded["truncated"] and "maxDepth reached" in bounded["unknowns"]
        reverse = call("query", "reverse", route, "--max-depth", "2")
        assert reverse["data"]["nodes"][0]["id"] == route
        assert outbound in [o["id"] for o in reverse["data"]["nodes"]]
        impact = call("query", "impact", route, "--max-depth", "2")
        Draft202012Validator(json.loads((ROOT / "contracts/v2/impact-result.schema.json").read_text())).validate(impact["data"])
        assert outbound in [o["id"] for o in impact["data"]["structural"]["nodes"]]
        assert impact["data"]["reasoned"] == {"status": "not_assessed", "effects": []}
        assert impact["coverage"] == "partial" and impact["unknowns"]
        duplicate = lab / "project/mappings/http-duplicate.yaml"
        duplicate.write_text(mapping.read_text().replace("id: map-account-api", "id: map-account-api-second").replace("targetId: account-service", "targetId: missing-service").replace("status: accepted", "status: proposed"))
        manifest_body = manifest.read_text()
        assert manifest_body.count("  - mappings/http.yaml\n") == 1
        manifest.write_text(manifest_body.replace("  - mappings/http.yaml\n", "  - mappings/http.yaml\n  - mappings/http-duplicate.yaml\n"))
        preview = call("evidence", "preview")["data"]
        Draft202012Validator(json.loads((ROOT / "contracts/v2/evidence-preview.schema.json").read_text())).validate(preview)
        assert preview["invalid"][0]["mappingId"] == "map-account-api-second"
        duplicate.write_text(duplicate.read_text().replace("targetId: missing-service", "targetId: account-service").replace("status: proposed", "status: accepted"))
        conflict = call("evidence", "preview")["data"]
        assert conflict["conflicts"] and conflict["conflicts"][0]["status"] == "conflict"
        before_conflict = call("storage", "info")["knowledgeViewId"]
        call("evidence", "submit-batch", error="MAPPING_CONFLICT")
        call("evidence", "submit", mapping, error="MAPPING_CONFLICT")
        assert call("storage", "info")["knowledgeViewId"] == before_conflict
        manifest.write_text(manifest_body)
        batch = call("evidence", "submit-batch")
        assert batch["data"]["analyzedRepositories"] == [] and len(batch["data"]["reusedRepositories"]) == 2
        subject = call("query", "get", outbound)["data"]["item"]
        logical = subject["logicalId"]
        mapping.write_text(
            "schemaVersion: 2\n"
            "id: map-account-api\n"
            "projectId: synthetic-platform\n"
            "environment: synthetic\n"
            f"logicalId: {logical}\n"
            "subjectMethod: GET\n"
            "subjectPath: /accounts\n"
            "targetId: account-service\n"
            "status: accepted\n"
            "evidence:\n  - synthetic:human-review\n"
        )
        validated = call("mapping", "validate", mapping)["data"]
        Draft202012Validator(json.loads((ROOT / "contracts/v2/mapping.schema.json").read_text())).validate(validated)
        call("evidence", "submit", mapping)
        worker = lab / "source/report-worker/client.go"
        worker.write_text(worker.read_text() + "\n// unrelated revision\n")
        subprocess.run(["git", "-C", str(worker.parent), "add", "client.go"], check=True)
        subprocess.run(["git", "-C", str(worker.parent), "commit", "-qm", "unrelated change"], check=True)
        refreshed = call("ingest", "run")
        assert refreshed["data"]["analyzedRepositories"] == ["report-worker"]
        assert refreshed["data"]["reusedRepositories"] == ["account-api"]
        assert refreshed["data"]["staleMappings"] == []
        candidates = call("query", "search", "http-outbound")["data"]["items"]
        new_subject = next(o for o in candidates if o["logicalId"] == logical)
        assert new_subject["id"] != outbound
        assert call("query", "forward", new_subject["id"])["data"]["edges"]
        worker.write_text(worker.read_text().replace('Get("/accounts")', 'Post("/accounts")'))
        subprocess.run(["git", "-C", str(worker.parent), "add", "client.go"], check=True)
        subprocess.run(["git", "-C", str(worker.parent), "commit", "-qm", "changed operation"], check=True)
        changed = call("ingest", "run")
        assert changed["data"]["staleMappings"] == ["map-account-api"]
        assert call("evidence", "list")["data"]["requests"]
        post = next(o for o in call("query", "search", "http-outbound")["data"]["items"] if o["repositoryId"] == "report-worker")
        curated = lab / "project/curated/account-rule.yaml"
        curated.parent.mkdir()
        curated.write_text(
            "schemaVersion: 1\n"
            "id: account-rule\n"
            "projectId: synthetic-platform\n"
            "owner: synthetic-reviewer\n"
            "statement: The worker calls the account API.\n"
            "sourceRefs:\n"
            "  - repositoryId: report-worker\n"
            f"    sourceRevision: {post['sourceRevision']}\n"
            f"    logicalId: {post['logicalId']}\n"
        )
        manifest.write_text(manifest.read_text() + "curatedKnowledge:\n  - curated/account-rule.yaml\n")
        curated_view = call("ingest", "run")
        assert curated_view["data"]["analyzedRepositories"] == []
        claim = call("semantic", "list")["data"]["claims"][0]
        validate(claim["claim"], "curated-claim")
        assert claim["freshness"] == "current" and claim["staleReasons"] == []
        assert call("knowledge", "status")["data"]["semanticFreshness"] == "current"
        curated.write_text(curated.read_text().replace("calls the account API", "may call the account API"))
        assert call("knowledge", "status")["data"]["semanticFreshness"] == "stale"
        assert "curated file changed since active view" in call("semantic", "list")["data"]["claims"][0]["staleReasons"]
        call("ingest", "run")
        assert call("knowledge", "status")["data"]["semanticFreshness"] == "current"
        worker.write_text(worker.read_text() + "\n// new source revision\n")
        subprocess.run(["git", "-C", str(worker.parent), "add", "client.go"], check=True)
        subprocess.run(["git", "-C", str(worker.parent), "commit", "-qm", "source revision changed"], check=True)
        call("ingest", "run")
        stale = call("semantic", "list")["data"]["claims"][0]
        assert stale["freshness"] == "stale" and "source revision changed: report-worker" in stale["staleReasons"]
        assert call("knowledge", "status")["data"]["semanticFreshness"] == "stale"
        print(f"PASS Phase 06 query/evidence slice: {calls} schema-validated CLI invocations; FTS5, bounds, preview and snapshot reuse")


if __name__ == "__main__":
    main()
