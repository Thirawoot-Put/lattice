package main

import (
	"lattice/internal/project"
	"os"
	"path/filepath"
	"testing"
)

func TestVersionWithoutProjectConfig(t *testing.T) {
	t.Setenv("LATTICE_CONFIG", filepath.Join(t.TempDir(), "missing", "config.yaml"))
	got := execute([]string{"version"})
	if !got.OK || got.ProjectID != nil || got.KnowledgeViewID != nil {
		t.Fatalf("version depends on project: %#v", got)
	}
	data := got.Data.(map[string]any)
	if data["analyzerVersion"] == "" || data["storageSchemaVersion"] != 1 || data["manifestSchemaVersion"] != 1 {
		t.Fatalf("version compatibility missing: %#v", data)
	}
	if bad := execute([]string{"version", "extra"}); bad.OK || bad.Error.Code != "INVALID_ARGUMENT" {
		t.Fatalf("invalid version arguments: %#v", bad)
	}
}

func TestSelectedManifestErrorClassification(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config.yaml")
	t.Setenv("LATTICE_CONFIG", configPath)
	c := project.NewConfig()
	c.ActiveProject = "demo"
	if err := project.SaveConfig(configPath, c); err != nil {
		t.Fatal(err)
	}
	if got := execute([]string{"project", "status"}); got.OK || got.Error.Code != "PROJECT_NOT_FOUND" {
		t.Fatalf("missing registration: %#v", got)
	}
	manifest := filepath.Join(root, "lattice.project.yaml")
	if err := os.WriteFile(manifest, []byte("schemaVersion: nope\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c.ProjectManifests["demo"] = manifest
	if err := project.SaveConfig(configPath, c); err != nil {
		t.Fatal(err)
	}
	if got := execute([]string{"project", "status"}); got.OK || got.Error.Code != "INVALID_MANIFEST" {
		t.Fatalf("invalid registered manifest: %#v", got)
	}
}
