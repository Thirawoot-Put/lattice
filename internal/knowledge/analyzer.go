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

const AnalyzerVersion = "source-knowledge-v9"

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

type Source struct{ RepositoryID, Checkout, Revision, Service, Profile, Language string }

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
func constStrings(file *ast.File) map[string]string {
	out := map[string]string{}
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range value.Names {
				if i < len(value.Values) {
					if literal, ok := textArg(value.Values[i]); ok {
						out[name.Name] = literal
					}
				}
			}
		}
	}
	return out
}
func staticString(e ast.Expr, constants map[string]string) (string, bool) {
	if literal, ok := textArg(e); ok {
		return literal, true
	}
	if name, ok := e.(*ast.Ident); ok {
		value, found := constants[name.Name]
		return value, found
	}
	return "", false
}
func restyRequestChain(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if sel.Sel.Name == "R" && len(call.Args) == 0 {
		return true
	}
	return restyRequestChain(sel.X)
}
func sourceSelector(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name, true
	case *ast.SelectorExpr:
		prefix, ok := sourceSelector(x.X)
		return prefix + "." + x.Sel.Name, ok
	}
	return "", false
}
func Analyze(projectID string, s Source) ([]Observation, error) {
	if s.Language == "python" || s.Language == "sql" {
		return AnalyzeReport(projectID, s)
	}
	files, err := Files(s.Checkout, s.Revision)
	if err != nil {
		return nil, err
	}
	all := []Observation{}
	parsed := []parsedGoFile{}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	modulePath := ""
	if gomod, err := git(ctx, s.Checkout, "show", s.Revision+":go.mod"); err == nil {
		for _, line := range strings.Split(string(gomod), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "module ") {
				modulePath = strings.TrimSpace(strings.TrimPrefix(line, "module "))
				break
			}
		}
	}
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
		parsed = append(parsed, parsedGoFile{path: path, file: file, fs: fs})
	}
	sharedBindings := map[string]baseBinding{}
	for _, item := range parsed {
		for key, binding := range clientBindings(item.file) {
			if !strings.Contains(key, "/") {
				mergeBaseBinding(sharedBindings, sourcePackagePath(item.path)+"::"+key, binding)
			}
		}
	}
	for _, sourceFile := range parsed {
		path, file, fs := sourceFile.path, sourceFile.file, sourceFile.fs
		constants := constStrings(file)
		localBindings := clientBindings(file)
		bindings := map[string]baseBinding{}
		for key, binding := range localBindings {
			bindings[key] = binding
		}
		for qualified, binding := range sharedBindings {
			parts := strings.SplitN(qualified, "::", 2)
			if len(parts) == 2 && parts[0] == sourcePackagePath(path) {
				mergeBaseBinding(bindings, parts[1], binding)
			}
		}
		add := func(kind string, node ast.Node, attrs map[string]any, quality string) {
			line := fs.Position(node.Pos()).Line
			id := stable("obs-", projectID, s.RepositoryID, AnalyzerVersion, s.Revision, s.Profile, path, strconv.Itoa(line), strconv.Itoa(fs.Position(node.Pos()).Column), strconv.Itoa(fs.Position(node.End()).Offset), kind)
			lid := stable("ent-", projectID, s.RepositoryID, path, strconv.Itoa(line), kind)
			if key, ok := attrs["identityKey"].(string); ok {
				lid = stable("ent-", projectID, s.RepositoryID, key)
				delete(attrs, "identityKey")
			}
			all = append(all, Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, kind, lid, attrs, []Provenance{{"source", s.RepositoryID + "@" + s.Revision + ":" + path, line}}, quality})
		}
		imports := diagnosticImports(file)
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				if attrs, quality, supported := diagnosticCall(call, imports); supported {
					add("go-diagnostic", call, attrs, quality)
				}
			}
			return true
		})
		for key, binding := range localBindings {
			attrs := map[string]any{"role": "http-base-url", "clientIdentity": stable("client-", s.RepositoryID, s.Service, key)}
			quality := "partial"
			if binding.ambiguous {
				attrs["bindingAmbiguous"] = true
			}
			if binding.key != "" {
				attrs["key"] = binding.key
				quality = "known"
			}
			if binding.selector != "" {
				attrs["selector"] = binding.selector
				attrs["reference"] = logicalConfigReference(sourceFile.file, binding.node, binding.selector)
				attrs["valueKnown"] = false
				if envKey := selectorEnvironmentKey(parsed, sourceFile, binding.node, binding.selector, modulePath); envKey != "" {
					attrs["key"] = envKey
				}
			}
			if binding.literal != "" {
				attrs["literal"] = binding.literal
				quality = "known"
			}
			add("config-reference", binding.node, attrs, quality)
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
			pathValue, literal := staticString(c.Args[0], constants)
			attrs := map[string]any{"method": strings.ToUpper(sel.Sel.Name)}
			if literal {
				attrs["path"] = pathValue
			} else {
				attrs["pathKnown"] = false
			}
			if len(c.Args) >= 2 {
				return true // handled by repository-wide route analysis
			}
			if !restyRequestChain(sel.X) {
				return true
			}
			attrs["receiverPattern"] = "resty-request-chain"
			attrs["sourceServiceId"] = s.Service
			if fn := enclosingFunc(file, c); fn != nil {
				attrs["containingFunction"] = fn.Name.Name
				attrs["packagePath"] = sourcePackagePath(path)
			}
			quality := "partial"
			if client, ok := restyClient(sel.X); ok {
				if key, ok := clientKey(enclosingFunc(file, c), client); ok {
					attrs["clientIdentity"] = stable("client-", s.RepositoryID, s.Service, key)
					if binding, found := bindings[key]; found {
						if binding.ambiguous {
							attrs["baseURLConflict"] = true
						}
						if binding.key != "" {
							attrs["baseURLConfig"] = binding.key
							quality = "known"
							attrs["baseURLReference"] = binding.key
							attrs["configReferenceId"] = stable("cfg-", s.RepositoryID, s.Service, binding.key)
						}
						if binding.literal != "" {
							attrs["baseURLLiteral"] = binding.literal
							quality = "known"
						}
						if binding.selector != "" {
							attrs["baseURLSelector"] = binding.selector
							reference := logicalConfigReference(sourceFile.file, binding.node, binding.selector)
							attrs["baseURLReference"] = reference
							attrs["configReferenceId"] = stable("cfg-", s.RepositoryID, s.Service, reference)
							if envKey := selectorEnvironmentKey(parsed, sourceFile, binding.node, binding.selector, modulePath); envKey != "" {
								attrs["baseURLEnvironmentKey"] = envKey
							}
						}
					}
				}
			}
			if !literal {
				quality = "partial"
			}
			add("http-outbound", c, attrs, quality)
			return true
		})
	}
	all = append(all, analyzeHTTPRoutes(projectID, s, parsed)...)
	gateway, err := analyzeGateway(projectID, s)
	if err != nil {
		return nil, err
	}
	all = append(all, gateway...)
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	return all, nil
}
