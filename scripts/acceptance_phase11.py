#!/usr/bin/env python3
"""Phase 11 binary identity, safe install, diagnostics and failure classification."""
import json
import os
from pathlib import Path
import subprocess
import tempfile

from jsonschema import Draft202012Validator

ROOT = Path(__file__).resolve().parents[1]


def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase11-") as directory:
        lab = Path(directory)
        prefix = lab / "bin"
        prefix.mkdir()
        existing_alias = prefix / "lat"
        existing_alias.write_text("unrelated executable\n")
        install = subprocess.run([str(ROOT / "scripts/install.sh"), "--prefix", str(prefix), "--alias", "--version", "v1.0.0-rc.1"], cwd=ROOT, env={**os.environ, "GOCACHE": os.environ.get("GOCACHE", str(lab / "go-cache"))}, text=True, capture_output=True)
        assert install.returncode == 0 and "left it unchanged" in install.stderr, (install.stdout, install.stderr)
        assert existing_alias.read_text() == "unrelated executable\n"
        binary = prefix / "lattice"
        version_schema = Draft202012Validator(json.loads((ROOT / "contracts/v1/version.schema.json").read_text()))
        response_schema = Draft202012Validator(json.loads((ROOT / "contracts/v1/response.schema.json").read_text()))

        calls = 0
        env = {**os.environ, "LATTICE_CONFIG": str(lab / "config.yaml")}

        def call(*args, error=None):
            nonlocal calls
            p = subprocess.run([str(binary), "--json", *map(str, args)], env=env, text=True, capture_output=True)
            calls += 1
            data = json.loads(p.stdout)
            response_schema.validate(data)
            assert (p.returncode == 0) == (error is None), (args, data, p.stderr)
            if error:
                assert data["error"]["code"] == error, (args, data)
            return data

        version = call("version")
        version_schema.validate(version["data"])
        assert version["data"]["engineVersion"] == "v1.0.0-rc.1"
        assert version["data"]["analyzerVersion"] == "source-knowledge-v8"
        assert version["data"]["mappingSchemaVersions"] == [1, 2, 3]
        call("version", "extra", error="INVALID_ARGUMENT")
        refused = subprocess.run([str(ROOT / "scripts/install.sh"), "--prefix", str(prefix)], cwd=ROOT, text=True, capture_output=True)
        assert refused.returncode != 0 and "--force" in refused.stderr
        upgraded = subprocess.run([str(ROOT / "scripts/install.sh"), "--prefix", str(prefix), "--force", "--version", "v1.0.0-rc.2"], cwd=ROOT, text=True, capture_output=True)
        assert upgraded.returncode == 0, upgraded.stderr
        assert call("version")["data"]["engineVersion"] == "v1.0.0-rc.2"

        subprocess.run([str(ROOT / "scripts/init_phase02_fixture.sh"), str(lab)], check=True, capture_output=True)
        source = lab / "source/report-worker/diagnostic.go"
        source.write_text('''package reportworker
import ("errors"; "fmt"; "log/slog")
func diagnose(err error) {
 _ = errors.New("limit mismatch")
 _ = fmt.Errorf("account request failed: %w", err)
 slog.Error("request rejected", "cause", err)
}
''')
        subprocess.run(["git", "-C", str(source.parent), "add", "diagnostic.go"], check=True)
        subprocess.run(["git", "-C", str(source.parent), "commit", "-qm", "diagnostic fixture"], check=True)
        manifest = lab / "project/lattice.project.yaml"
        call("project", "add", manifest)
        call("project", "use", "synthetic-platform")
        for repo in ("account-api", "report-worker"):
            call("repository", "set-path", repo, lab / "source" / repo)
        call("ingest", "run")
        result = call("query", "search", "limit mismatch")["data"]
        diagnostics = [item for item in result["items"] if item["entityType"] == "go-diagnostic"]
        assert len(diagnostics) == 1 and diagnostics[0]["attributes"]["messageTemplate"] == "limit mismatch", diagnostics
        assert diagnostics[0]["sourceRevision"] == subprocess.check_output(["git", "-C", str(source.parent), "rev-parse", "HEAD"], text=True).strip()
        assert "errors.New" in call("source", "show", diagnostics[0]["id"])["data"]["sourceLine"]
        manifest.write_text("schemaVersion: invalid\n")
        call("project", "status", error="INVALID_MANIFEST")
        print(f"PASS Phase 11 acceptance: {calls} contract-validated CLI calls; version, alias collision, upgrade, pinned diagnostics and invalid manifest")


if __name__ == "__main__":
    main()
