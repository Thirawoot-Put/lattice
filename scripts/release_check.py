#!/usr/bin/env python3
"""Inspect a candidate or an owner-approved local V1 release from actual evidence."""
import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import subprocess
import tarfile


def sha256(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def source_fingerprint(root):
    paths = sorted([*root.rglob("*.go"), root / "go.mod", root / "go.sum"])
    digest = hashlib.sha256()
    for path in paths:
        digest.update(str(path.relative_to(root)).encode())
        digest.update(b"\0")
        digest.update(path.read_bytes())
        digest.update(b"\0")
    return digest.hexdigest()


def check_local_release(root, approval_path, accepted_benchmark_path, package_path, checksum_path, binary, version):
    """Bind the owner's decision, accepted baseline, clean revision and local package."""
    try:
        if approval_path.resolve() != (root / "docs/verification/gate-f-approval.json").resolve():
            return False, "formal approval must be the tracked Engine decision record"
        approval = json.loads(approval_path.read_text())
        accepted = json.loads(accepted_benchmark_path.read_text())
        if (approval["schemaVersion"] != 1 or approval["decision"] != "accepted" or
                approval["scope"] != "local-v1-dlp-sit2-three-repository-pilot" or
                approval["localReleaseAuthorized"] is not True or approval["remotePublicationAuthorized"] is not False or
                approval["permanentDlpUpgradeAuthorized"] is not False or
                approval["ownerReportedFunctionalTests"] != {"passed": 8, "total": 8} or
                approval["approvedThresholdsMs"] != {"coldP95": 15000, "incrementalP95": 1000, "searchP95": 250} or
                approval["expectedReuse"] != "3/3" or approval["expectedResolvedOperations"] != "8/8" or
                approval["releaseVersion"] != "v1.0.0"):
            return False, "formal Local V1 owner approval is incomplete"
        if sha256(accepted_benchmark_path) != approval["acceptedCandidateBenchmarkSha256"]:
            return False, "owner-accepted benchmark fingerprint differs"
        if accepted["version"]["vcsRevision"] != approval["acceptedCandidateRevision"] or accepted["status"] != "pass":
            return False, "owner-accepted benchmark revision or status differs"
        if source_fingerprint(root) != approval["sourceFingerprintSha256"]:
            return False, "final Go-source fingerprint differs from accepted implementation"
        head = subprocess.check_output(["git", "-C", str(root), "rev-parse", "HEAD"], text=True).strip()
        dirty = subprocess.check_output(["git", "-C", str(root), "status", "--porcelain"], text=True).strip()
        if dirty or version["vcsRevision"] != head or version["vcsModified"] or version["engineVersion"] != "v1.0.0":
            return False, "final binary does not match a clean v1.0.0 Engine revision"
        ancestor = subprocess.run(["git", "-C", str(root), "merge-base", "--is-ancestor", approval["acceptedCandidateRevision"], head], capture_output=True)
        if ancestor.returncode:
            return False, "accepted candidate is not an ancestor of final release revision"
        package_hash = sha256(package_path)
        if checksum_path.read_text().split()[0] != package_hash or "v1.0.0" not in package_path.name:
            return False, "final package checksum or version differs"
        required = {"lattice", "README.install.txt", "skills/lattice-workflows/SKILL.md", "docs/manual.md", "docs/onboarding/developer.md"}
        with tarfile.open(package_path, "r:gz") as archive:
            names = set(archive.getnames())
            if not required.issubset(names):
                return False, "final package omits compatible operational skill or documentation"
            member = archive.extractfile("lattice")
            if member is None or hashlib.sha256(member.read()).hexdigest() != sha256(binary):
                return False, "installed binary differs from final package member"
        return True, None
    except (OSError, KeyError, TypeError, ValueError, IndexError, tarfile.TarError, subprocess.CalledProcessError) as exc:
        return False, f"invalid local release evidence: {exc}"



def check_local_patch_release(root, approval_path, package_path, checksum_path, binary, version, repository_count, resolved_operations):
    """Check the focused owner-approved patch without reusing v1.0.0 benchmark thresholds."""
    try:
        if approval_path.resolve() != (root / "docs/verification/v1.0.1-patch-approval.json").resolve():
            return False, "patch approval must be the tracked Engine decision record"
        approval = json.loads(approval_path.read_text())
        if (approval["schemaVersion"] != 1 or approval["decision"] != "accepted" or
                approval["scope"] != "local-v1.0.1-p0-observation-identity-patch" or
                approval["releaseVersion"] != "v1.0.1" or approval["analyzerVersion"] != "source-knowledge-v9" or
                approval["localReleaseAuthorized"] is not True or approval["remotePublicationAuthorized"] is not False or
                approval["permanentDlpUpgradeAuthorized"] is not False or approval["performanceThresholdApproved"] is not False or
                repository_count != approval["expectedRepositories"] or resolved_operations != approval["expectedResolvedOperations"]):
            return False, "focused patch approval or verified workload differs"
        head = subprocess.check_output(["git", "-C", str(root), "rev-parse", "HEAD"], text=True).strip()
        dirty = subprocess.check_output(["git", "-C", str(root), "status", "--porcelain"], text=True).strip()
        if dirty or version["vcsRevision"] != head or version["vcsModified"] or version["engineVersion"] != "v1.0.1" or version["analyzerVersion"] != "source-knowledge-v9":
            return False, "patch binary does not match the clean release revision"
        if subprocess.run(["git", "-C", str(root), "merge-base", "--is-ancestor", "v1.0.0", head]).returncode:
            return False, "v1.0.0 is not an ancestor of the patch"
        if checksum_path.read_text().split()[0] != sha256(package_path) or "v1.0.1" not in package_path.name:
            return False, "patch package checksum or version differs"
        required = {"lattice", "README.install.txt", "skills/lattice-workflows/SKILL.md", "docs/manual.md", "docs/onboarding/developer.md"}
        with tarfile.open(package_path, "r:gz") as archive:
            if not required.issubset(set(archive.getnames())):
                return False, "patch package omits operational files"
            member = archive.extractfile("lattice")
            if member is None or hashlib.sha256(member.read()).hexdigest() != sha256(binary):
                return False, "patch binary differs from archive member"
        build_info = subprocess.check_output(["go", "version", "-m", str(binary)], text=True)
        if "-tags=sqlite_fts5" not in build_info:
            return False, "patch binary lacks FTS5 support"
        return True, None
    except (OSError, KeyError, TypeError, ValueError, IndexError, tarfile.TarError, subprocess.CalledProcessError) as exc:
        return False, f"invalid patch release evidence: {exc}"


def check_benchmark(path, binary, version, project_id, source_revisions, binding_id, workload_path):
    """Recompute approved Local V1 thresholds from every raw sample."""
    try:
        report = json.loads(path.read_text())
        workload = json.loads(workload_path.read_text())
        if report["schemaVersion"] != 1 or report["status"] != "pass" or report["failures"] or report["functionalFailures"] != 0:
            return False, "benchmark reports a functional or threshold failure"
        if report["projectId"] != project_id or report["environment"] != workload["environment"] or report["bindingId"] != binding_id:
            return False, "benchmark project, environment or binding identity differs"
        if report["sourceRevisions"] != source_revisions or report["sourceRevisions"] != workload["sourceRevisions"]:
            return False, "benchmark source revisions differ"
        if report["binarySha256"] != sha256(binary) or report["version"] != version or version["vcsModified"]:
            return False, "benchmark binary identity differs from this clean candidate"
        if report["workloadSha256"] != sha256(workload_path):
            return False, "benchmark search workload differs from approved file"
        query_by_name = {item["name"]: item for item in workload["queries"]}
        expected = {"cold": (5, 15000), "incremental": (20, 1000), "search": (30, 250)}
        for kind, (count, limit) in expected.items():
            samples = report["samples"][kind]
            if len(samples) != count:
                return False, f"benchmark {kind} sample count differs"
            times = [sample["elapsedMs"] for sample in samples]
            if any(not isinstance(value, (int, float)) or value < 0 for value in times):
                return False, f"benchmark {kind} contains invalid timing"
            nearest_rank = sorted(times)[math.ceil(0.95 * count) - 1]
            summary = report[f"{kind}Summary"]
            if summary["count"] != count or summary["thresholdMs"] != limit or summary["nearestRankP95Ms"] != nearest_rank or summary["pass"] != (nearest_rank <= limit):
                return False, f"benchmark {kind} summary differs from raw samples"
            if nearest_rank > limit:
                return False, f"benchmark {kind} p95 exceeds approved threshold"
        expected_repos = set(source_revisions)
        for sample in report["samples"]["cold"]:
            if set(sample["analyzedRepositories"]) != expected_repos or sample["reusedRepositories"] or sample["resolvedOperations"] != 8:
                return False, "cold sample failed source analysis or 8/8 binding"
        for sample in report["samples"]["incremental"]:
            if sample["analyzedRepositories"] or set(sample["reusedRepositories"]) != expected_repos or sample["resolvedOperations"] != 8:
                return False, "incremental sample failed 3/3 reuse or 8/8 binding"
        query_counts = {name: 0 for name in query_by_name}
        for sample in report["samples"]["search"]:
            query = query_by_name[sample["query"]]
            query_counts[query["name"]] += 1
            if len(sample["resultIds"]) != query["expectedCount"]:
                return False, "search sample result count changed"
            if "expectedItems" in query and set(sample["resultIds"]) != {item["id"] for item in query["expectedItems"]}:
                return False, "search sample result IDs changed"
        if set(query_counts.values()) != {10}:
            return False, "search query mix differs from approved workload"
        return True, None
    except (OSError, KeyError, TypeError, ValueError, IndexError) as exc:
        return False, f"invalid benchmark evidence: {exc}"


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--project-id", required=True)
    parser.add_argument("--measurement", type=Path)
    parser.add_argument("--benchmark", type=Path)
    parser.add_argument("--approval", type=Path)
    parser.add_argument("--patch-approval", type=Path)
    parser.add_argument("--accepted-benchmark", type=Path)
    parser.add_argument("--package", type=Path)
    parser.add_argument("--checksum", type=Path)
    parser.add_argument("--require-binding-id")
    parser.add_argument("--min-resolved-operations", type=int, default=0)
    args = parser.parse_args()
    if args.min_resolved_operations < 0 or (args.min_resolved_operations and not args.require_binding_id):
        parser.error("--min-resolved-operations requires --require-binding-id and a nonnegative count")
    if not args.measurement and not args.benchmark:
        parser.error("--measurement or --benchmark is required")
    final_inputs = (args.approval, args.accepted_benchmark, args.package, args.checksum)
    if args.patch_approval and (any((args.approval, args.accepted_benchmark, args.benchmark)) or not args.package or not args.checksum or not args.measurement or not args.require_binding_id):
        parser.error("patch release check requires --patch-approval, --package, --checksum, --measurement and --require-binding-id")
    if any(final_inputs) and not args.patch_approval and (not all(final_inputs) or not args.benchmark or not args.require_binding_id):
        parser.error("final release check requires --approval, --accepted-benchmark, --package, --checksum, --benchmark and --require-binding-id")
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
    measurement = json.loads((args.measurement or args.benchmark).read_text())
    blockers = []
    if version["engineVersion"] == "dev":
        blockers.append("candidate binary has no release version stamp")
    if version["manifestSchemaVersion"] != 1 or version["storageSchemaVersion"] != 1 or version["responseSchemaVersion"] != 1 or version["mappingSchemaVersions"] != [1, 2, 3]:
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
    performance_ready = False
    if args.benchmark:
        performance_ready, reason = check_benchmark(args.benchmark, args.binary.resolve(), version, args.project_id, measurement["sourceRevisions"], args.require_binding_id, root / "docs/release/pilot-search-workload.json")
        if not performance_ready:
            blockers.append(reason)
    local_release_evidence_ready = False
    if all(final_inputs):
        local_release_evidence_ready, reason = check_local_release(root, args.approval, args.accepted_benchmark, args.package, args.checksum, args.binary.resolve(), version)
        if not local_release_evidence_ready:
            blockers.append(reason)
    if args.patch_approval:
        local_release_evidence_ready, reason = check_local_patch_release(root, args.patch_approval, args.package, args.checksum, args.binary.resolve(), version, len(status["repositories"]), resolved_operations)
        if not local_release_evidence_ready:
            blockers.append(reason)
    release_ready = not blockers and local_release_evidence_ready and (performance_ready or bool(args.patch_approval))
    report = {
        "schemaVersion": 1,
        "candidateReadyForGateF": len(blockers) == 0,
        "releaseReady": release_ready,
        "projectId": args.project_id,
        "knowledgeViewId": status.get("knowledgeViewId"),
        "engineVersion": version["engineVersion"],
        "analyzerVersion": version["analyzerVersion"],
        "resolvedOperations": resolved_operations,
        "performanceReady": performance_ready,
        "localReleaseEvidenceReady": local_release_evidence_ready,
        "blockers": blockers,
        "releasePending": [] if release_ready else (["focused patch approval or clean package evidence"] if args.patch_approval else ["formal Gate F owner approval or clean package evidence"] + ([] if performance_ready else ["approved Local V1 benchmark evidence"])),
        "boundaries": {"coreEngine": "local_v1_release" if release_ready else "candidate", "projectPilot": "verified_29_repository_patch_scope" if release_ready and args.patch_approval else ("validated_three_repository_scope" if release_ready else "candidate"), "fullDlpPlatform": "not_verified", "runtimeProviders": "not_verified", "realRegulatoryReports": "not_verified"},
    }
    print(json.dumps(report, indent=2, sort_keys=True))
    if blockers:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
