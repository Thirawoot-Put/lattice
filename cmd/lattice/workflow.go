package main

import (
	"context"
	"encoding/json"
	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
	"lattice/internal/tooling"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"time"
)

type hypothesis struct {
	ID               string   `json:"id"`
	Claim            string   `json:"claim"`
	SupportingIDs    []string `json:"supportingIds"`
	ContradictingIDs []string `json:"contradictingIds"`
}

func repoWorktree(path string) map[string]any {
	if path == "" {
		return map[string]any{"available": false, "reason": "checkout not registered"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "git", "-C", path, "status", "--porcelain", "--untracked-files=normal").Output()
	if err != nil {
		return map[string]any{"available": false, "reason": "Git status unavailable"}
	}
	return map[string]any{"available": true, "dirty": len(output) > 0}
}

func workflow(op string, rest []string, explicit string, c project.LocalConfig) response {
	if op != "workflow.context" || len(rest) != 4 {
		return failure(op, "INVALID_ARGUMENT", "workflow context requires kind and observation ID", nil)
	}
	kind := rest[2]
	if kind != "qa" && kind != "debug" && kind != "impact" && kind != "plan" {
		return failure(op, "INVALID_ARGUMENT", "unsupported workflow kind", nil)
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
	focus, ok := storage.Observation(v, rest[3])
	if !ok {
		return failure(op, "ENTITY_NOT_FOUND", "focus observation not in active view", id)
	}
	deadline := time.Now().Add(5 * time.Second)
	forwardNodes, forwardEdges, forwardTruncated, forwardUnknowns := walkGraph(v, focus.ID, false, 2, 50, 50, 50, deadline)
	reverseNodes, reverseEdges, reverseTruncated, reverseUnknowns := walkGraph(v, focus.ID, true, 2, 50, 50, 50, deadline)
	seen := map[string]bool{}
	observations := []knowledge.Observation{}
	for _, o := range append(forwardNodes, reverseNodes...) {
		if !seen[o.ID] {
			seen[o.ID] = true
			observations = append(observations, o)
		}
	}
	sort.Slice(observations, func(i, j int) bool { return observations[i].ID < observations[j].ID })
	unknowns := append(forwardUnknowns, reverseUnknowns...)
	unknowns = append(unknowns, "source analysis and graph coverage are partial", "runtime state has not been checked")
	claims := []map[string]any{}
	for _, claim := range v.CuratedClaims {
		reasons := claimStaleness(v, claim)
		claims = append(claims, map[string]any{"claim": claim, "staleReasons": reasons})
	}
	registry, err := tooling.LoadRegistry(filepath.Dir(m.Path), m.Extensions)
	if err != nil {
		return failure(op, "INVALID_TOOL_REGISTRY", err.Error(), id)
	}
	tools := []tooling.Availability{}
	for _, descriptor := range registry.Tools {
		tools = append(tools, tooling.Inspect(descriptor))
	}
	repositories := []map[string]any{}
	for _, snapshot := range v.RepositorySnapshots {
		repositories = append(repositories, map[string]any{
			"repositoryId":   snapshot.RepositoryID,
			"sourceRevision": snapshot.SourceRevision,
			"snapshotId":     snapshot.ID,
			"worktree":       repoWorktree(c.RepositoryPaths[project.RepositoryKey(m.ProjectID, snapshot.RepositoryID)]),
		})
	}
	instructions := []string{}
	for _, extension := range m.Extensions {
		if filepath.Ext(extension) == ".md" {
			instructions = append(instructions, filepath.Join(filepath.Dir(m.Path), extension))
		}
	}
	data := map[string]any{
		"schemaVersion":           1,
		"kind":                    kind,
		"projectId":               m.ProjectID,
		"knowledgeViewId":         v.KnowledgeViewID,
		"manifestPath":            m.Path,
		"focus":                   focus,
		"observations":            observations,
		"forwardEdges":            forwardEdges,
		"reverseEdges":            reverseEdges,
		"curatedClaims":           claims,
		"tools":                   tools,
		"repositories":            repositories,
		"projectInstructionPaths": instructions,
		"reasoningStatus":         "not_assessed",
		"hypotheses":              []any{},
		"systemPlan":              map[string]any{"status": "not_proposed"},
		"repositoryPlans":         []any{},
		"nextActions":             []string{"inspect cited source with source show", "validate unresolved bindings with evidence list", "verify any proposed conclusion against the active view"},
	}
	result := success(op, id, data, "partial", unknowns, ptr(v.KnowledgeViewID))
	result.Truncated = forwardTruncated || reverseTruncated
	return result
}

func workflowReview(rest []string, explicit string, c project.LocalConfig) response {
	op := "workflow.review"
	if len(rest) != 4 {
		return failure(op, "INVALID_ARGUMENT", "workflow review requires observation ID and hypothesis JSON file", nil)
	}
	base := workflow("workflow.context", []string{"workflow", "context", "debug", rest[2]}, explicit, c)
	if !base.OK {
		return base
	}
	m, err := project.Select(c, explicit)
	if err != nil {
		return failure(op, "PROJECT_NOT_SELECTED", err.Error(), nil)
	}
	v, err := storage.Active(m.ProjectID, filepath.Dir(m.Path))
	if err != nil {
		return failure(op, "SNAPSHOT_UNAVAILABLE", err.Error(), ptr(m.ProjectID))
	}
	if base.KnowledgeViewID == nil || *base.KnowledgeViewID != v.KnowledgeViewID {
		return failure(op, "VIEW_CHANGED", "active view changed during workflow review; retry", ptr(m.ProjectID))
	}
	info, err := os.Stat(rest[3])
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return failure(op, "INVALID_HYPOTHESIS", "hypothesis file unavailable or too large", ptr(m.ProjectID))
	}
	body, err := os.ReadFile(rest[3])
	if err != nil {
		return failure(op, "INVALID_HYPOTHESIS", err.Error(), ptr(m.ProjectID))
	}
	var input struct {
		SchemaVersion int          `json:"schemaVersion"`
		Hypotheses    []hypothesis `json:"hypotheses"`
	}
	if err := json.Unmarshal(body, &input); err != nil || input.SchemaVersion != 1 || len(input.Hypotheses) == 0 || len(input.Hypotheses) > 20 {
		return failure(op, "INVALID_HYPOTHESIS", "invalid hypothesis file", ptr(m.ProjectID))
	}
	known := map[string]bool{}
	for _, o := range v.Observations {
		known[o.ID] = true
	}
	reviewed := []map[string]any{}
	for _, h := range input.Hypotheses {
		if h.ID == "" || h.Claim == "" {
			return failure(op, "INVALID_HYPOTHESIS", "hypothesis ID and claim required", ptr(m.ProjectID))
		}
		for _, evidenceID := range append(append([]string{}, h.SupportingIDs...), h.ContradictingIDs...) {
			if !known[evidenceID] {
				return failure(op, "INVALID_HYPOTHESIS", "evidence ID not in active view", ptr(m.ProjectID))
			}
		}
		reviewed = append(reviewed, map[string]any{"id": h.ID, "claim": h.Claim, "supportingIds": h.SupportingIDs, "contradictingIds": h.ContradictingIDs, "assessment": "unverified"})
	}
	data := base.Data.(map[string]any)
	data["hypotheses"] = reviewed
	data["rootCauseStatus"] = "unverified"
	base.Operation = op
	base.Data = data
	return base
}
