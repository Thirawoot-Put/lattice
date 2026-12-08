package knowledge

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
)

// analyzeStructure records source-level declarations and direct calls. It does not
// claim that a selector call's runtime receiver is statically known.
func analyzeStructure(file *ast.File, path string, add func(string, ast.Node, map[string]any, string)) {
	pkgPath := filepath.ToSlash(filepath.Dir(path))
	if pkgPath == "." {
		pkgPath = ""
	}
	packageName := file.Name.Name
	add("go-package", file, map[string]any{"package": packageName, "packagePath": pkgPath, "identityKey": "package:" + pkgPath + ":" + packageName}, "known")
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				t, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				kind := "go-type"
				if _, ok := t.Type.(*ast.InterfaceType); ok {
					kind = "go-interface"
				}
				add(kind, t, map[string]any{"package": packageName, "packagePath": pkgPath, "name": t.Name.Name, "identityKey": kind + ":" + pkgPath + ":" + t.Name.Name}, "known")
			}
		case *ast.FuncDecl:
			recv := ""
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recv = receiverName(d.Recv.List[0].Type)
			}
			attrs := map[string]any{"package": packageName, "packagePath": pkgPath, "name": d.Name.Name, "identityKey": "function:" + pkgPath + ":" + recv + ":" + d.Name.Name}
			if recv != "" {
				attrs["receiver"] = recv
			}
			add("go-function", d, attrs, "known")
			if d.Body == nil {
				continue
			}
			ast.Inspect(d.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				name := ""
				quality := "known"
				switch f := c.Fun.(type) {
				case *ast.Ident:
					name = f.Name
				case *ast.SelectorExpr:
					// A selector's target can be a package, interface or dynamic receiver.
					name = f.Sel.Name
					quality = "partial"
				default:
					return true
				}
				if name == "" || isBuiltin(name) {
					return true
				}
				attrs := map[string]any{"package": packageName, "packagePath": pkgPath, "caller": d.Name.Name, "callee": name}
				if quality == "partial" {
					attrs["receiverUnknown"] = true
				}
				add("go-call", c, attrs, quality)
				return true
			})
		}
	}
}
func receiverName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return receiverName(x.X)
	case *ast.IndexExpr:
		return receiverName(x.X)
	case *ast.IndexListExpr:
		return receiverName(x.X)
	}
	return "unknown"
}
func isBuiltin(name string) bool {
	return strings.Contains(" append cap clear close complex copy delete imag len make max min new panic print println real recover ", " "+name+" ")
}
