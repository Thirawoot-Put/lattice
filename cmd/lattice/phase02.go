package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func mappings(m project.Manifest) ([]knowledge.Mapping, error) {
	out := []knowledge.Mapping{}
	for _, rel := range m.Mappings {
		item, err := knowledge.LoadMapping(filepath.Join(filepath.Dir(m.Path), rel), m.ProjectID)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		out = append(out, item)
	}
	return out, nil
}
func phase02(op string, rest []string, explicit string, c project.LocalConfig) response {
	m, f := selectProject(c, explicit, op)
	if f != nil {
		return *f
	}
	root := filepath.Dir(m.Path)
	id := ptr(m.ProjectID)
	switch op {
	case "ingest.run":
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "ingest run takes no arguments", id)
		}
		if _, err := storage.Init(m.ProjectID, root); err != nil {
			return failure(op, classify(err, "STORAGE_ERROR"), err.Error(), id)
		}
		snaps, analyzed, reused, acquireFault := acquireSnapshots(m, c)
		if acquireFault != nil {
			return failure(op, acquireFault.Code, acquireFault.Message, id)
		}
		maps, err := mappings(m)
		if err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		pre := storage.View{Observations: []knowledge.Observation{}}
		for _, s := range snaps {
			pre.Observations = append(pre.Observations, s.Observations...)
		}
		if err := storage.ValidateMappings(pre, maps, true); err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		meta, err := viewMetadata(m)
		if err != nil {
			return failure(op, "INVALID_MANIFEST", err.Error(), id)
		}
		result, err := storage.Activate(m.ProjectID, root, snaps, maps, analyzed, reused, meta)
		if err != nil {
			return failure(op, "INGEST_FAILED", err.Error(), id)
		}
		return success(op, id, result, result.Coverage, nil, ptr(result.KnowledgeViewID))
	case "mapping.validate", "mapping.preview", "evidence.submit":
		if len(rest) != 3 {
			return failure(op, "INVALID_ARGUMENT", "requires one mapping file path", id)
		}
		path, err := knowledge.ListedMapping(root, m.Mappings, rest[2])
		if err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		submitted, err := knowledge.LoadMapping(path, m.ProjectID)
		if err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		v, err := storage.Active(m.ProjectID, root)
		if err != nil {
			return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
		}
		maps, err := mappings(m)
		if err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		if err := storage.ValidateMappings(v, maps); err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		if op == "mapping.validate" {
			return success(op, id, submitted, "partial", nil, ptr(v.KnowledgeViewID))
		}
		if op == "mapping.preview" {
			if submitted.Status != "proposed" && submitted.Status != "accepted" {
				return failure(op, "INVALID_MAPPING", "preview requires proposed or accepted mapping", id)
			}
			projected := append([]knowledge.Mapping(nil), maps...)
			for i := range projected {
				if projected[i].ID == submitted.ID {
					projected[i].Status = "accepted"
				}
			}
			if err := storage.ValidateMappings(v, projected); err != nil {
				return failure(op, "INVALID_MAPPING", err.Error(), id)
			}
			subjectID := submitted.ObservationID
			if submitted.SchemaVersion == 2 {
				for _, o := range v.Observations {
					if submitted.AppliesTo(o) {
						subjectID = o.ID
						break
					}
				}
			}
			before := storage.Resolution{}
			for _, r := range v.Resolutions {
				if len(r.ObservationIDs) > 0 && r.ObservationIDs[0] == subjectID {
					before = r
					break
				}
			}
			after := storage.Resolution{}
			for _, r := range storage.Resolve(m.ProjectID, v.KnowledgeViewID, v.Observations, projected) {
				if len(r.ObservationIDs) > 0 && r.ObservationIDs[0] == subjectID {
					after = r
					break
				}
			}
			return success(op, id, map[string]any{"mappingId": submitted.ID, "authoritativePath": path, "activeViewId": v.KnowledgeViewID, "current": before, "projected": after, "wouldChange": before.Status != after.Status || before.TargetID != after.TargetID, "requiresAcceptedSubmission": submitted.Status != "accepted"}, "partial", nil, ptr(v.KnowledgeViewID))
		}
		if submitted.Status != "accepted" {
			return failure(op, "INVALID_MAPPING", "submit requires status: accepted", id)
		}
		for _, resolution := range storage.Resolve(m.ProjectID, v.KnowledgeViewID, v.Observations, maps) {
			if resolution.Status == "conflict" {
				return failure(op, "MAPPING_CONFLICT", "accepted mappings conflict for an observation", id)
			}
		}
		meta, err := viewMetadata(m)
		if err != nil {
			return failure(op, "INVALID_MANIFEST", err.Error(), id)
		}
		result, err := storage.Activate(m.ProjectID, root, storage.SnapshotSet(v), maps, nil, repoIDs(v.RepositorySnapshots), meta)
		if err != nil {
			return failure(op, "INGEST_FAILED", err.Error(), id)
		}
		return success(op, id, result, "partial", nil, ptr(result.KnowledgeViewID))
	case "evidence.list":
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "evidence list takes no arguments", id)
		}
		v, err := storage.Active(m.ProjectID, root)
		if err != nil {
			return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
		}
		requests := []map[string]any{}
		for _, r := range v.Resolutions {
			if r.Status == "resolved" {
				continue
			}
			o, _ := storage.Observation(v, r.ObservationIDs[0])
			if o.EntityType != "http-outbound" {
				continue
			}
			candidates := []string{}
			for _, route := range v.Observations {
				if route.EntityType == "http-route" && route.Attributes["method"] == o.Attributes["method"] && route.Attributes["path"] == o.Attributes["path"] {
					candidates = append(candidates, route.ID)
				}
			}
			sort.Strings(candidates)
			requests = append(requests, map[string]any{"schemaVersion": 1, "id": evidenceID(o.ID), "projectId": m.ProjectID, "kind": "mapping", "subjectId": o.ID, "question": "Which service provides the target for this outbound HTTP call?", "status": "pending", "candidateIds": candidates, "dedupeKey": o.ID})
		}
		return success(op, id, map[string]any{"requests": requests}, "partial", nil, ptr(v.KnowledgeViewID))
	case "evidence.preview", "evidence.submit-batch":
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "command takes no arguments", id)
		}
		v, err := storage.Active(m.ProjectID, root)
		if err != nil {
			return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
		}
		maps, err := mappings(m)
		if err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		if op == "evidence.preview" {
			projected := append([]knowledge.Mapping(nil), maps...)
			invalid := []map[string]string{}
			for i := range projected {
				if projected[i].Status == "proposed" {
					projected[i].Status = "accepted"
				}
				if projected[i].Status == "accepted" {
					if err := storage.ValidateMappings(v, []knowledge.Mapping{projected[i]}); err != nil {
						invalid = append(invalid, map[string]string{"mappingId": projected[i].ID, "reason": err.Error()})
						projected[i].Status = "rejected"
					}
				}
			}
			resolutions := storage.Resolve(m.ProjectID, v.KnowledgeViewID, v.Observations, projected)
			conflicts := []storage.Resolution{}
			for _, resolution := range resolutions {
				if resolution.Status == "conflict" || resolution.Status == "ambiguous" {
					conflicts = append(conflicts, resolution)
				}
			}
			return success(op, id, map[string]any{"schemaVersion": 2, "mappings": maps, "projectedResolutions": resolutions, "invalid": invalid, "conflicts": conflicts, "activeViewId": v.KnowledgeViewID}, "partial", nil, ptr(v.KnowledgeViewID))
		}
		accepted := 0
		for _, mapping := range maps {
			if mapping.Status == "accepted" {
				accepted++
			}
		}
		if accepted == 0 {
			return failure(op, "INVALID_MAPPING", "no accepted mappings to submit", id)
		}
		if err := storage.ValidateMappings(v, maps); err != nil {
			return failure(op, "INVALID_MAPPING", err.Error(), id)
		}
		for _, resolution := range storage.Resolve(m.ProjectID, v.KnowledgeViewID, v.Observations, maps) {
			if resolution.Status == "conflict" {
				return failure(op, "MAPPING_CONFLICT", "accepted mappings conflict for an observation", id)
			}
		}
		meta, err := viewMetadata(m)
		if err != nil {
			return failure(op, "INVALID_MANIFEST", err.Error(), id)
		}
		result, err := storage.Activate(m.ProjectID, root, storage.SnapshotSet(v), maps, nil, repoIDs(v.RepositorySnapshots), meta)
		if err != nil {
			return failure(op, "INGEST_FAILED", err.Error(), id)
		}
		return success(op, id, result, "partial", nil, ptr(result.KnowledgeViewID))
	case "source.show":
		if len(rest) != 3 {
			return failure(op, "INVALID_ARGUMENT", "source show requires observation ID", id)
		}
		v, err := storage.Active(m.ProjectID, root)
		if err != nil {
			return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
		}
		o, ok := storage.Observation(v, rest[2])
		if !ok {
			return failure(op, "OBSERVATION_NOT_FOUND", "observation not in active view", id)
		}
		checkout := c.RepositoryPaths[project.RepositoryKey(m.ProjectID, o.RepositoryID)]
		if checkout == "" {
			return failure(op, "SOURCE_REVISION_UNAVAILABLE", "local checkout unavailable", id)
		}
		ref := o.Provenance[0]
		prefix := o.RepositoryID + "@" + o.SourceRevision + ":"
		if !strings.HasPrefix(ref.Reference, prefix) {
			return failure(op, "SOURCE_EVIDENCE_INVALID", "source reference does not match active pin", id)
		}
		line, err := knowledge.SourceLine(checkout, o.SourceRevision, strings.TrimPrefix(ref.Reference, prefix), ref.Line)
		if err != nil {
			return failure(op, "SOURCE_REVISION_UNAVAILABLE", err.Error(), id)
		}
		return success(op, id, map[string]any{"observation": o, "sourceLine": line}, "partial", nil, ptr(v.KnowledgeViewID))
	case "query.get", "query.forward", "query.reverse", "query.search", "query.impact":
		return queryPhase02(op, rest, m, root)
	}
	return failure(op, "INVALID_ARGUMENT", "unknown Phase 02 command", id)
}
func evidenceID(observationID string) string {
	n, _ := strconv.ParseUint(strings.TrimPrefix(observationID, "obs-"), 16, 64)
	return fmt.Sprintf("EVR-%020d", n)
}
func repoIDs(snaps []storage.Snapshot) []string {
	out := []string{}
	for _, s := range snaps {
		out = append(out, s.RepositoryID)
	}
	return out
}
func queryPhase02(op string, rest []string, m project.Manifest, root string) response {
	id := ptr(m.ProjectID)
	if len(rest) < 3 {
		return failure(op, "INVALID_ARGUMENT", "query requires an ID or search text", id)
	}
	v, err := storage.Active(m.ProjectID, root)
	if err != nil {
		return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
	}
	limit := 100
	depth := 1
	maxNodes := 100
	maxEdges := 100
	timeoutMs := 30000
	for i := 3; i < len(rest); i += 2 {
		if i+1 >= len(rest) {
			return failure(op, "INVALID_ARGUMENT", "option requires integer", id)
		}
		n, e := strconv.Atoi(rest[i+1])
		if e != nil || n < 0 {
			return failure(op, "INVALID_ARGUMENT", "invalid query bound", id)
		}
		switch rest[i] {
		case "--limit":
			if n < 1 || n > 1000 {
				return failure(op, "INVALID_ARGUMENT", "limit outside 1..1000", id)
			}
			limit = n
		case "--max-depth":
			if n > 32 {
				return failure(op, "INVALID_ARGUMENT", "depth exceeds 32", id)
			}
			depth = n
		case "--max-nodes":
			if n < 1 || n > 100000 {
				return failure(op, "INVALID_ARGUMENT", "nodes outside 1..100000", id)
			}
			maxNodes = n
		case "--timeout-ms":
			if n < 1 || n > 300000 {
				return failure(op, "INVALID_ARGUMENT", "timeout outside 1..300000", id)
			}
			timeoutMs = n
		case "--max-edges":
			if n < 1 || n > 10000 {
				return failure(op, "INVALID_ARGUMENT", "edges outside 1..10000", id)
			}
			maxEdges = n
		default:
			return failure(op, "INVALID_ARGUMENT", "unknown query option", id)
		}
	}
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	if op == "query.get" {
		if len(rest) != 3 {
			return failure(op, "INVALID_ARGUMENT", "query get requires one ID", id)
		}
		o, ok := storage.Observation(v, rest[2])
		if !ok {
			return failure("query", "ENTITY_NOT_FOUND", "entity not in active view", id)
		}
		res, has := storage.ResolutionFor(v, o.ID)
		var resolution any = nil
		if has {
			resolution = res
		}
		return success("query", id, map[string]any{"kind": "get", "item": o, "resolution": resolution}, "partial", nil, ptr(v.KnowledgeViewID))
	}
	if op == "query.search" {
		if strings.TrimSpace(rest[2]) == "" {
			return failure("query", "INVALID_ARGUMENT", "search text must not be empty", id)
		}
		if indexed, clipped, e := storage.SearchFTS(root, v.KnowledgeViewID, rest[2], limit, timeoutMs); e == nil {
			unknowns := []string{"FTS5 indexes active observations; unextracted source text is not searchable"}
			if clipped {
				unknowns = append(unknowns, "limit reached")
			}
			r := success("query", id, map[string]any{"kind": "search", "items": indexed}, "partial", unknowns, ptr(v.KnowledgeViewID))
			r.Truncated = clipped
			return r
		} else if e != storage.ErrFTSUnavailable {
			if errors.Is(e, context.DeadlineExceeded) {
				r := success("query", id, map[string]any{"kind": "search", "items": []knowledge.Observation{}}, "partial", []string{"timeoutMs reached"}, ptr(v.KnowledgeViewID))
				r.Truncated = true
				return r
			}
			return failure("query", "SEARCH_FAILED", e.Error(), id)
		}
		items := []knowledge.Observation{}
		q := strings.ToLower(rest[2])
		for _, o := range v.Observations {
			if time.Now().After(deadline) {
				break
			}
			raw := fmt.Sprint(o.Attributes)
			if strings.Contains(strings.ToLower(raw), q) || strings.Contains(strings.ToLower(o.EntityType), q) || strings.Contains(o.ID, q) {
				items = append(items, o)
			}
		}
		truncated := len(items) > limit || time.Now().After(deadline)
		if len(items) > limit {
			items = items[:limit]
		}
		unknowns := []string{"FTS5 unavailable; searched loaded observations only (build with -tags sqlite_fts5 and ingest)"}
		if truncated {
			if time.Now().After(deadline) {
				unknowns = append(unknowns, "timeoutMs reached")
			} else {
				unknowns = append(unknowns, "limit reached")
			}
		}
		r := success("query", id, map[string]any{"kind": "search", "items": items}, "partial", unknowns, ptr(v.KnowledgeViewID))
		r.Truncated = truncated
		return r
	}
	start, ok := storage.Observation(v, rest[2])
	if !ok {
		return failure("query", "ENTITY_NOT_FOUND", "entity not in active view", id)
	}
	if op == "query.impact" {
		nodes, edges, truncated, unknowns := walkGraph(v, start.ID, true, depth, maxNodes, maxEdges, limit, deadline)
		unknowns = append(unknowns, "structural reachability is partial; reasoned effects require separate review")
		result := success("query", id, map[string]any{
			"schemaVersion": 2,
			"kind":          "impact",
			"startId":       start.ID,
			"structural":    map[string]any{"nodes": nodes, "edges": edges, "maxDepth": depth},
			"reasoned":      map[string]any{"status": "not_assessed", "effects": []any{}},
		}, "partial", unknowns, ptr(v.KnowledgeViewID))
		result.Truncated = truncated
		return result
	}
	nodes, edges, truncated, unknowns := walkGraph(v, start.ID, op == "query.reverse", depth, maxNodes, maxEdges, limit, deadline)
	r := success("query", id, map[string]any{"kind": strings.TrimPrefix(op, "query."), "startId": start.ID, "nodes": nodes, "edges": edges, "maxDepth": depth}, "partial", unknowns, ptr(v.KnowledgeViewID))
	r.Truncated = truncated
	return r
}

