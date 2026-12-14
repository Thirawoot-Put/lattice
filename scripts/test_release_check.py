#!/usr/bin/env python3
"""Release benchmark evidence must be bound to a clean binary and raw samples."""

import copy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from release_check import check_benchmark, check_local_release


ROOT = Path(__file__).resolve().parents[1]
WORKLOAD = ROOT / "docs/release/pilot-search-workload.json"


class ReleaseBenchmarkTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="lattice-release-check-")
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.binary = self.root / "lattice"
        self.binary.write_bytes(b"synthetic clean binary fixture")
        self.workload = json.loads(WORKLOAD.read_text())
        self.version = {"engineVersion": "v1.0.0-rc.1", "vcsRevision": "synthetic-revision", "vcsModified": False}
        repos = sorted(self.workload["sourceRevisions"])
        queries = self.workload["queries"]
        self.report = {
            "schemaVersion": 1,
            "status": "pass",
            "failures": [],
            "functionalFailures": 0,
            "projectId": "dlp",
            "environment": "sit2",
            "bindingId": self.workload["bindingId"],
            "sourceRevisions": self.workload["sourceRevisions"],
            "version": self.version,
            "binarySha256": hashlib.sha256(self.binary.read_bytes()).hexdigest(),
            "workloadSha256": hashlib.sha256(WORKLOAD.read_bytes()).hexdigest(),
            "samples": {
                "cold": [{"elapsedMs": 100, "analyzedRepositories": repos, "reusedRepositories": [], "resolvedOperations": 8} for _ in range(5)],
                "incremental": [{"elapsedMs": 100, "analyzedRepositories": [], "reusedRepositories": repos, "resolvedOperations": 8} for _ in range(20)],
                "search": [{"elapsedMs": 20, "query": query["name"], "resultIds": [item["id"] for item in query.get("expectedItems", [])] if "expectedItems" in query else [f"synthetic-{j}" for j in range(query["expectedCount"])]} for query in queries for _ in range(10)],
            },
            "coldSummary": {"count": 5, "thresholdMs": 15000, "nearestRankP95Ms": 100, "pass": True},
            "incrementalSummary": {"count": 20, "thresholdMs": 1000, "nearestRankP95Ms": 100, "pass": True},
            "searchSummary": {"count": 30, "thresholdMs": 250, "nearestRankP95Ms": 20, "pass": True},
        }

    def check(self, report):
        path = self.root / "benchmark.json"
        path.write_text(json.dumps(report))
        return check_benchmark(path, self.binary, self.version, "dlp", self.workload["sourceRevisions"], self.workload["bindingId"], WORKLOAD)

    def test_valid_evidence(self):
        self.assertEqual(self.check(self.report), (True, None))

    def test_tampered_raw_sample(self):
        report = copy.deepcopy(self.report)
        report["samples"]["search"][0]["elapsedMs"] = 999
        report["samples"]["search"][1]["elapsedMs"] = 999
        self.assertFalse(self.check(report)[0])

    def test_real_threshold_failure(self):
        report = copy.deepcopy(self.report)
        report["samples"]["cold"][-1]["elapsedMs"] = 16000
        report["coldSummary"].update(nearestRankP95Ms=16000, **{"pass": False})
        self.assertFalse(self.check(report)[0])

    def test_binary_identity_mismatch(self):
        report = copy.deepcopy(self.report)
        report["binarySha256"] = "0" * 64
        self.assertFalse(self.check(report)[0])

    def test_untracked_approval_cannot_authorize_release(self):
        approval = self.root / "approval.json"
        approval.write_text('{"decision":"accepted"}')
        ready, reason = check_local_release(ROOT, approval, self.root / "benchmark.json", self.root / "package.tar.gz", self.root / "package.sha256", self.binary, self.version)
        self.assertFalse(ready)
        self.assertIn("tracked Engine decision", reason)


if __name__ == "__main__":
    unittest.main()
