package knowledge

import (
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
)

// diagnosticCall extracts only source-authored message templates from supported
// Go error and log calls. Runtime arguments are never evaluated or persisted.
func diagnosticCall(call *ast.CallExpr, imports map[string]string) (map[string]any, string, bool) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return nil, "", false
	}
	receiver, ok := selector.X.(*ast.Ident)
	if !ok {
		return nil, "", false
	}
	owner := imports[receiver.Name]
	method := selector.Sel.Name
	kind := ""
	messageIndex := 0
	qualified := receiver.Name + "." + method
	switch {
	case owner == "errors" && method == "New":
		kind = "error"
	case owner == "fmt" && method == "Errorf":
		kind = "error"
	case owner != "" && strings.Contains(strings.ToLower(path.Base(owner)), "err") && (method == "New" || method == "Wrap" || method == "Errorf"):
		kind = "error"
		if method == "Wrap" {
			messageIndex = -1
			for i, arg := range call.Args {
				if literal, ok := arg.(*ast.BasicLit); ok && literal.Kind == token.STRING {
					messageIndex = i
					break
				}
			}
		}
	case owner == "log" && (method == "Print" || method == "Printf" || method == "Println" || method == "Fatal" || method == "Fatalf" || method == "Panic" || method == "Panicf"):
		kind = "log"
	case owner == "log/slog" && (method == "Debug" || method == "Info" || method == "Warn" || method == "Error"):
		kind = "log"
	case owner == "" && (receiver.Name == "logger" || receiver.Name == "log") && (method == "Debug" || method == "Info" || method == "Warn" || method == "Error" || method == "Debugf" || method == "Infof" || method == "Warnf" || method == "Errorf"):
		kind = "log"
	default:
		return nil, "", false
	}
	attrs := map[string]any{"diagnosticKind": kind, "call": qualified, "messageKnown": false}
	quality := "partial"
	if messageIndex >= 0 && messageIndex < len(call.Args) {
		literal, ok := call.Args[messageIndex].(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			attrs["reason"] = "dynamic, long or sensitive message template omitted"
			return attrs, quality, true
		}
		message, err := strconv.Unquote(literal.Value)
		if err == nil {
			message = strings.TrimSpace(message)
			lower := strings.ToLower(message)
			if message != "" && len(message) <= 256 && !strings.Contains(lower, "password=") && !strings.Contains(lower, "token=") && !strings.Contains(lower, "secret=") {
				attrs["messageTemplate"] = message
				attrs["messageKnown"] = true
				if len(call.Args) == 1 && !strings.Contains(message, "%") && owner != "" {
					quality = "known"
				}
			}
		}
	}
	if attrs["messageKnown"] == false {
		attrs["reason"] = "dynamic, long or sensitive message template omitted"
	}
	return attrs, quality, true
}

func diagnosticImports(file *ast.File) map[string]string {
	imports := map[string]string{}
	for _, item := range file.Imports {
		importPath, err := strconv.Unquote(item.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(importPath)
		if item.Name != nil {
			name = item.Name.Name
		}
		if name != "_" && name != "." {
			imports[name] = importPath
		}
	}
	return imports
}
