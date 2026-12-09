package main

import (
	"lattice/internal/knowledge"
	"lattice/internal/storage"
	"strings"
	"testing"
	"time"
)

func TestWalkGraphMultiHopAndCycle(t *testing.T) {
	v := storage.View{}
	for _, id := range []string{"obs-a", "obs-b", "obs-c"} {
		v.Observations = append(v.Observations, knowledge.Observation{ID: id})
	}
	for _, pair := range [][2]string{{"obs-a", "obs-b"}, {"obs-b", "obs-c"}, {"obs-c", "obs-a"}} {
		v.Resolutions = append(v.Resolutions, storage.Resolution{ID: pair[0], ObservationIDs: []string{pair[0]}, Status: "resolved", TargetID: pair[1]})
	}
	deadline := time.Now().Add(time.Second)
	nodes, edges, truncated, reasons := walkGraph(v, "obs-a", false, 3, 10, 10, 10, deadline)
	if len(nodes) != 3 || len(edges) != 3 || truncated || len(reasons) != 0 {
		t.Fatalf("cycle traversal: nodes=%d edges=%d truncated=%v reasons=%v", len(nodes), len(edges), truncated, reasons)
	}
	nodes, edges, truncated, _ = walkGraph(v, "obs-c", true, 2, 10, 10, 10, deadline)
	if len(nodes) != 3 || len(edges) != 2 || !truncated {
		t.Fatalf("reverse depth bound: nodes=%d edges=%d truncated=%v", len(nodes), len(edges), truncated)
	}
	_, edges, truncated, reasons = walkGraph(v, "obs-a", false, 3, 10, 1, 10, deadline)
	if len(edges) != 1 || !truncated || !strings.Contains(strings.Join(reasons, " "), "maxEdges") {
		t.Fatalf("edge bound: edges=%d truncated=%v reasons=%v", len(edges), truncated, reasons)
	}
}
