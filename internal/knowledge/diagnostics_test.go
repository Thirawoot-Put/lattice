package knowledge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPinnedDiagnosticDiscovery(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	source := `package sample
import ("errors"; "fmt"; "log/slog"; errx "example.invalid/common/errx")
func run(err error, logger interface{ Error(string) }) {
  _ = errors.New("account missing")
  _ = fmt.Errorf("lookup failed: %w", err)
  slog.Error("request failed", "cause", err)
  logger.Error("retry exhausted")
  slog.Error("token=example-secret")
  _ = errx.Wrap(err, "account statistics failed", 500)
  _ = errx.New("missing account", 404)
}`
	if err := os.WriteFile(filepath.Join(root, "messages.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", "messages.go")
	gitTest(t, root, "commit", "-qm", "diagnostics")
	sha := gitTest(t, root, "rev-parse", "HEAD")
	got, err := Analyze("demo", Source{RepositoryID: "service", Checkout: root, Revision: sha})
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]Observation{}
	for _, o := range got {
		if o.EntityType != "go-diagnostic" {
			continue
		}
		if o.SourceRevision != sha || o.Provenance[0].Reference != "service@"+sha+":messages.go" {
			t.Fatalf("diagnostic provenance %#v", o)
		}
		found[o.Attributes["call"].(string)] = o
		if o.Attributes["messageTemplate"] == "token=example-secret" {
			t.Fatal("sensitive literal indexed")
		}
	}
	if len(found) != 6 {
		t.Fatalf("diagnostics=%d, want 6 call kinds: %#v", len(found), found)
	}
	if found["errors.New"].Attributes["messageTemplate"] != "account missing" || found["errors.New"].Quality != "known" {
		t.Fatalf("static error %#v", found["errors.New"])
	}
	if found["fmt.Errorf"].Attributes["messageTemplate"] != "lookup failed: %w" || found["fmt.Errorf"].Quality != "partial" {
		t.Fatalf("wrapped error %#v", found["fmt.Errorf"])
	}
	if found["logger.Error"].Quality != "partial" {
		t.Fatalf("generic logger should be partial: %#v", found["logger.Error"])
	}
	if found["errx.Wrap"].Attributes["messageTemplate"] != "account statistics failed" || found["errx.Wrap"].Quality != "partial" {
		t.Fatalf("generic wrapped error %#v", found["errx.Wrap"])
	}
}
