#!/usr/bin/env python3
"""Inspect one candidate binary and isolated project view for Gate F preparation."""
import argparse
import json
import os
from pathlib import Path
import subprocess


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--project-id", required=True)
    parser.add_argument("--measurement", type=Path, required=True)
    parser.add_argument("--require-binding-id")
    parser.add_argument("--min-resolved-operations", type=int, default=0)
    args = parser.parse_args()
    if args.min_resolved_operations < 0 or (args.min_resolved_operations and not args.require_binding_id):
        parser.error("--min-resolved-operations requires --require-binding-id and a nonnegative count")
    env = {**os.environ, "LATTICE_CONFIG": str(args.config.resolve())}

    def call(*parts):
        process = subprocess.run([str(args.binary.resolve()), "--json", *parts], env=env, text=True, capture_output=True)
        try:
            response = json.loads(process.stdout)
        except json.JSONDecodeError as exc:
            raise SystemExit(f"{parts}: no structured response: {exc}") from exc
        if process.returncode or not response.get("ok"):
            raise SystemExit(f"{parts}: {response.get('error')}")
        return response["data"]

    version = call("version")
    inspect = call("project", "inspect")
    status = call("knowledge", "status")
    doctor = call("doctor")
    measurement = json.loads(args.measurement.read_text())
    blockers = []
    if version["engineVersion"] == "dev":
        blockers.append("candidate binary has no release version stamp")
    if version["manifestSchemaVersion"] != 1 or version["storageSchemaVersion"] != 1 or version["mappingSchemaVersions"] != [1, 2, 3]:
        blockers.append("binary contract/schema compatibility differs from V1 pilot")
    if inspect["projectId"] != args.project_id or status["projectId"] != args.project_id or measurement["projectId"] != args.project_id:
        blockers.append("project identity mismatch")
    if not status.get("knowledgeViewId"):
        blockers.append("no active knowledge view")
    for dimension in ("manifestFreshness", "mappingFreshness", "analyzerFreshness"):
        if status.get(dimension) != "current":
            blockers.append(f"{dimension} is {status.get(dimension)}")
    if sorted(x["repositoryId"] for x in inspect["repositories"]) != sorted(measurement["sourceRevisions"]):
        blockers.append("measurement repository set differs from project")
    if any(x["activeRevision"] != measurement["sourceRevisions"].get(x["repositoryId"]) for x in status["repositories"]):
        blockers.append("measurement source revisions differ from active view")
    if any(x["status"] == "fail" for x in doctor["checks"]):
        blockers.append("doctor reports a failed prerequisite")
    root = Path(__file__).resolve().parents[1]
    if not (root / "docs/verification/gate-e.md").exists():
        blockers.append("Gate E owner acceptance record missing")
    resolved_operations = None
    if args.require_binding_id:
        matches = [(path, call("mapping", "validate", path)) for path in inspect["mappingPaths"]]
        matches = [(path, mapping) for path, mapping in matches if mapping["id"] == args.require_binding_id]
        if len(matches) != 1:
            blockers.append("required binding ID is not uniquely listed by the project")
        else:
            path, mapping = matches[0]
            if mapping["status"] != "accepted":
                blockers.append("required binding is not accepted")
            preview = call("mapping", "preview", path)
            resolved_operations = sum(item["current"]["status"] == "resolved" for item in preview["affected"])
            if resolved_operations < args.min_resolved_operations:
                blockers.append("required binding has fewer resolved operations than the pilot baseline")
    report = {
        "schemaVersion": 1,
        "candidateReadyForGateF": len(blockers) == 0,
        "releaseReady": False,
        "projectId": args.project_id,
        "knowledgeViewId": status.get("knowledgeViewId"),
        "engineVersion": version["engineVersion"],
        "analyzerVersion": version["analyzerVersion"],
        "resolvedOperations": resolved_operations,
        "blockers": blockers,
        "releasePending": ["Gate F owner acceptance", "owner-approved representative performance thresholds", "full-platform/runtime/report readiness is outside this pilot"],
        "boundaries": {"coreEngine": "candidate", "projectPilot": "candidate", "fullDlpPlatform": "not_verified", "runtimeProviders": "not_verified", "realRegulatoryReports": "not_verified"},
    }
    print(json.dumps(report, indent=2, sort_keys=True))
    if blockers:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
