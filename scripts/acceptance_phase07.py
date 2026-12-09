#!/usr/bin/env python3
"""Phase 07 project tool discovery, permission and synthetic runtime inquiry."""

import json
import os
from pathlib import Path
import subprocess
import tempfile

from jsonschema import Draft202012Validator
import yaml

ROOT = Path(__file__).resolve().parents[1]


def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase07-") as directory:
        lab = Path(directory)
        binary = lab / "lattice"
        subprocess.run(["go", "build", "-o", str(binary), "./cmd/lattice"], cwd=ROOT, check=True)
        subprocess.run([str(ROOT / "scripts/init_phase02_fixture.sh"), directory], check=True, capture_output=True)
        manifest = lab / "project/lattice.project.yaml"
        manifest.write_text(manifest.read_text() + "extensions:\n  - tools.yaml\n")
        project = lab / "project"
        (project / "input.schema.json").write_text('{"type":"object","required":["operation","environment"]}\n')
        (project / "output.schema.json").write_text('{"type":"object","required":["schemaVersion","redacted","kind"]}\n')
        descriptor = {
            "schemaVersion": 2,
            "id": "synthetic-health",
            "capability": "runtime.health",
            "mode": "engine-managed",
            "trust": "read-only",
            "inputSchema": "input.schema.json",
            "outputSchema": "output.schema.json",
            "prerequisites": [],
            "timeoutMs": 2000,
            "maxOutputBytes": 4096,
        }
        schema = json.loads((ROOT / "contracts/v2/tool.schema.json").read_text())
        Draft202012Validator(schema).validate(descriptor)
        registry = project / "tools.yaml"

        def save_registry(items):
            independent = json.loads(json.dumps(items))
            registry.write_text(yaml.safe_dump({"schemaVersion": 1, "tools": independent}, sort_keys=False))

        agent = dict(descriptor, id="agent-query", capability="agent.query", mode="agent-managed")
        write = dict(descriptor, id="external-change", capability="runtime.change", trust="external-write")
        missing = dict(descriptor, id="missing-provider", capability="runtime.missing", prerequisites=["env:LATTICE_TEST_PROVIDER"])
        save_registry([descriptor, agent, write, missing])
        request = lab / "request.json"
        request.write_text('{"operation":"health","environment":"synthetic"}\n')
        env = {**os.environ, "LATTICE_CONFIG": str(lab / "config.yaml")}
        calls = 0

        def call(*args, error=None):
            nonlocal calls
            process = subprocess.run([str(binary), "--json", *map(str, args)], env=env, text=True, capture_output=True)
            calls += 1
            result = json.loads(process.stdout)
            Draft202012Validator(json.loads((ROOT / "contracts/v1/response.schema.json").read_text())).validate(result)
            assert (process.returncode == 0) == (error is None), (args, result, process.stderr)
            if error:
                assert result["error"]["code"] == error, (args, result)
            return result

        call("project", "add", manifest)
        call("project", "use", "synthetic-platform")
        inspected = call("project", "inspect")["data"]
        Draft202012Validator(json.loads((ROOT / "contracts/v2/project-inspect.schema.json").read_text())).validate(inspected)
        assert Path(inspected["configPath"]).resolve() == (lab / "config.yaml").resolve()
        assert Path(inspected["manifestPath"]).resolve() == manifest.resolve()
        assert Path(inspected["mappingPaths"][0]).resolve() == (project / "mappings/http.yaml").resolve()
        assert inspected["selection"] == "active"
        listed = call("tool", "list")["data"]["tools"]
        assert len(listed) == 4
        by_id = {x["descriptor"]["id"]: x for x in listed}
        assert not by_id["synthetic-health"]["available"]
        assert not by_id["agent-query"]["available"]
        assert "env:LATTICE_TEST_PROVIDER" in by_id["missing-provider"]["missingPrerequisites"]
        call("tool", "invoke", "synthetic-health", request, error="TOOL_PERMISSION_DENIED")
        env["LATTICE_TOOL_SYNTHETIC_HEALTH_BIN"] = str(ROOT / "scripts/mock_runtime_tool.py")
        assert call("tool", "inspect", "synthetic-health")["data"]["available"]
        call("tool", "invoke", "synthetic-health", request, error="TOOL_PERMISSION_DENIED")
        env["LATTICE_TOOL_SYNTHETIC_HEALTH_ALLOW"] = "1"
        result = call("tool", "invoke", "synthetic-health", request)
        output = result["data"]["output"]
        assert output["kind"] == "synthetic-runtime-observation" and output["redacted"]
        assert output["environment"] == "synthetic" and result.get("knowledgeViewId") is None
        bad_input = lab / "bad.json"
        bad_input.write_text("not JSON")
        call("tool", "invoke", "synthetic-health", bad_input, error="INVALID_TOOL_INPUT")
        call("tool", "invoke", "agent-query", request, error="AGENT_MANAGED_TOOL")
        call("tool", "invoke", "external-change", request, error="APPROVAL_REQUIRED")
        env["LATTICE_TOOL_MISSING_PROVIDER_ALLOW"] = "1"
        call("tool", "invoke", "missing-provider", request, error="TOOL_UNAVAILABLE")
        save_registry([dict(descriptor, maxOutputBytes=10)])
        call("tool", "invoke", "synthetic-health", request, error="TOOL_OUTPUT_LIMIT")
        registry.write_text("schemaVersion: 1\nschemaVersion: 1\ntools: []\n")
        call("tool", "list", error="INVALID_TOOL_REGISTRY")
        print(f"PASS Phase 07 tool slice: {calls} contract-validated CLI invocations; availability, permissions, bounded mock runtime and invalid registry")


if __name__ == "__main__":
    main()
