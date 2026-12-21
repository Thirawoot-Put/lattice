package knowledge

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTest(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
func TestAnalyzePinnedSourceAndDynamicPath(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	path := filepath.Join(root, "calls.go")
	source := `package calls
import "os"
func run(client interface{R() interface{Get(string)}; SetBaseURL(string)}) {
 client.SetBaseURL(os.Getenv("API_URL"))
 client.R().Get("/fixed")
 dynamic := "/dynamic"
 client.R().Get(dynamic)
}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", "calls.go")
	gitTest(t, root, "commit", "-qm", "source")
	sha := gitTest(t, root, "rev-parse", "HEAD")
	want, err := Analyze("demo", Source{RepositoryID: "worker", Checkout: root, Revision: sha})
	if err != nil {
		t.Fatal(err)
	}
	if len(want) < 3 {
		t.Fatalf("observations=%d", len(want))
	}
	var dynamic, config bool
	for _, o := range want {
		if o.SourceRevision != sha || len(o.Provenance) != 1 {
			t.Fatalf("bad provenance %#v", o)
		}
		if o.EntityType == "http-outbound" && o.Attributes["pathKnown"] == false && o.Quality == "partial" {
			dynamic = true
		}
		if o.EntityType == "config-reference" && o.Attributes["key"] == "API_URL" && o.Provenance[0].Line == 4 {
			config = true
		}
	}
	if !dynamic || !config {
		t.Fatalf("missing dynamic/config observation: %#v", want)
	}
	if err := os.WriteFile(path, []byte("package changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	again, err := Analyze("demo", Source{RepositoryID: "worker", Checkout: root, Revision: sha})
	if err != nil {
		t.Fatal(err)
	}
	for i := range want {
		if want[i].ID != again[i].ID {
			t.Fatal("dirty tree changed pinned observation IDs")
		}
	}
}

func TestAnalyzeChainedRestyAndConstantRoute(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	source := `package demo
const endpoint = "/v1/account"
func run(client, router interface{}, cfg struct{ Service struct{ BaseURL string } }) {
 client.SetBaseURL(cfg.Service.BaseURL)
 client.R().SetHeader("x-test", "yes").Post(endpoint)
 router.POST(endpoint, run)
 client.Post("/unrelated")
}`
	if err := os.WriteFile(filepath.Join(root, "chain.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", "chain.go")
	gitTest(t, root, "commit", "-qm", "fixture")
	sha := gitTest(t, root, "rev-parse", "HEAD")
	observations, err := Analyze("demo", Source{RepositoryID: "caller", Checkout: root, Revision: sha})
	if err != nil {
		t.Fatal(err)
	}
	var outbound, route, config int
	for _, o := range observations {
		switch o.EntityType {
		case "http-outbound":
			outbound++
			if o.Attributes["path"] != "/v1/account" || o.Attributes["baseURLSelector"] != "cfg.Service.BaseURL" || o.Quality != "partial" {
				t.Fatalf("unexpected outbound: %#v", o)
			}
		case "http-route":
			route++
			if o.Attributes["path"] != "/v1/account" {
				t.Fatalf("constant route path not resolved: %#v", o)
			}
		case "config-reference":
			if o.Attributes["selector"] == "cfg.Service.BaseURL" {
				config++
			}
		}
	}
	if outbound != 1 || route != 1 || config != 1 {
		t.Fatalf("outbound=%d route=%d config=%d", outbound, route, config)
	}
}

func TestNamedClientFieldEmitsOneConfigurationObservation(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	source := `package fixture
type client struct{}
func (c *client) SetBaseURL(s string) *client { return c }
type adapter struct { client *client }
func New(c *client, baseURL string) *adapter {
 return &adapter{client: c.SetBaseURL(baseURL)}
}`
	if err := os.WriteFile(filepath.Join(root, "adapter.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", ".")
	gitTest(t, root, "commit", "-qm", "fixture")
	sha := gitTest(t, root, "rev-parse", "HEAD")
	for _, repo := range []string{"first", "second"} {
		obs, err := Analyze("demo", Source{RepositoryID: repo, Checkout: root, Revision: sha})
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]bool{}
		configs := 0
		for _, o := range obs {
			if ids[o.ID] {
				t.Fatalf("duplicate observation %s in %s", o.ID, repo)
			}
			ids[o.ID] = true
			if o.EntityType == "config-reference" {
				configs++
			}
		}
		if configs != 1 {
			t.Fatalf("%s: config observations=%d", repo, configs)
		}
		again, err := Analyze("demo", Source{RepositoryID: repo, Checkout: root, Revision: sha})
		if err != nil {
			t.Fatal(err)
		}
		for i := range obs {
			if obs[i].ID != again[i].ID {
				t.Fatal("identity changed on repeat")
			}
		}
	}
}
