package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func manifestFile(t *testing.T, root, body string) string {
	t.Helper()
	p := filepath.Join(root, "lattice.project.yaml")
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestManifestValidation(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "mappings"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "mappings", "http.yaml"), []byte("id: fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	base := "schemaVersion: 1\nprojectId: demo\nname: Demo\nrepositories:\n  - id: api\n    source: https://example.invalid/api.git\n    desiredRef: refs/heads/main\nmappings:\n  - mappings/http.yaml\n"
	p := manifestFile(t, root, base)
	m, err := LoadManifest(p)
	if err != nil {
		t.Fatal(err)
	}
	if m.ProjectID != "demo" || m.Path != mustRealPath(t, p) {
		t.Fatalf("unexpected manifest: %#v", m)
	}
	cases := []string{
		strings.Replace(base, "projectId: demo", "projectId: demo\nprojectId: duplicate", 1),
		strings.Replace(base, "  - mappings/http.yaml", "  - ../escape.yaml", 1),
		strings.Replace(base, "    desiredRef: refs/heads/main", "    desiredRef: --danger", 1),
		strings.Replace(base, "  - id: api\n", "  - id: api\n    source: https://example.invalid/api.git\n    desiredRef: main\n  - id: api\n", 1),
	}
	for i, body := range cases {
		manifestFile(t, root, body)
		if _, err := LoadManifest(p); err == nil {
			t.Fatalf("case %d accepted", i)
		}
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.yaml"), []byte("x: y"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "mappings", "outside.yaml")
	if err := os.Symlink(filepath.Join(outside, "secret.yaml"), link); err != nil {
		t.Fatal(err)
	}
	manifestFile(t, root, strings.Replace(base, "mappings/http.yaml", "mappings/outside.yaml", 1))
	if _, err := LoadManifest(p); err == nil {
		t.Fatal("symlink escape accepted")
	}
}
func TestConfigAndSelection(t *testing.T) {
	root := t.TempDir()
	p := manifestFile(t, root, "schemaVersion: 1\nprojectId: demo\nname: Demo\nrepositories:\n  - id: api\n    source: x\n    desiredRef: main\n")
	m, err := LoadManifest(p)
	if err != nil {
		t.Fatal(err)
	}
	c := NewConfig()
	if err := Add(&c, m); err != nil {
		t.Fatal(err)
	}
	if err := Add(&c, m); err != nil {
		t.Fatal("idempotent add", err)
	}
	c.ActiveProject = "demo"
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	if err := SaveConfig(cfg, c); err != nil {
		t.Fatal(err)
	}
	read, err := LoadConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := Select(read, "")
	if err != nil || selected.ProjectID != "demo" {
		t.Fatalf("select %v %#v", err, selected)
	}
	if _, err := Select(read, "/missing/file.yaml"); err == nil {
		t.Fatal("explicit path did not override active selection")
	}
	info, err := os.Stat(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("config permissions: %o", info.Mode().Perm())
	}
}
func TestGitRevisionDoesNotMutateWorkingTree(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("config", "user.email", "test@example.invalid")
	run("config", "user.name", "Test")
	file := filepath.Join(root, "source.go")
	if err := os.WriteFile(file, []byte("package a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run("add", "source.go")
	run("commit", "-qm", "initial")
	want := run("rev-parse", "HEAD")
	if err := os.WriteFile(file, []byte("package changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ResolveRevision(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("revision %s want %s", got, want)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "package changed\n" {
		t.Fatal("working tree changed")
	}
	if status := run("status", "--short"); status != "M source.go" {
		t.Fatalf("unexpected status %q", status)
	}
	if _, err := ResolveRevision(root, "refs/heads/missing"); err == nil {
		t.Fatal("missing ref accepted")
	}
}

func mustRealPath(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}
