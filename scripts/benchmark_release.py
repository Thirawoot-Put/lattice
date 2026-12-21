#!/usr/bin/env python3
"""Run the owner-approved Local V1 pilot benchmark in five isolated states."""

import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys
import tempfile
import time


def sha256(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def percentile(samples, percent):
    return sorted(samples)[math.ceil(percent * len(samples)) - 1]


def measured_command(binary, env, *parts):
    """Collect wall time and per-process rusage without sampling a short process."""
    with tempfile.TemporaryFile() as out, tempfile.TemporaryFile() as err:
        started = time.perf_counter_ns()
        process = subprocess.Popen([str(binary), "--json", *parts], env=env, stdout=out, stderr=err)
        deadline = time.monotonic() + 120
        while True:
            waited, wait_status, usage = os.wait4(process.pid, os.WNOHANG)
            if waited:
                break
            if time.monotonic() >= deadline:
                process.kill()
                os.wait4(process.pid, 0)
                raise RuntimeError(f"{' '.join(parts)} exceeded the 120-second safety timeout")
            time.sleep(0.02)
        elapsed = round((time.perf_counter_ns() - started) / 1_000_000, 3)
        process.returncode = os.waitstatus_to_exitcode(wait_status)
        out.seek(0)
        err.seek(0)
        stdout = out.read().decode("utf-8", errors="replace")
        stderr = err.read().decode("utf-8", errors="replace")
    try:
        envelope = json.loads(stdout)
    except json.JSONDecodeError as exc:
        raise RuntimeError(f"{' '.join(parts)} returned non-JSON output: {stderr[:300]}") from exc
    if process.returncode != 0 or not envelope.get("ok"):
        raise RuntimeError(f"{' '.join(parts)} failed: {envelope.get('error')} {stderr[:300]}")
    return envelope["data"], {
        "elapsedMs": elapsed,
        "cpuUserSeconds": round(usage.ru_utime, 6),
        "cpuSystemSeconds": round(usage.ru_stime, 6),
        "peakResidentBytes": usage.ru_maxrss if sys.platform == "darwin" else usage.ru_maxrss * 1024,
    }


def bytes_if_exists(path):
    return path.stat().st_size if path.exists() else 0


def check_query(result, query):
    items = result["items"]
    if len(items) != query["expectedCount"] or result.get("truncated"):
        raise RuntimeError(f"{query['name']} returned {len(items)} items or was truncated")
    actual = {(item["id"], item["entityType"]) for item in items}
    if "expectedItems" in query:
        expected = {(item["id"], item["entityType"]) for item in query["expectedItems"]}
        if actual != expected:
            raise RuntimeError(f"{query['name']} result IDs/types changed")
    if "expectedEntityTypes" in query:
        if {item["entityType"] for item in items} != set(query["expectedEntityTypes"]):
            raise RuntimeError(f"{query['name']} entity types changed")
    return sorted(item["id"] for item in items)


def check_binding(preview):
    affected = preview["affected"]
    if (preview["affectedCount"] != 8 or len(affected) != 8 or
            not preview["applicableEnvironment"] or preview["wouldChange"] or
            preview["requiresAcceptedSubmission"]):
        raise RuntimeError("accepted binding preview changed")
    for item in affected:
        current = item["current"]
        if any(current[key] != "resolved" for key in ("status", "serviceStatus", "endpointStatus")):
            raise RuntimeError("an accepted HTTP operation is unresolved")
    return len(affected)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--project-template", type=Path, required=True)
    parser.add_argument("--workload", type=Path, required=True)
    parser.add_argument("--repository", action="append", required=True, metavar="ID=ABSOLUTE_PATH")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--expected-revision", required=True)
    parser.add_argument("--cold-runs", type=int, default=5)
    parser.add_argument("--incremental-runs", type=int, default=20)
    parser.add_argument("--search-runs", type=int, default=30)
    args = parser.parse_args()
    if args.output.exists() or args.cold_runs < 1 or args.incremental_runs < 1 or args.search_runs < 1:
        parser.error("choose a new output and positive run counts")
    if args.incremental_runs % args.cold_runs or args.search_runs % args.cold_runs:
        parser.error("incremental/search counts must divide evenly across cold states")
    binary = args.binary.resolve(strict=True)
    template = args.project_template.resolve(strict=True)
    workload_path = args.workload.resolve(strict=True)
    workload = json.loads(workload_path.read_text())
    repos = {}
    for raw in args.repository:
        repo_id, separator, source = raw.partition("=")
        if not separator or repo_id in repos:
            parser.error("each --repository needs a unique ID=ABSOLUTE_PATH")
        repos[repo_id] = Path(source).resolve(strict=True)
    if set(repos) != set(workload["sourceRevisions"]):
        parser.error("repository set differs from pinned workload")
    for repo_id, source in repos.items():
        revision = subprocess.check_output(["git", "-C", str(source), "rev-parse", "HEAD"], text=True).strip()
        if revision != workload["sourceRevisions"][repo_id]:
            parser.error(f"{repo_id} is not at the pinned source revision")
    if args.output.resolve().is_relative_to(template):
        parser.error("benchmark output cannot be inside the project template")
    version, _ = measured_command(binary, os.environ.copy(), "version")
    if version["engineVersion"] == "dev" or version["vcsModified"] or version["vcsRevision"] != args.expected_revision:
        parser.error("benchmark requires a version-stamped clean binary")
    if version["analyzerVersion"] != "source-knowledge-v9":
        parser.error("candidate analyzer differs from approved workload")
    host = {
        "os": platform.platform(),
        "machine": platform.machine(),
        "cpuLogicalCount": os.cpu_count(),
        "processor": platform.processor(),
        "pythonVersion": platform.python_version(),
    }
    for name, key in (("machdep.cpu.brand_string", "cpuBrand"), ("hw.memsize", "memoryBytes")):
        try:
            value = subprocess.check_output(["sysctl", "-n", name], text=True, stderr=subprocess.DEVNULL).strip()
            host[key] = int(value) if key == "memoryBytes" else value
        except (OSError, subprocess.CalledProcessError, ValueError):
            host[key] = None
    if sys.platform == "darwin" and (not host["cpuBrand"] or not host["memoryBytes"]):
        try:
            hardware = json.loads(subprocess.check_output(["system_profiler", "SPHardwareDataType", "-json"], text=True, stderr=subprocess.DEVNULL))["SPHardwareDataType"][0]
            host["cpuBrand"] = host["cpuBrand"] or hardware.get("chip_type")
            host["physicalMemoryLabel"] = hardware.get("physical_memory")
            host["machineModel"] = hardware.get("machine_model")
        except (OSError, subprocess.CalledProcessError, ValueError, KeyError, IndexError):
            pass
    report = {
        "schemaVersion": 1,
        "status": "running",
        "projectId": workload["projectId"],
        "environment": workload["environment"],
        "bindingId": workload["bindingId"],
        "workloadSha256": sha256(workload_path),
        "binarySha256": sha256(binary),
        "manifestSha256": sha256(template / "lattice.project.yaml"),
        "mappingSha256": sha256(template / "mappings/sit2-proc-account-service.yaml"),
        "version": version,
        "sourceRevisions": workload["sourceRevisions"],
        "host": host,
        "conditions": "local isolated project copies; same binary, manifest, accepted mapping, sit2 and pinned source revisions; wall-clock CLI process time; no Git fetch",
        "thresholds": {"coldP95Ms": 15000, "incrementalP95Ms": 1000, "searchP95Ms": 250, "functionalFailures": 0, "snapshotReuse": "3/3", "resolvedOperations": "8/8"},
        "samples": {"cold": [], "incremental": [], "search": []},
        "failures": [],
    }
    root = args.output.parent.resolve()
    fixtures = root / "fixtures"
    if fixtures.exists():
        parser.error("fixture output already exists")
    fixtures.mkdir(parents=True)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    try:
        for run in range(args.cold_runs):
            project = fixtures / f"cold-{run + 1:02d}"
            shutil.copytree(template, project, ignore=shutil.ignore_patterns(".state", "config.local.yaml"))
            config = project / "config.local.yaml"
            env = {**os.environ, "LATTICE_CONFIG": str(config)}
            manifest = project / "lattice.project.yaml"
            mapping = project / "mappings/sit2-proc-account-service.yaml"
            data, _ = measured_command(binary, env, "project", "add", str(manifest))
            measured_command(binary, env, "project", "use", workload["projectId"])
            for repo_id, source in sorted(repos.items()):
                measured_command(binary, env, "repository", "set-path", repo_id, str(source))
            inspect, _ = measured_command(binary, env, "project", "inspect")
            if inspect["projectId"] != workload["projectId"] or inspect["environment"] != workload["environment"]:
                raise RuntimeError("project/environment mismatch")
            cold, metrics = measured_command(binary, env, "ingest", "run")
            if set(cold["analyzedRepositories"]) != set(repos) or cold["reusedRepositories"]:
                raise RuntimeError("cold run did not analyze exactly three repositories")
            status, _ = measured_command(binary, env, "knowledge", "status")
            if any(status[key] != "current" for key in ("manifestFreshness", "mappingFreshness", "analyzerFreshness")):
                raise RuntimeError("candidate view freshness is not current")
            if {item["repositoryId"]: item["activeRevision"] for item in status["repositories"]} != workload["sourceRevisions"]:
                raise RuntimeError("candidate view source revisions differ from workload")
            preview, _ = measured_command(binary, env, "mapping", "preview", str(mapping))
            if preview["mappingId"] != workload["bindingId"]:
                raise RuntimeError("accepted binding ID changed")
            resolved = check_binding(preview)
            report["samples"]["cold"].append({"run": run + 1, **metrics, "analyzedRepositories": cold["analyzedRepositories"], "reusedRepositories": cold["reusedRepositories"], "knowledgeViewId": status["knowledgeViewId"], "resolvedOperations": resolved, "sqliteBytes": bytes_if_exists(project / ".state/knowledge.db"), "walBytes": bytes_if_exists(project / ".state/knowledge.db-wal")})
            for step in range(args.incremental_runs // args.cold_runs):
                incremental, metrics = measured_command(binary, env, "ingest", "run")
                if incremental["analyzedRepositories"] or set(incremental["reusedRepositories"]) != set(repos):
                    raise RuntimeError("unchanged incremental ingestion failed 3/3 reuse")
                reused_status, _ = measured_command(binary, env, "knowledge", "status")
                if reused_status["knowledgeViewId"] != incremental["knowledgeViewId"] or any(reused_status[key] != "current" for key in ("manifestFreshness", "mappingFreshness", "analyzerFreshness")):
                    raise RuntimeError("reused candidate view is not current")
                if {item["repositoryId"]: item["activeRevision"] for item in reused_status["repositories"]} != workload["sourceRevisions"]:
                    raise RuntimeError("reused candidate view source revisions changed")
                reused_preview, _ = measured_command(binary, env, "mapping", "preview", str(mapping))
                if reused_preview["mappingId"] != workload["bindingId"]:
                    raise RuntimeError("reused candidate binding ID changed")
                reused_resolved = check_binding(reused_preview)
                report["samples"]["incremental"].append({"coldRun": run + 1, "run": step + 1, **metrics, "analyzedRepositories": incremental["analyzedRepositories"], "reusedRepositories": incremental["reusedRepositories"], "knowledgeViewId": incremental["knowledgeViewId"], "resolvedOperations": reused_resolved, "sqliteBytes": bytes_if_exists(project / ".state/knowledge.db"), "walBytes": bytes_if_exists(project / ".state/knowledge.db-wal")})
            for step in range(args.search_runs // args.cold_runs):
                query = workload["queries"][(run * (args.search_runs // args.cold_runs) + step) % len(workload["queries"])]
                result, metrics = measured_command(binary, env, "query", "search", query["text"], "--limit", "20")
                item_ids = check_query(result, query)
                report["samples"]["search"].append({"coldRun": run + 1, "run": step + 1, "query": query["name"], **metrics, "resultIds": item_ids})
    except Exception as exc:
        report["failures"].append(str(exc))
    for kind, expected, threshold in (("cold", args.cold_runs, 15000), ("incremental", args.incremental_runs, 1000), ("search", args.search_runs, 250)):
        samples = [sample["elapsedMs"] for sample in report["samples"][kind]]
        report[f"{kind}Summary"] = {"count": len(samples), "expectedCount": expected, "nearestRankP95Ms": percentile(samples, 0.95) if samples else None, "thresholdMs": threshold, "pass": len(samples) == expected and percentile(samples, 0.95) <= threshold if samples else False}
    report["coldSummary"]["p95Interpretation"] = "With five samples, nearest-rank p95 equals the observed maximum; this is not a robust population percentile estimate" if args.cold_runs == 5 else "nearest-rank sample percentile"
    report["functionalFailures"] = len(report["failures"])
    report["status"] = "pass" if not report["failures"] and all(report[f"{kind}Summary"]["pass"] for kind in ("cold", "incremental", "search")) else "fail"
    with args.output.open("x") as stream:
        json.dump(report, stream, indent=2, sort_keys=True)
        stream.write("\n")
    print(json.dumps({"status": report["status"], "output": str(args.output), "cold": report["coldSummary"], "incremental": report["incrementalSummary"], "search": report["searchSummary"], "failures": report["failures"]}, indent=2))
    if report["status"] != "pass":
        raise SystemExit(1)


if __name__ == "__main__":
    main()
