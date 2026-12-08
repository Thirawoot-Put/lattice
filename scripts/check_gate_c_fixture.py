#!/usr/bin/env python3
"""Fail fast when Gate C commands and edits target different synthetic fixtures."""

import json
import os
from pathlib import Path
import re
import subprocess
import sys


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: python3 scripts/check_gate_c_fixture.py <LAB_DIR>")
    lab = Path(sys.argv[1]).resolve()
    config = lab / "config.yaml"
    manifest = lab / "project/lattice.project.yaml"
    mapping = lab / "project/mappings/http.yaml"
    actual_config = os.environ.get("LATTICE_CONFIG")
    if not actual_config or Path(actual_config).resolve() != config:
        raise SystemExit(f"LATTICE_CONFIG must point to {config}")
    if not mapping.is_file() or not manifest.is_file():
        raise SystemExit(f"missing fixture manifest or mapping under {lab}")
    settings = config.read_text()
    for repo in ("account-api", "report-worker"):
        pattern = rf"^\s*synthetic-platform/{repo}:\s*(.+?)\s*$"
        match = re.search(pattern, settings, re.MULTILINE)
        expected = (lab / "source" / repo).resolve()
        if not match or Path(match.group(1).strip("'\"")).resolve() != expected:
            raise SystemExit(f"registered {repo} checkout must point to {expected}")
    result = subprocess.run(
        ["bin/lattice", "--json", "project", "status"],
        capture_output=True,
        text=True,
        check=True,
    )
    status = json.loads(result.stdout)
    registered = Path(status["data"]["manifestPath"]).resolve()
    if registered != manifest:
        raise SystemExit(f"active manifest is {registered}; expected {manifest}")
    if "mappings/http.yaml" not in manifest.read_text():
        raise SystemExit(f"active manifest does not declare {mapping}")
    print(f"PASS Gate C fixture: {lab}; active view: {status['data']['knowledgeViewId']}")


if __name__ == "__main__":
    main()
