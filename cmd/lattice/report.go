package main

import (
	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func reportCommand(op string, rest []string, explicit string, c project.LocalConfig) response {
	m, f := selectProject(c, explicit, op)
	if f != nil {
		return *f
	}
	id := ptr(m.ProjectID)
	v, err := storage.Active(m.ProjectID, filepath.Dir(m.Path))
	if err != nil {
		return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
	}
	limit := 100
	column := ""
	for i := 3; i < len(rest); i += 2 {
		if i+1 >= len(rest) {
			return failure(op, "INVALID_ARGUMENT", "report option requires a value", id)
		}
		switch rest[i] {
		case "--limit":
			n, err := strconv.Atoi(rest[i+1])
			if err != nil || n < 1 || n > 1000 {
				return failure(op, "INVALID_ARGUMENT", "limit outside 1..1000", id)
			}
			limit = n
		case "--column":
			if op != "report.impact" || strings.TrimSpace(rest[i+1]) == "" {
				return failure(op, "INVALID_ARGUMENT", "column is only valid for report impact", id)
			}
			column = strings.ToLower(rest[i+1])
		default:
			return failure(op, "INVALID_ARGUMENT", "unknown report option", id)
		}
	}
	definitions := []knowledge.Observation{}
	for _, o := range v.Observations {
		if o.EntityType == "report-definition" {
			definitions = append(definitions, o)
		}
	}
	if op == "report.list" {
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "report list takes no arguments", id)
		}
		return success(op, id, map[string]any{"schemaVersion": 1, "kind": "list", "reports": definitions}, "partial", []string{"report discovery covers supported static SQL and Python/Glue paths only"}, ptr(v.KnowledgeViewID))
	}
	if len(rest) < 3 || strings.TrimSpace(rest[2]) == "" {
		return failure(op, "INVALID_ARGUMENT", "report ID or datasource table required", id)
	}
	if op == "report.trace" {
		var selected *knowledge.Observation
		for i := range definitions {
			o := &definitions[i]
			qualified := o.RepositoryID + "/" + o.Attributes["reportId"].(string)
			if rest[2] != qualified && rest[2] != o.Attributes["reportId"] {
				continue
			}
			if selected != nil {
				return failure(op, "AMBIGUOUS_REPORT", "report ID occurs in multiple repositories; use repositoryId/reportId", id)
			}
			selected = o
		}
		if selected == nil {
			return failure(op, "REPORT_NOT_FOUND", "report is not in the active view", id)
		}
		fields := []map[string]any{}
		queries := []knowledge.Observation{}
		metadata := []knowledge.Observation{}
		curated := []map[string]any{}
		unknowns := []string{"physical datasource binding and runtime execution have not been verified"}
		logical := map[string]bool{selected.LogicalID: true}
		for _, o := range v.Observations {
			if o.RepositoryID != selected.RepositoryID || o.Attributes["reportId"] != selected.Attributes["reportId"] {
				continue
			}
			switch o.EntityType {
			case "report-query", "report-source":
				queries = append(queries, o)
				if o.Quality != "known" {
					unknowns = append(unknowns, o.ID+": "+o.Attributes["reason"].(string))
				}
			case "report-metadata":
				metadata = append(metadata, o)
			case "report-field":
				logical[o.LogicalID] = true
				res, _ := storage.ResolutionFor(v, o.ID)
				var source any
				if res.Status == "resolved" {
					if src, ok := storage.Observation(v, res.TargetID); ok {
						source = src
					}
				} else {
					unknowns = append(unknowns, o.ID+": "+res.Reason)
				}
				fields = append(fields, map[string]any{"field": o, "resolution": res, "source": source})
			}
		}
		curatedDigest, curatedErr := digestFiles(filepath.Dir(m.Path), m.CuratedKnowledge)
		mappingDigest, mappingErr := digestFiles(filepath.Dir(m.Path), m.Mappings)
		for _, claim := range v.CuratedClaims {
			linked := false
			for _, ref := range claim.SourceRefs {
				if ref.RepositoryID == selected.RepositoryID && logical[ref.LogicalID] {
					linked = true
				}
			}
			if !linked {
				continue
			}
			reasons := claimStaleness(v, claim)
			if curatedErr != nil || curatedDigest != v.Metadata.CuratedFingerprint {
				reasons = append(reasons, "curated file changed since active view")
			}
			if len(claim.MappingIDs) > 0 && (mappingErr != nil || mappingDigest != v.Metadata.MappingFingerprint) {
				reasons = append(reasons, "mapping file changed since active view")
			}
			freshness := "current"
			if len(reasons) > 0 {
				freshness = "stale"
				unknowns = append(unknowns, "curated claim "+claim.ID+" is stale")
			}
			curated = append(curated, map[string]any{"claim": claim, "freshness": freshness, "staleReasons": reasons})
		}
		if len(fields) == 0 {
			unknowns = append(unknowns, "no supported output-field projection was extracted")
		}
		clipped := len(fields) > limit
		if clipped {
			fields = fields[:limit]
			unknowns = append(unknowns, "limit reached")
		}
		r := success(op, id, map[string]any{"schemaVersion": 1, "kind": "trace", "report": selected, "fields": fields, "queries": queries, "metadata": metadata, "curatedClaims": curated}, "partial", unknowns, ptr(v.KnowledgeViewID))
		r.Truncated = clipped
		return r
	}
	if op != "report.impact" {
		return failure(op, "INVALID_ARGUMENT", "unknown report operation", id)
	}
	table := strings.ToLower(rest[2])
	candidates := []map[string]any{}
	unknowns := []string{"shared logical table name is a structural candidate; physical datasource and regulatory correctness are unverified"}
	seen := map[string]bool{}
	for _, o := range v.Observations {
		if o.EntityType != "report-field" || o.Attributes["table"] != table {
			continue
		}
		sourceColumn, _ := o.Attributes["sourceColumn"].(string)
		res, _ := storage.ResolutionFor(v, o.ID)
		if res.Status != "resolved" {
			if column == "" || sourceColumn == column || sourceColumn == "" {
				message := o.ID + ": output lineage unresolved"
				if column != "" {
					message += "; dependency on " + table + "." + column + " cannot be excluded"
				}
				unknowns = append(unknowns, message)
			}
			continue
		}
		if column != "" && sourceColumn != column {
			continue
		}
		key := o.RepositoryID + "/" + o.Attributes["reportId"].(string) + "/" + o.Attributes["field"].(string)
		if seen[key] {
			continue
		}
		seen[key] = true
		source, ok := storage.Observation(v, res.TargetID)
		if !ok {
			continue
		}
		candidates = append(candidates, map[string]any{"field": o, "source": source, "resolution": res})
	}
	sort.Slice(candidates, func(i, j int) bool {
		a := candidates[i]["field"].(knowledge.Observation)
		b := candidates[j]["field"].(knowledge.Observation)
		return a.ID < b.ID
	})
	clipped := len(candidates) > limit
	if clipped {
		candidates = candidates[:limit]
		unknowns = append(unknowns, "limit reached")
	}
	returnResult := success(op, id, map[string]any{"schemaVersion": 1, "kind": "impact", "table": table, "column": column, "candidateFields": candidates, "reasoned": map[string]any{"status": "not_assessed", "effects": []any{}}}, "partial", unknowns, ptr(v.KnowledgeViewID))
	returnResult.Truncated = clipped
	return returnResult
}
