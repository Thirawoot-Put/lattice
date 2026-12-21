package knowledge

import (
	"go/ast"
	"strings"
)

type baseBinding struct {
	key, literal, selector string
	node                   ast.Node
	ambiguous              bool
}

func receiverType(fn *ast.FuncDecl) (string, string) {
	if fn == nil || fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return "", ""
	}
	field := fn.Recv.List[0]
	typ := field.Type
	if ptr, ok := typ.(*ast.StarExpr); ok {
		typ = ptr.X
	}
	name, ok := typ.(*ast.Ident)
	if !ok {
		return "", ""
	}
	return field.Names[0].Name, name.Name
}
func enclosingFunc(file *ast.File, node ast.Node) *ast.FuncDecl {
	for _, declaration := range file.Decls {
		fn, ok := declaration.(*ast.FuncDecl)
		if ok && fn.Body != nil && node.Pos() >= fn.Body.Pos() && node.End() <= fn.Body.End() {
			return fn
		}
	}
	return nil
}
func clientKey(fn *ast.FuncDecl, expr ast.Expr) (string, bool) {
	name, ok := sourceSelector(expr)
	if !ok {
		return "", false
	}
	recv, typ := receiverType(fn)
	if recv != "" && strings.HasPrefix(name, recv+".") {
		return typ + strings.TrimPrefix(name, recv), true
	}
	scope := "file"
	if fn != nil {
		scope = fn.Name.Name
		if typ != "" {
			scope = typ + "." + scope
		}
	}
	return scope + "/" + name, true
}
func setBaseBinding(call *ast.CallExpr) baseBinding {
	b := baseBinding{node: call}
	if len(call.Args) != 1 {
		return b
	}
	if key, ok := envKey(call.Args[0]); ok {
		b.key = key
	} else if literal, ok := textArg(call.Args[0]); ok {
		b.literal = literal
	} else if selector, ok := sourceSelector(call.Args[0]); ok {
		b.selector = selector
	}
	return b
}
func baseCall(expr ast.Expr) (*ast.CallExpr, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return call, ok && sel.Sel.Name == "SetBaseURL" && len(call.Args) == 1
}
func mergeBaseBinding(bindings map[string]baseBinding, key string, next baseBinding) {
	if previous, found := bindings[key]; found && (previous.ambiguous || previous.key != next.key || previous.selector != next.selector || previous.literal != next.literal) {
		next = baseBinding{node: next.node, ambiguous: true}
	}
	bindings[key] = next
}
func clientBindings(file *ast.File) map[string]baseBinding {
	bindings := map[string]baseBinding{}
	// A configured client returned in a named struct field is shared by methods
	// of that receiver, independent of the constructor's local variable names.
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		typ, ok := sourceSelector(lit.Type)
		if !ok {
			return true
		}
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			field, ok := kv.Key.(*ast.Ident)
			if !ok {
				return true
			}
			call, ok := baseCall(kv.Value)
			if !ok {
				return true
			}
			mergeBaseBinding(bindings, typ+"."+field.Name, setBaseBinding(call))
		}
		return true
	})
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "SetBaseURL" || len(call.Args) != 1 {
			return true
		}
		// A SetBaseURL call in a named struct field was already recorded
		// under the field identity in the composite-literal pass.
		for _, binding := range bindings {
			if binding.node == call {
				return true
			}
		}
		key, ok := clientKey(enclosingFunc(file, call), sel.X)
		if ok {
			mergeBaseBinding(bindings, key, setBaseBinding(call))
		}
		return true
	})
	return bindings
}
func restyClient(expr ast.Expr) (ast.Expr, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	if sel.Sel.Name == "R" && len(call.Args) == 0 {
		return sel.X, true
	}
	return restyClient(sel.X)
}
