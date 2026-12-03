package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
func TestPhase01CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "lattice")
	build := exec.Command("go", "build", "-o", bin, "./cmd/lattice")
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	root := t.TempDir()
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	checkout := filepath.Join(root, "checkout")
	if err := os.Mkdir(checkout, 0700); err != nil {
		t.Fatal(err)
	}
	runGit(t, checkout, "init", "-q")
	runGit(t, checkout, "config", "user.email", "test@example.invalid")
	runGit(t, checkout, "config", "user.name", "Test")
	source := filepath.Join(checkout, "source.go")
	if err := os.WriteFile(source, []byte("package a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, checkout, "add", "source.go")
	runGit(t, checkout, "commit", "-qm", "initial")
	sha := runGit(t, checkout, "rev-parse", "HEAD")
	if err := os.WriteFile(source, []byte("package changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	projectRoot := filepath.Join(root, "project")
	if err := os.Mkdir(projectRoot, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(projectRoot, "lattice.project.yaml")
	body := "schemaVersion: 1\nprojectId: demo\nname: Demo\nrepositories:\n  - id: api\n    source: https://example.invalid/api.git\n    desiredRef: HEAD\n"
	if err := os.WriteFile(manifest, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(wantOK bool, args ...string) map[string]any {
		t.Helper()
		c := exec.Command(bin, append([]string{"--json"}, args...)...)
		c.Env = append(os.Environ(), "LATTICE_CONFIG="+cfg)
		out, err := c.CombinedOutput()
		if wantOK && err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		if !wantOK && err == nil {
			t.Fatalf("%v unexpectedly succeeded: %s", args, out)
		}
		var v map[string]any
		if err := json.Unmarshal(out, &v); err != nil {
			t.Fatalf("%v invalid JSON: %v %s", args, err, out)
		}
		if v["ok"] != wantOK {
			t.Fatalf("%v ok=%v want %v", args, v["ok"], wantOK)
		}
		return v
	}
	if v := call(true, "doctor"); v["data"].(map[string]any)["overall"] != "blocked" {
		t.Fatalf("doctor without project: %#v", v)
	}
	call(false, "project", "status")
	call(true, "project", "add", manifest)
	call(true, "project", "add", manifest)
	call(true, "project", "use", "demo")
	v := call(true, "project", "status")
	repos := v["data"].(map[string]any)["repositories"].([]any)
	if len(repos) != 1 || repos[0].(map[string]any)["activeRevision"] != nil {
		t.Fatalf("status before ingest: %#v", v)
	}
	call(true, "repository", "set-path", "api", checkout)
	v = call(true, "project", "status")
	repos = v["data"].(map[string]any)["repositories"].([]any)
	if repos[0].(map[string]any)["desiredRevision"] != sha {
		t.Fatalf("wrong pin: %#v", v)
	}
	if data, _ := os.ReadFile(source); string(data) != "package changed\n" {
		t.Fatal("checkout changed")
	}
	if v = call(false, "storage", "info"); v["error"].(map[string]any)["code"] != "STORAGE_NOT_INITIALIZED" {
		t.Fatalf("wrong error: %#v", v)
	}
	v = call(true, "storage", "init")
	if v["data"].(map[string]any)["walMode"] != true {
		t.Fatalf("no WAL: %#v", v)
	}
	call(true, "storage", "info")
	v = call(true, "doctor")
	if v["data"].(map[string]any)["overall"] != "partial" {
		t.Fatalf("doctor status unexpected: %#v", v)
	}
	invalid := filepath.Join(root, "invalid.yaml")
	if err := os.WriteFile(invalid, []byte(strings.Replace(body, "projectId: demo", "projectId: demo\nprojectId: other", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	call(false, "project", "add", invalid)
	otherRoot := filepath.Join(root, "other")
	if err := os.Mkdir(otherRoot, 0700); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(otherRoot, "lattice.project.yaml")
	if err := os.WriteFile(other, []byte(strings.Replace(body, "projectId: demo", "projectId: other", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	v = call(true, "--project", other, "project", "status")
	if v["projectId"] != "other" {
		t.Fatalf("explicit project lost: %#v", v)
	}
	if v = call(false, "--project", other, "storage", "info"); v["error"].(map[string]any)["code"] != "STORAGE_NOT_INITIALIZED" {
		t.Fatalf("cross-project store: %#v", v)
	}
	v = call(true, "project", "status")
	if v["projectId"] != "demo" {
		t.Fatalf("active project changed by override: %#v", v)
	}
}
