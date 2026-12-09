#!/usr/bin/env python3
"""Read-only synthetic adapter for tool contract tests; never contacts a provider."""

import json
import sys
from datetime import datetime, timezone


def main():
    request = json.load(sys.stdin)
    if request != {"operation": "health", "environment": "synthetic"}:
        raise SystemExit(2)
    result = {
        "schemaVersion": 1,
        "redacted": True,
        "kind": "synthetic-runtime-observation",
        "environment": "synthetic",
        "observedAt": datetime.now(timezone.utc).isoformat(),
        "evidence": ["synthetic:mock-runtime-tool"],
        "data": {"health": "ok"},
    }
    print(json.dumps(result))


if __name__ == "__main__":
    main()
