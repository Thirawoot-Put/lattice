package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGinGroupsAcrossFilesAndCallSites(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	sources := map[string]string{
		"routes_a.go": `package fixture
import "github.com/gin-gonic/gin"
func Setup(r *gin.Engine) { api:=r.Group("/api"); register(api) }
func SetupOther(r *gin.Engine) { other:=r.Group("/other"); register(other) }
`,
		"routes_b.go": `package fixture
import "github.com/gin-gonic/gin"
func register(r *gin.RouterGroup) {
 v:=r.Group("/v1")
 v.POST("/record", handle)
 prefix:=dynamic()
 unknown:=v.Group(prefix)
 unknown.GET("/dynamic", handle)
}
`,
	}
	for name, src := range sources {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	gitTest(t, root, "add", ".")
	gitTest(t, root, "commit", "-qm", "routes")
	obs, err := Analyze("demo", Source{RepositoryID: "service", Checkout: root, Revision: gitTest(t, root, "rev-parse", "HEAD"), Service: "service"})
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	partial := 0
	for _, o := range obs {
		if o.EntityType != "http-route" {
			continue
		}
		if o.Quality == "partial" {
			partial++
			continue
		}
		paths[o.Attributes["path"].(string)] = true
		if o.Attributes["handler"] != "handle" {
			t.Fatalf("handler %#v", o)
		}
	}
	if !paths["/api/v1/record"] || !paths["/other/v1/record"] || len(paths) != 2 || partial != 2 {
		t.Fatalf("paths=%v partial=%d", paths, partial)
	}
}

func TestRestyClientsKeepDistinctBaseURLReferences(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	src := `package fixture
type adapter struct { first, second any }
func New(cfg struct{ First, Second string }) *adapter {
 return &adapter{first: NewClient().SetBaseURL(cfg.First), second: NewClient().SetBaseURL(cfg.Second)}
}
func (a *adapter) run() {
 a.first.R().Post("/one")
 a.first.R().Get("/two")
 a.second.R().Post("/three")
}
`
	if err := os.WriteFile(filepath.Join(root, "clients.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", ".")
	gitTest(t, root, "commit", "-qm", "clients")
	obs, err := Analyze("demo", Source{RepositoryID: "caller", Checkout: root, Revision: gitTest(t, root, "rev-parse", "HEAD"), Service: "caller"})
	if err != nil {
		t.Fatal(err)
	}
	refs := map[string]string{}
	identities := map[string]string{}
	for _, o := range obs {
		if o.EntityType != "http-outbound" {
			continue
		}
		path := o.Attributes["path"].(string)
		refs[path], _ = o.Attributes["baseURLSelector"].(string)
		identities[path], _ = o.Attributes["clientIdentity"].(string)
	}
	if refs["/one"] != "cfg.First" || refs["/two"] != "cfg.First" || refs["/three"] != "cfg.Second" || identities["/one"] != identities["/two"] || identities["/one"] == identities["/three"] {
		t.Fatalf("refs=%v identities=%v", refs, identities)
	}
}

func TestConfigurationSelectorResolvesStructEnvironmentKey(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	if err := os.Mkdir(filepath.Join(root, "config"), 0700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"go.mod":           "module fixture\n\ngo 1.25\n",
		"config/config.go": "package config\ntype Config struct { Account Account `envPrefix:\"ACCOUNT_\"` }\ntype Account struct { BaseURL string `env:\"BASE_URL,required\"` }\n",
		"client.go": `package caller
import "fixture/config"
type adapter struct { httpClient any }
func New(cfg config.Config) *adapter { return &adapter{httpClient: NewClient().SetBaseURL(cfg.Account.BaseURL)} }
func (a *adapter) Send() { a.httpClient.R().Get("/accounts") }
`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	gitTest(t, root, "add", ".")
	gitTest(t, root, "commit", "-qm", "env tags")
	obs, err := Analyze("demo", Source{RepositoryID: "caller", Checkout: root, Revision: gitTest(t, root, "rev-parse", "HEAD"), Service: "caller"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	referenceID := ""
	for _, o := range obs {
		if o.EntityType == "http-outbound" && o.Attributes["path"] == "/accounts" {
			found = true
			referenceID, _ = o.Attributes["configReferenceId"].(string)
			if o.Attributes["baseURLReference"] != "Account.BaseURL" {
				t.Fatalf("reference %#v", o)
			}
			if o.Attributes["baseURLEnvironmentKey"] != "ACCOUNT_BASE_URL" {
				t.Fatalf("outbound %#v", o)
			}
		}
	}
	if !found {
		t.Fatal("outbound missing")
	}
	path := filepath.Join(root, "client.go")
	changed := strings.ReplaceAll(files["client.go"], "cfg config.Config", "settings config.Config")
	changed = strings.ReplaceAll(changed, "cfg.Account.BaseURL", "settings.Account.BaseURL")
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", "client.go")
	gitTest(t, root, "commit", "-qm", "rename local parameter")
	next, err := Analyze("demo", Source{RepositoryID: "caller", Checkout: root, Revision: gitTest(t, root, "rev-parse", "HEAD"), Service: "caller"})
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range next {
		if o.EntityType == "http-outbound" && o.Attributes["path"] == "/accounts" {
			if o.Attributes["configReferenceId"] != referenceID || o.Attributes["baseURLEnvironmentKey"] != "ACCOUNT_BASE_URL" {
				t.Fatalf("renamed reference drifted: %#v", o)
			}
			return
		}
	}
	t.Fatal("new outbound missing")
}

func TestRestyConflictingClientConfigurationStaysPartial(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	src := `package demo
import "os"
func run(client interface{}) { client.SetBaseURL(os.Getenv("A_URL")); client.SetBaseURL(os.Getenv("B_URL")); client.R().Get("/items") }
`
	if err := os.WriteFile(filepath.Join(root, "client.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", ".")
	gitTest(t, root, "commit", "-qm", "conflict")
	obs, err := Analyze("demo", Source{RepositoryID: "caller", Checkout: root, Revision: gitTest(t, root, "rev-parse", "HEAD"), Service: "caller"})
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range obs {
		if o.EntityType == "http-outbound" {
			if o.Attributes["baseURLConflict"] != true || o.Attributes["configReferenceId"] != nil || o.Quality != "partial" {
				t.Fatalf("conflict promoted: %#v", o)
			}
			return
		}
	}
	t.Fatal("outbound missing")
}

func TestRestyClientConfigurationAcrossFiles(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	gitTest(t, root, "config", "user.email", "fixture@example.invalid")
	gitTest(t, root, "config", "user.name", "Fixture")
	files := map[string]string{
		"constructor.go": `package demo
type adapter struct { client any }
func New(cfg struct{ URL string }) *adapter { return &adapter{client: NewClient().SetBaseURL(cfg.URL)} }
`,
		"method.go": `package demo
func (a *adapter) Call() { a.client.R().Post("/items") }
`,
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	gitTest(t, root, "add", ".")
	gitTest(t, root, "commit", "-qm", "split client")
	obs, err := Analyze("demo", Source{RepositoryID: "caller", Checkout: root, Revision: gitTest(t, root, "rev-parse", "HEAD"), Service: "caller"})
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range obs {
		if o.EntityType == "http-outbound" {
			if o.Attributes["baseURLSelector"] != "cfg.URL" {
				t.Fatalf("lost cross-file binding: %#v", o)
			}
			return
		}
	}
	t.Fatal("outbound missing")
}
