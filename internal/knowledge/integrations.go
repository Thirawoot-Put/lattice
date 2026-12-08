package knowledge

import (
	"go/ast"
	"regexp"
	"strings"
)

var sqlTable = regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE)\s+([a-z_][a-z0-9_.]*)`)

func analyzeIntegrations(file *ast.File, path string, add func(string, ast.Node, map[string]any, string)) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			name := sel.Sel.Name
			if name == "Query" || name == "QueryContext" || name == "Exec" || name == "ExecContext" {
				sql := ""
				literal := false
				for i, arg := range x.Args {
					if i > 1 {
						break
					}
					if v, ok := textArg(arg); ok {
						sql = v
						literal = true
						break
					}
				}
				attrs := map[string]any{"api": name}
				quality := "partial"
				if literal {
					words := strings.Fields(strings.TrimSpace(sql))
					if len(words) > 0 {
						attrs["operation"] = strings.ToUpper(words[0])
					}
					if m := sqlTable.FindStringSubmatch(sql); len(m) > 1 {
						attrs["table"] = m[1]
						if len(words) > 0 && strings.EqualFold(words[0], "SELECT") {
							upper := strings.ToUpper(sql)
							from := strings.Index(upper, " FROM ")
							if from > len("SELECT ") {
								cols := []string{}
								for _, part := range strings.Split(sql[len("SELECT "):from], ",") {
									col := strings.TrimSpace(part)
									if col == "" || strings.ContainsAny(col, " ()*") {
										cols = nil
										break
									}
									cols = append(cols, col)
								}
								if len(cols) > 0 {
									attrs["columns"] = cols
								}
							}
						}
						quality = "known"
					} else {
						attrs["tableKnown"] = false
					}
				} else {
					attrs["sqlKnown"] = false
				}
				add("sql-operation", x, attrs, quality)
			}
			if len(x.Args) >= 2 && (name == "Get" || name == "Set" || name == "Del" || name == "Delete" || name == "Incr" || name == "HGet" || name == "HSet") {
				if _, firstIsString := textArg(x.Args[0]); firstIsString {
					return true
				}
				attrs := map[string]any{"operation": strings.ToUpper(name)}
				quality := "partial"
				if key, ok := textArg(x.Args[1]); ok {
					attrs["keyPattern"] = key
					quality = "known"
				} else {
					attrs["keyKnown"] = false
				}
				add("redis-operation", x, attrs, quality)
			}
			if name == "Getenv" && len(x.Args) == 1 {
				if key, ok := envKey(x); ok {
					add("config-reference", x, map[string]any{"key": key, "role": "general"}, "known")
				}
			}
		case *ast.CompositeLit:
			sel, ok := x.Type.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			direction := ""
			switch sel.Sel.Name {
			case "ReaderConfig":
				direction = "consumer"
			case "WriterConfig", "Message":
				direction = "producer"
			default:
				return true
			}
			topic := ""
			known := false
			for _, el := range x.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := kv.Key.(*ast.Ident)
				if !ok || key.Name != "Topic" {
					continue
				}
				topic, known = textArg(kv.Value)
			}
			attrs := map[string]any{"direction": direction}
			quality := "partial"
			if known {
				attrs["topic"] = topic
				quality = "known"
			} else {
				attrs["topicKnown"] = false
			}
			add("kafka-operation", x, attrs, quality)
		}
		return true
	})
}
