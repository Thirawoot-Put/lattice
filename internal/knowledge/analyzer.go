package knowledge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

const AnalyzerVersion = "go-implementation-v2"

type Provenance struct {
	Kind      string `json:"kind"`
	Reference string `json:"reference"`
	Line      int    `json:"line"`
}
type Observation struct {
	SchemaVersion  int            `json:"schemaVersion"`
	ID             string         `json:"id"`
	ProjectID      string         `json:"projectId"`
	RepositoryID   string         `json:"repositoryId"`
	SourceRevision string         `json:"sourceRevision"`
	Analyzer       string         `json:"analyzer"`
	EntityType     string         `json:"entityType"`
	LogicalID      string         `json:"logicalId"`
	Attributes     map[string]any `json:"attributes"`
	Provenance     []Provenance   `json:"provenance"`
	Quality        string         `json:"quality"`
}

type Source struct{ RepositoryID, Checkout, Revision, Service, Profile string }

func stable(prefix string, parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return prefix + hex.EncodeToString(h[:8])
}
func git(ctx context.Context, root string, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return out, nil
}
func Files(root, revision string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := git(ctx, root, "ls-tree", "-r", "--name-only", "-z", revision)
	if err != nil {
		return nil, err
	}
	raw := bytes.Split(out, []byte{0})
	names := []string{}
	for _, b := range raw {
		if len(b) == 0 {
			continue
		}
		name := string(b)
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			names = append(names, name)
		}
	}
	if len(names) > 10000 {
		return nil, errors.New("Go source file limit exceeded")
	}
	sort.Strings(names)
	return names, nil
}
func SourceLine(root, revision, path string, line int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := git(ctx, root, "show", revision+":"+path)
	if err != nil {
		return "", err
	}
	if len(out) > 4<<20 {
		return "", errors.New("source file exceeds limit")
	}
	lines := bytes.Split(out, []byte{'\n'})
	if line < 1 || line > len(lines) {
		return "", errors.New("source line unavailable")
	}
	return string(lines[line-1]), nil
}
func textArg(e ast.Expr) (string, bool) {
	l, ok := e.(*ast.BasicLit)
	if !ok || l.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(l.Value)
	return s, err == nil
}
func selector(e ast.Expr) (string, bool) {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	return s.Sel.Name, true
}
func envKey(e ast.Expr) (string, bool) {
	c, ok := e.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return "", false
	}
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	x, ok := s.X.(*ast.Ident)
	if !ok || x.Name != "os" || (s.Sel.Name != "Getenv" && s.Sel.Name != "LookupEnv") {
		return "", false
	}
	return textArg(c.Args[0])
}
func method(name string) bool {
	switch name {
	case "Get", "Post", "Put", "Patch", "Delete", "Head", "Options", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	}
	return false
}
func Analyze(projectID string, s Source) ([]Observation, error) {
	files, err := Files(s.Checkout, s.Revision)
	if err != nil {
		return nil, err
	}
	all := []Observation{}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for _, path := range files {
		raw, err := git(ctx, s.Checkout, "show", s.Revision+":"+path)
		if err != nil {
			return nil, err
		}
		if len(raw) > 4<<20 {
			return nil, fmt.Errorf("%s exceeds 4 MiB", path)
		}
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, path, raw, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		baseKey := ""
		baseLiteral := ""
		var baseNode ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, ok := selector(c.Fun)
			if !ok || name != "SetBaseURL" || len(c.Args) != 1 {
				return true
			}
			if key, ok := envKey(c.Args[0]); ok {
				baseKey = key
				baseNode = c
			} else if v, ok := textArg(c.Args[0]); ok {
				baseLiteral = v
			}
			return true
		})
		add := func(kind string, node ast.Node, attrs map[string]any, quality string) {
			line := fs.Position(node.Pos()).Line
			id := stable("obs-", projectID, s.RepositoryID, s.Revision, s.Profile, path, strconv.Itoa(line), strconv.Itoa(fs.Position(node.Pos()).Column), strconv.Itoa(fs.Position(node.End()).Offset), kind)
			lid := stable("ent-", projectID, s.RepositoryID, path, strconv.Itoa(line), kind)
			if key, ok := attrs["identityKey"].(string); ok {
				lid = stable("ent-", projectID, s.RepositoryID, key)
				delete(attrs, "identityKey")
			}
			all = append(all, Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, kind, lid, attrs, []Provenance{{"source", s.RepositoryID + "@" + s.Revision + ":" + path, line}}, quality})
		}
		if baseKey != "" {
			add("config-reference", baseNode, map[string]any{"key": baseKey, "role": "http-base-url"}, "known")
		}
		analyzeStructure(file, path, add)
		analyzeIntegrations(file, path, add)
		ast.Inspect(file, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok || !method(sel.Sel.Name) || len(c.Args) == 0 {
				return true
			}
			pathValue, literal := textArg(c.Args[0])
			attrs := map[string]any{"method": strings.ToUpper(sel.Sel.Name)}
			if literal {
				attrs["path"] = pathValue
			} else {
				attrs["pathKnown"] = false
			}
			if len(c.Args) >= 2 {
				if !literal {
					return true
				}
				attrs["serviceId"] = s.Service
				add("http-route", c, attrs, "known")
				return true
			}
			receiver, ok := sel.X.(*ast.CallExpr)
			if !ok {
				return true
			}
			rname, ok := selector(receiver.Fun)
			if !ok || rname != "R" {
				return true
			}
			quality := "partial"
			if baseKey != "" {
				attrs["baseURLConfig"] = baseKey
				quality = "known"
			}
			if baseLiteral != "" {
				attrs["baseURLLiteral"] = baseLiteral
				quality = "known"
			}
			if !literal {
				quality = "partial"
			}
			add("http-outbound", c, attrs, quality)
			return true
		})
	}
	gateway, err := analyzeGateway(projectID, s)
	if err != nil {
		return nil, err
	}
	all = append(all, gateway...)
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	return all, nil
}
