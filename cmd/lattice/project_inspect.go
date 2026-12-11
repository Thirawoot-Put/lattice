package main

import (
	"lattice/internal/project"
	"lattice/internal/storage"
	"path/filepath"
)

func projectInspect(rest []string, explicit, configPath string, c project.LocalConfig) response {
	op := "project.inspect"
	if len(rest) != 2 {
		return failure(op, "INVALID_ARGUMENT", "project inspect takes no arguments", nil)
	}
	m, f := selectProject(c, explicit, op)
	if f != nil {
		return *f
	}
	root := filepath.Dir(m.Path)
	selection := "active"
	if explicit != "" {
		selection = "explicit"
	}
	paths := func(entries []string) []string {
		out := []string{}
		for _, rel := range entries {
			out = append(out, filepath.Join(root, rel))
		}
		return out
	}
	repositories := []map[string]any{}
	for _, r := range m.Repositories {
		checkout := c.RepositoryPaths[project.RepositoryKey(m.ProjectID, r.ID)]
		repositories = append(repositories, map[string]any{"repositoryId": r.ID, "checkoutPath": checkout, "desiredRef": r.DesiredRef})
	}
	var view *string
	if info, err := storage.ReadInfo(m.ProjectID, root); err == nil {
		view = info.KnowledgeViewID
	}
	return success(op, ptr(m.ProjectID), map[string]any{
		"schemaVersion":   2,
		"projectId":       m.ProjectID,
		"environment":     m.Environment,
		"selection":       selection,
		"configPath":      configPath,
		"manifestPath":    m.Path,
		"projectRoot":     root,
		"mappingPaths":    paths(m.Mappings),
		"curatedPaths":    paths(m.CuratedKnowledge),
		"extensionPaths":  paths(m.Extensions),
		"repositories":    repositories,
		"knowledgeViewId": view,
	}, "partial", nil, view)
}
