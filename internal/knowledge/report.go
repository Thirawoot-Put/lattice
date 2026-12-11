package knowledge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Report extraction is deliberately bounded and source-only. It never runs Python,
// SQL, Glue, or a provider. Unsupported expressions remain partial observations.
var (
	reportSQL     = regexp.MustCompile("(?is)^\\s*SELECT\\s+(.+?)\\s+FROM\\s+([a-z_][a-z0-9_.]*)\\b(.*)$")
	directColumn  = regexp.MustCompile("(?i)^([a-z_][a-z0-9_]*(?:\\.[a-z_][a-z0-9_]*)?)(?:\\s+(?:AS\\s+)?([a-z_][a-z0-9_]*))?$")
	castColumn    = regexp.MustCompile("(?i)^CAST\\s*\\(\\s*([a-z_][a-z0-9_]*(?:\\.[a-z_][a-z0-9_]*)?)\\s+AS\\s+([a-z_][a-z0-9_]*)\\s*\\)\\s+AS\\s+([a-z_][a-z0-9_]*)$")
	aliasColumn   = regexp.MustCompile("(?i)\\s+AS\\s+([a-z_][a-z0-9_]*)$")
	pythonSQL     = regexp.MustCompile("(?s)\\.sql\\s*\\(\\s*(?:\"\"\"(.*?)\"\"\"|'''(.*?)'''|\"([^\"\\n]*)\"|'([^'\\n]*)')\\s*\\)")
	pythonCall    = regexp.MustCompile("\\.sql\\s*\\(")
	readCall      = regexp.MustCompile("(?:read_postgresql_jdbc|read_rds_postgresql|safe_read_parquet)\\s*\\(")
	reportIDClean = regexp.MustCompile("[^a-z0-9._-]+")
)

func reportID(file string) string {
	parts := strings.Split(file, "/")
	id := strings.TrimSuffix(strings.TrimPrefix(file, "reports/"), path.Ext(file))
	if len(parts) > 1 && strings.HasPrefix(parts[0], "glue-job") {
		id = parts[0]
	}
	id = strings.ReplaceAll(id, "/", "-")
	id = reportIDClean.ReplaceAllString(strings.ToLower(id), "-")
	id = strings.Trim(id, "-.")
	if id == "" {
		return "unnamed"
	}
	return id
}

