package storage

import (
	"database/sql"
	"fmt"
	"lattice/internal/knowledge"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func fixtureSnapshot(project, repo string, n int) Snapshot {
	rev := fmt.Sprintf("%040x", n+1)
	profile := "test-v1"
	id := SnapshotID(project, repo, rev, profile)
	o := knowledge.Observation{SchemaVersion: 1, ID: fmt.Sprintf("obs-%016x", n+1), ProjectID: project, RepositoryID: repo, SourceRevision: rev, Analyzer: knowledge.AnalyzerVersion, EntityType: "go-function", LogicalID: "ent-test", Attributes: map[string]any{"name": fmt.Sprintf("f%d", n)}, Provenance: []knowledge.Provenance{{Kind: "source", Reference: repo + "@" + rev + ":file.go", Line: 1}}, Quality: "known"}
	return Snapshot{ID: id, RepositoryID: repo, SourceRevision: rev, Observations: []knowledge.Observation{o}, Profile: profile}
}
func TestAtomicActivationRecoveryAndConcurrentReaders(t *testing.T) {
	root := t.TempDir()
	first, err := Activate("demo", root, []Snapshot{fixtureSnapshot("demo", "api", 0)}, nil, []string{"api"}, nil, Metadata{AnalyzerVersion: knowledge.AnalyzerVersion})
	if err != nil {
		t.Fatal(err)
	}
	original := first.KnowledgeViewID
	bad := fixtureSnapshot("other", "api", 1)
	if _, err := Activate("demo", root, []Snapshot{bad}, nil, []string{"api"}, nil); err == nil {
		t.Fatal("wrong project observation activated")
	}
	v, err := Active("demo", root)
	if err != nil || v.KnowledgeViewID != original {
		t.Fatalf("failure replaced view: %v %#v", err, v)
	}
	info, err := ReadInfo("demo", root)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", info.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO knowledge_views(id,created_at,state) VALUES('orphan','2026-12-08T00:00:00Z','staging')"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if info, err = ReadInfo("demo", root); err != nil || info.RecoveryState != "staging" {
		t.Fatalf("orphan not detected: %v %#v", err, info)
	}
	result, err := Recover("demo", root)
	if err != nil || result.RemovedStagingViews != 1 || result.KnowledgeViewID == nil || *result.KnowledgeViewID != original {
		t.Fatalf("recovery lost active view: %v %#v", err, result)
	}
	if info, err = ReadInfo("demo", root); err != nil || info.RecoveryState != "clean" {
		t.Fatalf("not clean: %v %#v", err, info)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 100)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 60; i++ {
			v, err := Active("demo", root)
			if err != nil {
				errs <- err
				return
			}
			if len(v.RepositorySnapshots) != 1 || len(v.Observations) != 1 || v.RepositorySnapshots[0].SourceRevision != v.Observations[0].SourceRevision {
				errs <- fmt.Errorf("mixed view %s", v.KnowledgeViewID)
				return
			}
		}
	}()
	for i := 1; i <= 8; i++ {
		_, err := Activate("demo", root, []Snapshot{fixtureSnapshot("demo", "api", i)}, nil, []string{"api"}, nil, Metadata{AnalyzerVersion: knowledge.AnalyzerVersion})
		if err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	v, err = Active("demo", root)
	if err != nil || !strings.HasPrefix(v.KnowledgeViewID, "view-") {
		t.Fatalf("restart read: %v %#v", err, v)
	}
}
func TestWriterContentionPreservesOneView(t *testing.T) {
	root := t.TempDir()
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := Activate("demo", root, []Snapshot{fixtureSnapshot("demo", "api", i)}, nil, []string{"api"}, nil)
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	v, err := Active("demo", root)
	if err != nil || len(v.RepositorySnapshots) != 1 {
		t.Fatalf("invalid active view: %v %#v", err, v)
	}
}

func TestObservationIdentityAcrossAnalyzerSnapshots(t *testing.T) {
	root := t.TempDir()
	first := fixtureSnapshot("demo", "api", 0)
	original, err := Activate("demo", root, []Snapshot{first}, nil, []string{"api"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	next := first
	next.Profile = "test-v2"
	next.ID = SnapshotID("demo", "api", next.SourceRevision, next.Profile)
	next.Observations = append([]knowledge.Observation(nil), first.Observations...)
	next.Observations[0].Analyzer = "new-analyzer"
	if _, err := Activate("demo", root, []Snapshot{next}, nil, []string{"api"}, nil); err == nil || !strings.Contains(err.Error(), "collides with another snapshot") {
		t.Fatalf("cross-snapshot observation collision was silently ignored: %v", err)
	}
	view, err := Active("demo", root)
	if err != nil || view.KnowledgeViewID != original.KnowledgeViewID || len(view.Observations) != 1 {
		t.Fatalf("collision changed active view: %v %#v", err, view)
	}
	next.Observations[0].ID = "obs-new-analyzer-version"
	if _, err := Activate("demo", root, []Snapshot{next}, nil, []string{"api"}, nil); err != nil {
		t.Fatal(err)
	}
	reused, ok, err := ExistingSnapshot("demo", root, "api", next.SourceRevision, next.Profile)
	if err != nil || !ok || len(reused.Observations) != 1 || reused.Observations[0].ID != next.Observations[0].ID {
		t.Fatalf("upgraded snapshot was not preserved: %v %#v", err, reused)
	}
}

func TestInterruptedTransactionKeepsActiveView(t *testing.T) {
	root := t.TempDir()
	first, err := Activate("demo", root, []Snapshot{fixtureSnapshot("demo", "api", 0)}, nil, []string{"api"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	info, err := ReadInfo("demo", root)
	if err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	child := exec.Command(os.Args[0], "-test.run=TestInterruptedTransactionHelper")
	child.Env = append(os.Environ(), "LATTICE_CRASH_DB="+info.Path, "LATTICE_CRASH_READY="+ready)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			child.Process.Kill()
			child.Wait()
			t.Fatal("child did not start transaction")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	child.Wait()
	v, err := Active("demo", root)
	if err != nil || v.KnowledgeViewID != first.KnowledgeViewID {
		t.Fatalf("crash changed active view: %v %#v", err, v)
	}
	after, err := ReadInfo("demo", root)
	if err != nil || after.RecoveryState != "clean" {
		t.Fatalf("crash left staging: %v %#v", err, after)
	}
}
func TestInterruptedTransactionHelper(t *testing.T) {
	path := os.Getenv("LATTICE_CRASH_DB")
	if path == "" {
		return
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("INSERT INTO knowledge_views(id,created_at,state) VALUES('crash-view','2026-12-08T00:00:00Z','staging')"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("UPDATE active_knowledge_view SET view_id='crash-view' WHERE singleton=1"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("LATTICE_CRASH_READY"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Second)
}
