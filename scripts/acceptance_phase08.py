#!/usr/bin/env python3
"""Phase 08 agent-independent context, hypothesis and planning acceptance slice."""

import json
import os
from pathlib import Path
import subprocess
import tempfile

from jsonschema import Draft202012Validator

ROOT = Path(__file__).resolve().parents[1]


def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase08-") as directory:
        lab = Path(directory)
        binary = lab / "lattice"
        subprocess.run(["go", "build", "-o", str(binary), "./cmd/lattice"], cwd=ROOT, check=True)
        subprocess.run([str(ROOT / "scripts/init_phase02_fixture.sh"), directory], check=True, capture_output=True)
        manifest = lab / "project/lattice.project.yaml"
        manifest.write_text(manifest.read_text() + "extensions:\n  - agent.instructions.md\n")
        (lab / "project/agent.instructions.md").write_text("# Synthetic project instructions\nCite source evidence.\n")
        env = {**os.environ, "LATTICE_CONFIG": str(lab / "config.yaml")}
        envelope_schema = json.loads((ROOT / "contracts/v1/response.schema.json").read_text())
        context_schema = json.loads((ROOT / "contracts/v1/workflow-context.schema.json").read_text())
        calls = 0

        def call(*args, error=None):
            nonlocal calls
            process = subprocess.run([str(binary), "--json", *map(str, args)], env=env, text=True, capture_output=True)
            calls += 1
            result = json.loads(process.stdout)
            Draft202012Validator(envelope_schema).validate(result)
            assert (process.returncode == 0) == (error is None), (args, result, process.stderr)
            if error:
                assert result["error"]["code"] == error, (args, result)
            return result

        call("project", "add", manifest)
        call("project", "use", "synthetic-platform")
        for repo in ("account-api", "report-worker"):
            call("repository", "set-path", repo, lab / "source" / repo)
        call("ingest", "run")
        outbound = call("evidence", "list")["data"]["requests"][0]["subjectId"]
        mapping = lab / "project/mappings/http.yaml"
        mapping.write_text(mapping.read_text().replace("obs-pending", outbound).replace("status: proposed", "status: accepted"))
        call("evidence", "submit", mapping)
        route = call("query", "forward", outbound)["data"]["edges"][0]["targetId"]
        qa = call("workflow", "context", "qa", outbound)
        Draft202012Validator(context_schema).validate(qa["data"])
        assert qa["data"]["focus"]["id"] == outbound
        assert qa["data"]["forwardEdges"] and qa["data"]["reasoningStatus"] == "not_assessed"
        assert qa["data"]["tools"] == [] and qa["data"]["projectInstructionPaths"] == [str((lab / "project/agent.instructions.md").resolve())]
        assert "runtime state has not been checked" in qa["unknowns"]
        debug = call("workflow", "context", "debug", outbound)
        Draft202012Validator(context_schema).validate(debug["data"])
        assert debug["data"]["hypotheses"] == []
        hypotheses = lab / "hypotheses.json"
        hypotheses.write_text(json.dumps({"schemaVersion": 1, "hypotheses": [{
            "id": "h-1", "claim": "The outbound reaches the account route",
            "supportingIds": [outbound, route], "contradictingIds": [route],
        }]}))
        reviewed = call("workflow", "review", outbound, hypotheses)
        Draft202012Validator(context_schema).validate(reviewed["data"])
        assert reviewed["data"]["hypotheses"][0]["assessment"] == "unverified"
        assert reviewed["data"]["rootCauseStatus"] == "unverified"
        hypotheses.write_text(hypotheses.read_text().replace(route, "obs-missing"))
        call("workflow", "review", outbound, hypotheses, error="INVALID_HYPOTHESIS")
        impact = call("workflow", "context", "impact", route)
        assert impact["data"]["reverseEdges"] and impact["data"]["reasoningStatus"] == "not_assessed"
        worker = lab / "source/report-worker/client.go"
        worker.write_text(worker.read_text() + "\n// uncommitted test change\n")
        plan = call("workflow", "context", "plan", outbound)
        states = {x["repositoryId"]: x["worktree"] for x in plan["data"]["repositories"]}
        assert states["report-worker"] == {"available": True, "dirty": True}
        assert plan["data"]["systemPlan"] == {"status": "not_proposed"}
        assert plan["data"]["repositoryPlans"] == []
        call("workflow", "context", "qa", "obs-missing", error="ENTITY_NOT_FOUND")
        print(f"PASS Phase 08 workflow slice: {calls} contract-validated CLI invocations; context, unknowns, hypotheses, dirty worktree and no fabricated reasoning")


if __name__ == "__main__":
    main()
