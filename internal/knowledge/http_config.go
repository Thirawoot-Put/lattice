package knowledge

import (
	"go/ast"
	"go/token"
	"reflect"
	"strconv"
	"strings"
)

// selectorEnvironmentKey follows literal envPrefix/env struct tags within one
// unambiguous local package. It does not read environment values.
func selectorEnvironmentKey(files []parsedGoFile, source parsedGoFile, node ast.Node, selector, modulePath string) string {
	parts := strings.Split(selector, ".")
	if len(parts) < 2 {
		return ""
	}
	fn := enclosingFunc(source.file, node)
	if fn == nil || fn.Type.Params == nil {
		return ""
	}
	packageName, typeName := "", ""
	for _, field := range fn.Type.Params.List {
		found := false
		for _, name := range field.Names {
			if name.Name == parts[0] {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		typ := field.Type
		if ptr, ok := typ.(*ast.StarExpr); ok {
			typ = ptr.X
		}
		switch x := typ.(type) {
		case *ast.SelectorExpr:
			packageName, _ = sourceSelector(x.X)
			typeName = x.Sel.Name
		case *ast.Ident:
			packageName = source.file.Name.Name
			typeName = x.Name
		}
		break
	}
	if typeName == "" {
		return ""
	}
	dirs := map[string]bool{}
	for _, f := range files {
		if f.file.Name.Name != packageName {
			continue
		}
		for _, decl := range f.file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range group.Specs {
				item, ok := spec.(*ast.TypeSpec)
				if ok && item.Name.Name == typeName {
					dirs[sourcePackagePath(f.path)] = true
				}
			}
		}
	}
	if len(dirs) != 1 {
		return ""
	}
	directory := ""
	for dir := range dirs {
		directory = dir
	}
	if source.file.Name.Name != packageName {
		expected := modulePath + "/" + directory
		found := false
		for _, item := range source.file.Imports {
			path, err := strconv.Unquote(item.Path.Value)
			if err != nil {
				continue
			}
			alias := path[strings.LastIndex(path, "/")+1:]
			if item.Name != nil {
				alias = item.Name.Name
			}
			if alias == packageName && modulePath != "" && path == expected {
				found = true
				break
			}
		}
		if !found {
			return ""
		}
	}
	structs := map[string]*ast.StructType{}
	for _, f := range files {
		if sourcePackagePath(f.path) != directory || f.file.Name.Name != packageName {
			continue
		}
		for _, decl := range f.file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range group.Specs {
				item, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if st, ok := item.Type.(*ast.StructType); ok {
					structs[item.Name.Name] = st
				}
			}
		}
	}
	prefix := ""
	for i, name := range parts[1:] {
		st := structs[typeName]
		if st == nil {
			return ""
		}
		var selected *ast.Field
		for _, field := range st.Fields.List {
			for _, fieldName := range field.Names {
				if fieldName.Name == name {
					selected = field
					break
				}
			}
			if selected != nil {
				break
			}
		}
		if selected == nil {
			return ""
		}
		if selected.Tag != nil {
			raw, err := strconv.Unquote(selected.Tag.Value)
			if err != nil {
				return ""
			}
			tag := reflect.StructTag(raw)
			prefix += tag.Get("envPrefix")
			if env := strings.Split(tag.Get("env"), ",")[0]; env != "" {
				if i == len(parts)-2 {
					return prefix + env
				}
				return ""
			}
		}
		ident, ok := selected.Type.(*ast.Ident)
		if !ok {
			return ""
		}
		typeName = ident.Name
	}
	return ""
}

func logicalConfigReference(file *ast.File, node ast.Node, selector string) string {
	parts := strings.Split(selector, ".")
	if len(parts) < 2 {
		return selector
	}
	fn := enclosingFunc(file, node)
	if fn == nil || fn.Type.Params == nil {
		return selector
	}
	for _, field := range fn.Type.Params.List {
		for _, name := range field.Names {
			if name.Name == parts[0] {
				return strings.Join(parts[1:], ".")
			}
		}
	}
	return selector
}