func splitProjection(raw string) []string {
	var parts []string
	depth := 0
	start := 0
	for i, r := range raw {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(raw[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(raw[start:]))
	return parts
}

func sourceColumn(expr string) (column, output, transform string, ok bool) {
	if m := directColumn.FindStringSubmatch(strings.TrimSpace(expr)); m != nil {
		column = strings.ToLower(m[1])
		output = strings.ToLower(m[2])
		if output == "" {
			output = column[strings.LastIndex(column, ".")+1:]
		}
		if output != column[strings.LastIndex(column, ".")+1:] {
			transform = "rename"
		} else {
			transform = "identity"
		}
		return column, output, transform, true
	}
	if m := castColumn.FindStringSubmatch(strings.TrimSpace(expr)); m != nil {
		return strings.ToLower(m[1]), strings.ToLower(m[3]), "cast:" + strings.ToLower(m[2]), true
	}
	if m := aliasColumn.FindStringSubmatch(expr); m != nil {
		return "", strings.ToLower(m[1]), "unsupported-expression", false
	}
	return "", "", "unsupported-expression", false
}

func AnalyzeReport(projectID string, s Source) ([]Observation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	raw, err := git(ctx, s.Checkout, "ls-tree", "-r", "--name-only", "-z", s.Revision)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for _, b := range bytes.Split(raw, []byte{0}) {
		if len(b) == 0 {
			continue
		}
		p := string(b)
		if strings.HasSuffix(p, ".sql") || (s.Language == "python" && (strings.HasSuffix(p, ".py") || strings.HasSuffix(p, ".json"))) {
			paths = append(paths, p)
		}
	}
	if len(paths) > 10000 {
		return nil, fmt.Errorf("report source file limit exceeded")
	}
	sort.Strings(paths)
	out := []Observation{}
	defined := map[string]bool{}
	add := func(kind, file string, line, ordinal int, attrs map[string]any, quality string) Observation {
		if line < 1 {
			line = 1
		}
		key := kind + ":" + file + ":" + strconv.Itoa(line) + ":" + strconv.Itoa(ordinal)
		id := stable("obs-", projectID, s.RepositoryID, AnalyzerVersion, s.Revision, s.Profile, key)
		lid := stable("ent-", projectID, s.RepositoryID, key)
		if identity, ok := attrs["identityKey"].(string); ok {
			lid = stable("ent-", projectID, identity)
			delete(attrs, "identityKey")
		}
		o := Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, kind, lid, attrs, []Provenance{{"source", s.RepositoryID + "@" + s.Revision + ":" + file, line}}, quality}
		out = append(out, o)
		return o
	}
	define := func(id, file string, line int, metadata map[string]any) {
		if defined[id] {
			return
		}
		defined[id] = true
		attrs := map[string]any{"reportId": id, "identityKey": "report:" + s.RepositoryID + ":" + id, "sourceKind": s.Language}
		for k, v := range metadata {
			attrs[k] = v
		}
		add("report-definition", file, line, 0, attrs, "partial")
	}
	parseSQL := func(file string, line int, id, statement string, ordinal int) {
		m := reportSQL.FindStringSubmatch(strings.TrimSpace(statement))
		attrs := map[string]any{"reportId": id, "sqlKnown": true, "statementOrdinal": ordinal}
		if m == nil {
			attrs["reason"] = "unsupported or non-SELECT SQL"
			add("report-query", file, line, ordinal, attrs, "unsupported")
			return
		}
		table := strings.ToLower(m[2])
		attrs["table"] = table
		join := regexp.MustCompile("(?i)\\bJOIN\\b").MatchString(m[3])
		if join {
			attrs["reason"] = "JOIN source disambiguation unsupported"
		}
		quality := "known"
		if join {
			quality = "partial"
		}
		add("report-query", file, line, ordinal, attrs, quality)
		add("datasource-table", file, line, ordinal, map[string]any{"table": table, "reportId": id, "physicalBinding": "unknown", "identityKey": "table:" + table}, "partial")
		projections := splitProjection(m[1])
		if len(projections) > 128 {
			projections = projections[:128]
			add("report-query", file, line, ordinal+10000, map[string]any{"reportId": id, "reason": "projection limit exceeded", "sqlKnown": true}, "partial")
		}
		for i, projection := range projections {
			fieldLine := line
			if strings.HasSuffix(file, ".sql") {
				if offset := strings.Index(statement, projection); offset >= 0 {
					fieldLine += strings.Count(statement[:offset], "\n")
				}
			}
			column, output, transform, supported := sourceColumn(projection)
			if output == "" {
				output = fmt.Sprintf("expression-%d", i+1)
			}
			digest := sha256.Sum256([]byte(projection))
			fieldAttrs := map[string]any{"reportId": id, "field": output, "table": table, "expressionSha256": hex.EncodeToString(digest[:]), "transformation": transform, "sourcePath": file, "identityKey": "report-field:" + s.RepositoryID + ":" + id + ":" + output}
			fieldQuality := "partial"
			if supported && !join {
				sourceName := column[strings.LastIndex(column, ".")+1:]
				col := add("datasource-column", file, fieldLine, ordinal*1000+i+1, map[string]any{"table": table, "column": sourceName, "reportId": id, "physicalBinding": "unknown", "identityKey": "column:" + table + ":" + sourceName}, "partial")
				fieldAttrs["sourceColumn"] = sourceName
				fieldAttrs["sourceObservationId"] = col.ID
				fieldQuality = "known"
			} else {
				fieldAttrs["lineageUnknown"] = true
			}
			add("report-field", file, fieldLine, ordinal*1000+i+1, fieldAttrs, fieldQuality)
		}
	}
	for _, p := range paths {
		content, err := git(ctx, s.Checkout, "show", s.Revision+":"+p)
		if err != nil {
			return nil, err
		}
		if len(content) > 4<<20 {
			return nil, fmt.Errorf("%s exceeds 4 MiB", p)
		}
		id := reportID(p)
		switch {
		case strings.HasSuffix(p, ".sql"):
			define(id, p, 1, nil)
			parseSQL(p, 1, id, string(content), 1)
		case strings.HasSuffix(p, ".py"):
			if !strings.HasPrefix(p, "glue-job") && !strings.HasPrefix(p, "reports/") {
				continue
			}
			define(id, p, 1, nil)
			text := string(content)
			matches := pythonSQL.FindAllStringSubmatchIndex(text, -1)
			for i, match := range matches {
				var statement string
				for group := 2; group < len(match); group += 2 {
					if match[group] >= 0 {
						statement = text[match[group]:match[group+1]]
						break
					}
				}
				line := bytes.Count(content[:match[0]], []byte{'\n'}) + 1
				parseSQL(p, line, id, statement, i+1)
			}
			if len(pythonCall.FindAllStringIndex(text, -1)) > len(matches) {
				add("report-query", p, 1, len(matches)+1, map[string]any{"reportId": id, "sqlKnown": false, "reason": "dynamic Python SQL"}, "partial")
			}
			if readCall.Match(content) {
				add("report-source", p, 1, 0, map[string]any{"reportId": id, "reason": "Glue or Python read call; resource binding unknown"}, "partial")
			}
		case strings.HasSuffix(p, ".json") && strings.Contains(p, "/config/"):
			var config struct {
				JobConfig struct {
					Name string `json:"name"`
				} `json:"jobConfig"`
			}
			if err := json.Unmarshal(content, &config); err != nil {
				add("report-metadata", p, 1, 0, map[string]any{"reportId": id, "reason": "invalid Glue config JSON"}, "unsupported")
				continue
			}
			if config.JobConfig.Name != "" {
				define(id, p, 1, map[string]any{"jobName": config.JobConfig.Name})
				add("report-metadata", p, 1, 0, map[string]any{"reportId": id, "jobName": config.JobConfig.Name}, "known")
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
