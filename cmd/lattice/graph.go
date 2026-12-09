package main

import (
	"lattice/internal/knowledge"
	"lattice/internal/storage"
	"sort"
	"time"
)

// walkGraph traverses only resolved, evidence-bearing relationships in one pinned view.
// A visited set bounds cycles while an edge set preserves distinct documented links.
func walkGraph(v storage.View, start string, reverse bool, depth, maxNodes, maxEdges, limit int, deadline time.Time) ([]knowledge.Observation, []storage.Resolution, bool, []string) {
	byID := make(map[string]knowledge.Observation, len(v.Observations))
	for _, o := range v.Observations {
		byID[o.ID] = o
	}
	nodes := []knowledge.Observation{byID[start]}
	edges := []storage.Resolution{}
	unknowns := []string{}
	adj := map[string][]storage.Resolution{}
	unresolved := map[string][]string{}
	for _, r := range v.Resolutions {
		if len(r.ObservationIDs) == 0 {
			continue
		}
		from := r.ObservationIDs[0]
		if r.Status == "resolved" && r.TargetID != "" {
			key := from
			if reverse {
				key = r.TargetID
			}
			adj[key] = append(adj[key], r)
		} else if !reverse {
			unresolved[from] = append(unresolved[from], r.Reason)
		}
	}
	for key := range adj {
		sort.Slice(adj[key], func(i, j int) bool { return adj[key][i].ID < adj[key][j].ID })
	}
	type queued struct {
		id    string
		level int
	}
	queue := []queued{{start, 0}}
	seenNodes := map[string]bool{start: true}
	seenEdges := map[string]bool{}
	truncated := false
	for len(queue) > 0 {
		if time.Now().After(deadline) {
			truncated = true
			unknowns = append(unknowns, "timeoutMs reached")
			break
		}
		item := queue[0]
		queue = queue[1:]
		if !reverse {
			for _, reason := range unresolved[item.id] {
				if reason != "" {
					unknowns = append(unknowns, item.id+": "+reason)
				}
			}
		}
		if item.level >= depth {
			if len(adj[item.id]) > 0 {
				truncated = true
				unknowns = append(unknowns, "maxDepth reached")
			}
			continue
		}
		for _, r := range adj[item.id] {
			if seenEdges[r.ID] {
				continue
			}
			if time.Now().After(deadline) {
				truncated = true
				unknowns = append(unknowns, "timeoutMs reached")
				return nodes, edges, truncated, unknowns
			}
			if len(edges) >= maxEdges || len(edges) >= limit {
				truncated = true
				unknowns = append(unknowns, "maxEdges or limit reached")
				return nodes, edges, truncated, unknowns
			}
			other := r.TargetID
			if reverse {
				other = r.ObservationIDs[0]
			}
			o, ok := byID[other]
			if !ok {
				unknowns = append(unknowns, "resolved target missing from active view: "+other)
				continue
			}
			if !seenNodes[other] && len(nodes) >= maxNodes {
				truncated = true
				unknowns = append(unknowns, "maxNodes reached")
				return nodes, edges, truncated, unknowns
			}
			seenEdges[r.ID] = true
			edges = append(edges, r)
			if !seenNodes[other] {
				seenNodes[other] = true
				nodes = append(nodes, o)
				queue = append(queue, queued{other, item.level + 1})
			}
		}
	}
	return nodes, edges, truncated, unknowns
}
