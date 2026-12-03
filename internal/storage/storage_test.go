package storage

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestInitializeReadAndIsolation(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	if _, err := ReadInfo("a", a); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("before init: %v", err)
	}
	first, err := Init("a", a)
	if err != nil {
		t.Fatal(err)
	}
	if first.SchemaVersion != 1 || !first.WALMode || first.KnowledgeViewID != nil {
		t.Fatalf("bad first info %#v", first)
	}
	second, err := Init("a", a)
	if err != nil {
		t.Fatal(err)
	}
	if first.Path != second.Path {
		t.Fatal("init not idempotent")
	}
	if _, err := ReadInfo("b", b); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("project b saw a store: %v", err)
	}
	db, err := sql.Open("sqlite3", first.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("PRAGMA user_version=2"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := Init("a", a); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("newer schema not rejected: %v", err)
	}
	if _, err := ReadInfo("a", a); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("newer schema read not rejected: %v", err)
	}
}
func TestStateSymlinkRejected(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".state")); err != nil {
		t.Fatal(err)
	}
	if _, err := Init("a", root); err == nil {
		t.Fatal("state symlink accepted")
	}
}

func TestUnversionedExistingDatabaseRejected(t *testing.T) {
	root := t.TempDir()
	path, err := Path(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE unrelated (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := Init("a", root); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("unversioned database accepted: %v", err)
	}
}
