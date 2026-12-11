package knowledge

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type parsedGoFile struct {
	path string
	file *ast.File
	fs   *token.FileSet
}
type routeFunction struct {
	key       string
	decl      *ast.FuncDecl
	source    parsedGoFile
	params    []string
	ginParams map[string]bool
}
type routeContext struct {
	fn                *routeFunction
	parameter, prefix string
	known             bool
	evidence          []Provenance
}
type routePrefix struct {
	path     string
	known    bool
	evidence []Provenance
}

func sourcePackagePath(path string) string {
	dir := filepath.ToSlash(filepath.Dir(path))
	if dir == "." {
		return ""
	}
	return dir
}

func ginRouterType(expr ast.Expr) bool {
	if ptr, ok := expr.(*ast.StarExpr); ok {
		expr = ptr.X
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "gin" && (sel.Sel.Name == "Engine" || sel.Sel.Name == "RouterGroup" || sel.Sel.Name == "IRouter")
}
func ginEngineType(expr ast.Expr) bool {
	if ptr, ok := expr.(*ast.StarExpr); ok {
		expr = ptr.X
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "gin" && sel.Sel.Name == "Engine"
}
func joinHTTPPath(prefix, suffix string) string {
	if prefix == "" {
		return suffix
	}
	if suffix == "" {
		return prefix
	}
	return strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(suffix, "/")
}
func routeSource(s Source, f parsedGoFile, node ast.Node) Provenance {
	return Provenance{"source", s.RepositoryID + "@" + s.Revision + ":" + f.path, f.fs.Position(node.Pos()).Line}
}
func analyzeHTTPRoutes(projectID string, s Source, files []parsedGoFile) []Observation {
	funcs := map[string]*routeFunction{}
	ordered := []*routeFunction{}
	for _, f := range files {
		for _, declaration := range f.file.Decls {
			fn, ok := declaration.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			item := &routeFunction{key: filepath.Dir(f.path) + "/" + fn.Name.Name, decl: fn, source: f, ginParams: map[string]bool{}}
			if fn.Type.Params != nil {
				for _, field := range fn.Type.Params.List {
					for _, name := range field.Names {
						item.params = append(item.params, name.Name)
						if ginRouterType(field.Type) {
							item.ginParams[name.Name] = true
						}
					}
				}
			}
			funcs[item.key] = item
			ordered = append(ordered, item)
		}
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].key < ordered[j].key })
	queue := []routeContext{}
	for _, fn := range ordered {
		if fn.decl.Type.Params == nil {
			continue
		}
		for _, field := range fn.decl.Type.Params.List {
			if !ginEngineType(field.Type) {
				continue
			}
			for _, name := range field.Names {
				queue = append(queue, routeContext{fn: fn, parameter: name.Name, known: true})
			}
		}
	}
	result := map[string]Observation{}
	seen := map[string]bool{}
	reached := map[string]bool{}
	for len(queue) > 0 {
		task := queue[0]
		queue = queue[1:]
		taskKey := task.fn.key + "\x00" + task.parameter + "\x00" + task.prefix + "\x00" + strconv.FormatBool(task.known)
		if seen[taskKey] {
			continue
		}
		seen[taskKey] = true
		reached[task.fn.key+"\x00"+task.parameter] = true
		vars := map[string]routePrefix{task.parameter: {task.prefix, task.known, task.evidence}}
		ast.Inspect(task.fn.decl.Body, func(n ast.Node) bool {
			switch statement := n.(type) {
			case *ast.AssignStmt:
				for i, lhs := range statement.Lhs {
					if i >= len(statement.Rhs) {
						continue
					}
					name, ok := lhs.(*ast.Ident)
					if !ok {
						continue
					}
					call, ok := statement.Rhs[i].(*ast.CallExpr)
					if !ok || len(call.Args) != 1 {
						continue
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "Group" {
						continue
					}
					parent, ok := sel.X.(*ast.Ident)
					if !ok {
						continue
					}
					previous, ok := vars[parent.Name]
					if !ok {
						continue
					}
					segment, literal := staticString(call.Args[0], constStrings(task.fn.source.file))
					evidence := append(append([]Provenance{}, previous.evidence...), routeSource(s, task.fn.source, call))
					vars[name.Name] = routePrefix{joinHTTPPath(previous.path, segment), previous.known && literal, evidence}
				}
			case *ast.CallExpr:
				if sel, ok := statement.Fun.(*ast.SelectorExpr); ok && method(sel.Sel.Name) && len(statement.Args) >= 2 {
					receiver, ok := sel.X.(*ast.Ident)
					if !ok {
						return true
					}
					prefix, known := vars[receiver.Name]
					if !known {
						return true
					}
					suffix, literal := staticString(statement.Args[0], constStrings(task.fn.source.file))
					attrs := map[string]any{"serviceId": s.Service, "method": strings.ToUpper(sel.Sel.Name), "routePattern": "gin-group", "packagePath": sourcePackagePath(task.fn.source.path)}
					quality := "partial"
					effective := ""
					if prefix.known && literal {
						effective = joinHTTPPath(prefix.path, suffix)
						attrs["path"] = effective
						quality = "known"
					} else {
						attrs["pathKnown"] = false
						if literal {
							attrs["routeSuffix"] = suffix
						}
					}
					if handler, ok := sourceSelector(statement.Args[1]); ok {
						attrs["handler"] = handler
					}
					line := task.fn.source.fs.Position(statement.Pos()).Line
					id := stable("obs-", projectID, s.RepositoryID, AnalyzerVersion, s.Revision, s.Profile, task.fn.source.path, strconv.Itoa(line), "http-route", effective, prefix.path, receiver.Name)
					prov := append([]Provenance{routeSource(s, task.fn.source, statement)}, prefix.evidence...)
					if old, ok := result[id]; ok {
						for _, item := range prov {
							found := false
							for _, existing := range old.Provenance {
								if item == existing {
									found = true
									break
								}
							}
							if !found {
								old.Provenance = append(old.Provenance, item)
							}
						}
						result[id] = old
					} else {
						result[id] = Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, "http-route", stable("ent-", projectID, s.RepositoryID, task.fn.source.path, strconv.Itoa(line), "http-route", effective), attrs, prov, quality}
					}
				}
				called, ok := statement.Fun.(*ast.Ident)
				if !ok {
					return true
				}
				callee := funcs[filepath.Dir(task.fn.source.path)+"/"+called.Name]
				if callee == nil {
					return true
				}
				for i, arg := range statement.Args {
					if i >= len(callee.params) {
						break
					}
					variable, ok := arg.(*ast.Ident)
					if !ok {
						continue
					}
					prefix, ok := vars[variable.Name]
					if !ok {
						continue
					}
					evidence := append(append([]Provenance{}, prefix.evidence...), routeSource(s, task.fn.source, statement))
					queue = append(queue, routeContext{callee, callee.params[i], prefix.path, prefix.known, evidence})
				}
			}
			return true
		})
	}
	// A Gin registration function with no statically identified caller still yields
	// a partial route; its suffix must never masquerade as an effective endpoint.
	for _, fn := range ordered {
		for param := range fn.ginParams {
			if reached[fn.key+"\x00"+param] {
				continue
			}
			ast.Inspect(fn.decl.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || !method(sel.Sel.Name) || len(call.Args) < 2 {
					return true
				}
				recv, ok := sel.X.(*ast.Ident)
				if !ok || recv.Name != param {
					return true
				}
				line := fn.source.fs.Position(call.Pos()).Line
				id := stable("obs-", projectID, s.RepositoryID, AnalyzerVersion, s.Revision, s.Profile, fn.source.path, strconv.Itoa(line), "http-route", "unknown", param)
				attrs := map[string]any{"serviceId": s.Service, "method": strings.ToUpper(sel.Sel.Name), "pathKnown": false, "routePattern": "gin-group-unresolved", "packagePath": sourcePackagePath(fn.source.path)}
				if suffix, ok := staticString(call.Args[0], constStrings(fn.source.file)); ok {
					attrs["routeSuffix"] = suffix
				}
				result[id] = Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, "http-route", stable("ent-", projectID, s.RepositoryID, fn.source.path, strconv.Itoa(line), "http-route"), attrs, []Provenance{routeSource(s, fn.source, call)}, "partial"}
				return true
			})
		}
	}
	// Preserve direct literal route extraction for non-Gin routers, such as Chi.
	for _, f := range files {
		ast.Inspect(f.file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !method(sel.Sel.Name) || len(call.Args) < 2 {
				return true
			}
			line := f.fs.Position(call.Pos()).Line
			for _, o := range result {
				if o.Provenance[0].Reference == s.RepositoryID+"@"+s.Revision+":"+f.path && o.Provenance[0].Line == line {
					return true
				}
			}
			recv, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			for _, fn := range ordered {
				if fn.source.path != f.path || call.Pos() < fn.decl.Pos() || call.Pos() > fn.decl.End() {
					continue
				}
				if fn.ginParams[recv.Name] {
					return true
				}
				// Local Gin Group variables without an identified static parent are partial.
				group := false
				ast.Inspect(fn.decl.Body, func(x ast.Node) bool {
					a, ok := x.(*ast.AssignStmt)
					if !ok {
						return true
					}
					for _, lhs := range a.Lhs {
						if name, ok := lhs.(*ast.Ident); ok && name.Name == recv.Name {
							for _, rhs := range a.Rhs {
								if c, ok := rhs.(*ast.CallExpr); ok {
									if name, ok := selector(c.Fun); ok && name == "Group" {
										group = true
									}
								}
							}
						}
					}
					return true
				})
				if group {
					return true
				}
			}
			path, literal := staticString(call.Args[0], constStrings(f.file))
			if !literal {
				return true
			}
			attrs := map[string]any{"serviceId": s.Service, "method": strings.ToUpper(sel.Sel.Name), "path": path, "routePattern": "direct", "packagePath": sourcePackagePath(f.path)}
			if handler, ok := sourceSelector(call.Args[1]); ok {
				attrs["handler"] = handler
			}
			id := stable("obs-", projectID, s.RepositoryID, AnalyzerVersion, s.Revision, s.Profile, f.path, strconv.Itoa(line), "http-route", path, recv.Name)
			result[id] = Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, "http-route", stable("ent-", projectID, s.RepositoryID, f.path, strconv.Itoa(line), "http-route", path), attrs, []Provenance{routeSource(s, f, call)}, "known"}
			return true
		})
	}
	out := make([]Observation, 0, len(result))
	for _, item := range result {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
