#!/usr/bin/env python3
"""Measure a registered local project without fetching or changing its checkouts."""

import argparse
import json
import os
from pathlib import Path
import sqlite3
import statistics
import subprocess
import time


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--search", default="report-field")
    parser.add_argument("--query-runs", type=int, default=5)
    args = parser.parse_args()
    if args.query_runs < 1 or args.query_runs > 100:
        parser.error("--query-runs must be 1..100")
    if args.output.exists():
        parser.error("output already exists; choose a new path")
    env = {**os.environ, "LATTICE_CONFIG": str(args.config.resolve())}

    def call(*parts):
        start = time.perf_counter()
        p = subprocess.run([str(args.binary.resolve()), "--json", *parts], env=env, text=True, capture_output=True)
        elapsed = round((time.perf_counter() - start) * 1000, 3)
        try:
            result = json.loads(p.stdout)
        except json.JSONDecodeError as exc:
            raise SystemExit(f"CLI returned non-JSON output for {parts}: {exc}") from exc
        if p.returncode or not result["ok"]:
            raise SystemExit(f"{parts}: {result.get('error')}")
        return result, elapsed

    status, _ = call("project", "status")
    existing = status["data"]["knowledgeViewId"]
    first, first_ms = call("ingest", "run")
    second, incremental_ms = call("ingest", "run")
    info, _ = call("storage", "info")
    knowledge, _ = call("knowledge", "status")
    requests, _ = call("evidence", "list")
    samples = []
    query_count = 0
    for _ in range(args.query_runs):
        result, elapsed = call("query", "search", args.search, "--limit", "100")
        samples.append(elapsed)
        query_count = len(result["data"]["items"])
    db_path = Path(info["data"]["path"])
    with sqlite3.connect(f"file:{db_path}?mode=ro", uri=True) as db:
        observed = db.execute("SELECT o.data FROM observations o JOIN knowledge_view_repositories vr ON vr.snapshot_id=o.snapshot_id WHERE vr.view_id=?", (second["data"]["knowledgeViewId"],)).fetchall()
        resolved = db.execute("SELECT data FROM resolutions WHERE view_id=?", (second["data"]["knowledgeViewId"],)).fetchall()
    entities = {}
    qualities = {}
    statuses = {}
    for (raw,) in observed:
        item = json.loads(raw)
        entities[item["entityType"]] = entities.get(item["entityType"], 0) + 1
        qualities[item["quality"]] = qualities.get(item["quality"], 0) + 1
    for (raw,) in resolved:
        status = json.loads(raw)["status"]
        statuses[status] = statuses.get(status, 0) + 1
    evidence_kinds = {}
    for request in requests["data"]["requests"]:
        kind = request["kind"]
        evidence_kinds[kind] = evidence_kinds.get(kind, 0) + 1
    output = {
        "schemaVersion": 1,
        "projectId": first["projectId"],
        "measurementKind": "fresh-initial" if existing is None else "existing-view-baseline",
        "sourceRevisions": {row["repositoryId"]: row["sourceRevision"] for row in first["data"]["repositorySnapshots"]},
        "firstIngest": {"elapsedMs": first_ms, "analyzedRepositories": first["data"]["analyzedRepositories"], "reusedRepositories": first["data"]["reusedRepositories"], "observationCount": first["data"]["observationCount"], "resolutionCount": first["data"]["resolutionCount"]},
        "incrementalIngest": {"elapsedMs": incremental_ms, "analyzedRepositories": second["data"]["analyzedRepositories"], "reusedRepositories": second["data"]["reusedRepositories"]},
        "knowledgeDatabaseBytes": db_path.stat().st_size,
        "knowledgeWALBytes": db_path.with_name(db_path.name + "-wal").stat().st_size if db_path.with_name(db_path.name + "-wal").exists() else 0,
        "extractionCoverage": {"byEntityType": entities, "byQuality": qualities},
        "resolutionCoverage": {"byStatus": statuses},
        "query": {"text": args.search, "runs": args.query_runs, "resultCount": query_count, "latencyMs": {"min": min(samples), "median": statistics.median(samples), "max": max(samples)}},
        "pendingEvidenceRequests": len(requests["data"]["requests"]),
        "pendingEvidenceByKind": evidence_kinds,
        "freshness": knowledge["data"],
        "agentTaskComparison": "not_measured"
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(output, indent=2, sort_keys=True) + "\n")
    print(f"PASS pilot measurement: {args.output}")


if __name__ == "__main__":
    main()
