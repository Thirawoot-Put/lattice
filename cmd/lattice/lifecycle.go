package main

import (
	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
	"path/filepath"
	"sort"
)

type repositoryFreshness struct {
	RepositoryID     string  `json:"repositoryId"`
	DesiredRef       string  `json:"desiredRef"`
	DesiredRevision  *string `json:"desiredRevision"`
	ActiveRevision   string  `json:"activeRevision"`
	Freshness        string  `json:"freshness"`
	RemoteNotChecked bool    `json:"remoteNotChecked"`
}
type knowledgeStatus struct {
	SchemaVersion     int                   `json:"schemaVersion"`
	ProjectID         string                `json:"projectId"`
	KnowledgeViewID   string                `json:"knowledgeViewId"`
	Repositories      []repositoryFreshness `json:"repositories"`
	ManifestFreshness string                `json:"manifestFreshness"`
	MappingFreshness  string                `json:"mappingFreshness"`
	SemanticFreshness string                `json:"semanticFreshness"`
	AnalyzerFreshness string                `json:"analyzerFreshness"`
	RuntimeFreshness  string                `json:"runtimeFreshness"`
	StaleMappings     []string              `json:"staleMappings"`
	Coverage          string                `json:"coverage"`
}

func compared(current, active string) string {
	if active == "" {
		return "unknown"
	}
	if current == active {
		return "current"
	}
	return "stale"
}
func lifecycle(op string, rest []string, explicit string, c project.LocalConfig) response {
	m, f := selectProject(c, explicit, op)
	if f != nil {
		return *f
	}
	id := ptr(m.ProjectID)
	root := filepath.Dir(m.Path)
	if len(rest) != 2 {
		return failure(op, "INVALID_ARGUMENT", "command takes no arguments", id)
	}
	if op == "storage.recover" {
		result, err := storage.Recover(m.ProjectID, root)
		if err != nil {
			return failure(op, classify(err, "STORAGE_ERROR"), err.Error(), id)
		}
		return success(op, id, result, "partial", nil, result.KnowledgeViewID)
	}
	if op != "knowledge.status" {
		return failure(op, "INVALID_ARGUMENT", "unknown lifecycle command", id)
	}
	v, err := storage.Active(m.ProjectID, root)
	if err != nil {
		return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), id)
	}
	current, err := viewMetadata(m)
	if err != nil {
		return failure(op, "INVALID_MANIFEST", err.Error(), id)
	}
	byRepo := map[string]string{}
	for _, s := range v.RepositorySnapshots {
		byRepo[s.RepositoryID] = s.SourceRevision
	}
	repos := []repositoryFreshness{}
	unknowns := []string{}
	for _, r := range m.Repositories {
		entry := repositoryFreshness{RepositoryID: r.ID, DesiredRef: r.DesiredRef, ActiveRevision: byRepo[r.ID], Freshness: "unavailable", RemoteNotChecked: true}
		checkout := c.RepositoryPaths[project.RepositoryKey(m.ProjectID, r.ID)]
		if checkout != "" {
			if sha, err := project.ResolveRevision(checkout, r.DesiredRef); err == nil {
				entry.DesiredRevision = ptr(sha)
				entry.Freshness = "stale"
				if sha == entry.ActiveRevision {
					entry.Freshness = "current"
				}
			} else {
				unknowns = append(unknowns, r.ID+": "+err.Error())
			}
		} else {
			unknowns = append(unknowns, r.ID+": local checkout not registered")
		}
		repos = append(repos, entry)
	}
	maps, err := mappings(m)
	if err != nil {
		return failure(op, "INVALID_MAPPING", err.Error(), id)
	}
	stale := []string{}
	for _, mapping := range maps {
		if mapping.Status == "accepted" {
			applies := false
			for _, o := range v.Observations {
				if mapping.AppliesTo(o) {
					applies = true
					break
				}
			}
			if !applies {
				stale = append(stale, mapping.ID)
			}
		}
	}
	sort.Strings(stale)
	semantic := "not_indexed"
	if len(m.CuratedKnowledge) > 0 {
		semantic = compared(current.CuratedFingerprint, v.Metadata.CuratedFingerprint)
		for _, claim := range v.CuratedClaims {
			if len(claimStaleness(v, claim)) > 0 {
				semantic = "stale"
				break
			}
		}
	}
	status := knowledgeStatus{1, m.ProjectID, v.KnowledgeViewID, repos, compared(current.ManifestFingerprint, v.Metadata.ManifestFingerprint), compared(current.MappingFingerprint, v.Metadata.MappingFingerprint), semantic, compared(knowledge.AnalyzerVersion, v.Metadata.AnalyzerVersion), "not_checked", stale, "partial"}
	if len(stale) > 0 {
		unknowns = append(unknowns, "accepted mappings refer to older observations")
	}
	return success(op, id, status, "partial", unknowns, ptr(v.KnowledgeViewID))
}