func digestFiles(root string, paths []string) (string, error) {
	h := sha256.New()
	items := append([]string{}, paths...)
	sort.Strings(items)
	for _, rel := range items {
		body, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return "", err
		}
		h.Write([]byte(rel))
		h.Write([]byte{0})
		h.Write(body)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func viewMetadata(m project.Manifest) (storage.Metadata, error) {
	root := filepath.Dir(m.Path)
	manifest, err := digestFiles(root, []string{filepath.Base(m.Path)})
	if err != nil {
		return storage.Metadata{}, err
	}
	mapping, err := digestFiles(root, m.Mappings)
	if err != nil {
		return storage.Metadata{}, err
	}
	curated, err := digestFiles(root, m.CuratedKnowledge)
	if err != nil {
		return storage.Metadata{}, err
	}
	claims := []knowledge.CuratedClaim{}
	seen := map[string]bool{}
	for _, rel := range m.CuratedKnowledge {
		claim, err := knowledge.LoadCurated(filepath.Join(root, rel), m.ProjectID)
		if err != nil {
			return storage.Metadata{}, fmt.Errorf("%s: %w", rel, err)
		}
		if seen[claim.ID] {
			return storage.Metadata{}, fmt.Errorf("duplicate curated claim ID %s", claim.ID)
		}
		seen[claim.ID] = true
		claims = append(claims, claim)
	}
	return storage.Metadata{ManifestFingerprint: manifest, MappingFingerprint: mapping, CuratedFingerprint: curated, AnalyzerVersion: knowledge.AnalyzerVersion, CuratedClaims: claims}, nil
}
