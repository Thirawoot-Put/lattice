package main

import (
	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
	"path/filepath"
)

func claimStaleness(v storage.View, claim knowledge.CuratedClaim) []string {
	reasons := []string{}
	active := map[string]string{}
	for _, snapshot := range v.RepositorySnapshots {
		active[snapshot.RepositoryID] = snapshot.SourceRevision
	}
	for _, ref := range claim.SourceRefs {
		if active[ref.RepositoryID] != ref.SourceRevision {
			reasons = append(reasons, "source revision changed: "+ref.RepositoryID)
			continue
		}
		found := false
		for _, o := range v.Observations {
			if o.RepositoryID == ref.RepositoryID && o.SourceRevision == ref.SourceRevision && o.LogicalID == ref.LogicalID {
				found = true
				break
			}
		}
		if !found {
			reasons = append(reasons, "source logical entity unavailable: "+ref.LogicalID)
		}
	}
	return reasons
}

func semanticList(rest []string, explicit string, c project.LocalConfig) response {
	op := "semantic.list"
	if len(rest) != 2 {
		return failure(op, "INVALID_ARGUMENT", "semantic list takes no arguments", nil)
	}
	m, f := selectProject(c, explicit, op)
	if f != nil {
		return *f
	}
	id := ptr(m.ProjectID)
	v, err := storage.Active(m.ProjectID, filepath.Dir(m.Path))
	if err != nil {
		return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
	}
	maps, err := mappings(m)
	if err != nil {
		return failure(op, "INVALID_MAPPING", err.Error(), id)
	}
	current, err := viewMetadata(m)
	if err != nil {
		return failure(op, "INVALID_MANIFEST", err.Error(), id)
	}
	accepted := map[string]bool{}
	for _, mapping := range maps {
		if mapping.Status == "accepted" {
			accepted[mapping.ID] = true
		}
	}
	claims := []map[string]any{}
	for _, claim := range v.CuratedClaims {
		reasons := claimStaleness(v, claim)
		if current.CuratedFingerprint != v.Metadata.CuratedFingerprint {
			reasons = append(reasons, "curated file changed since active view")
		}
		if len(claim.MappingIDs) > 0 && current.MappingFingerprint != v.Metadata.MappingFingerprint {
			reasons = append(reasons, "mapping file changed since active view")
		}
		for _, mappingID := range claim.MappingIDs {
			if !accepted[mappingID] {
				reasons = append(reasons, "accepted mapping unavailable: "+mappingID)
			}
		}
		freshness := "current"
		if len(reasons) > 0 {
			freshness = "stale"
		}
		claims = append(claims, map[string]any{"claim": claim, "freshness": freshness, "staleReasons": reasons})
	}
	return success(op, id, map[string]any{"claims": claims}, "partial", nil, ptr(v.KnowledgeViewID))
}
