package main

import (
	"fmt"
	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
	"path/filepath"
	"strings"
	"sync"
)

type acquired struct {
	snapshot storage.Snapshot
	reused   bool
	fault    *fault
}

// acquireSnapshots pins and analyzes at most four repositories concurrently. It
// returns only after every worker completes; callers activate no partial result.
func acquireSnapshots(m project.Manifest, c project.LocalConfig) ([]storage.Snapshot, []string, []string, *fault) {
	results := make([]acquired, len(m.Repositories))
	jobs := make(chan int)
	workers := len(results)
	if workers > 4 {
		workers = 4
	}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				r := m.Repositories[i]
				checkout := c.RepositoryPaths[project.RepositoryKey(m.ProjectID, r.ID)]
				if checkout == "" {
					results[i].fault = &fault{"SOURCE_REVISION_UNAVAILABLE", "local checkout not registered for " + r.ID}
					continue
				}
				profile := fmt.Sprintf("manifest-v%d|%s|%s", m.SchemaVersion, r.Language, strings.Join(r.Services, ","))
				rev, err := project.ResolveRevision(checkout, r.DesiredRef)
				if err != nil {
					results[i].fault = &fault{"SOURCE_REVISION_UNAVAILABLE", err.Error()}
					continue
				}
				snap, ok, err := storage.ExistingSnapshot(m.ProjectID, filepath.Dir(m.Path), r.ID, rev, profile)
				if err != nil {
					results[i].fault = &fault{"STORAGE_ERROR", err.Error()}
					continue
				}
				if ok {
					results[i] = acquired{snapshot: snap, reused: true}
					continue
				}
				service := ""
				if len(r.Services) > 0 {
					service = r.Services[0]
				}
				obs, err := knowledge.Analyze(m.ProjectID, knowledge.Source{RepositoryID: r.ID, Checkout: checkout, Revision: rev, Service: service, Profile: profile, Language: r.Language})
				if err != nil {
					results[i].fault = &fault{"ANALYSIS_FAILED", err.Error()}
					continue
				}
				results[i].snapshot = storage.Snapshot{ID: storage.SnapshotID(m.ProjectID, r.ID, rev, profile), RepositoryID: r.ID, SourceRevision: rev, Observations: obs, Profile: profile}
			}
		}()
	}
	for i := range results {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	snaps := make([]storage.Snapshot, 0, len(results))
	analyzed := []string{}
	reused := []string{}
	for i, r := range results {
		if r.fault != nil {
			return nil, nil, nil, r.fault
		}
		snaps = append(snaps, r.snapshot)
		if r.reused {
			reused = append(reused, m.Repositories[i].ID)
		} else {
			analyzed = append(analyzed, m.Repositories[i].ID)
		}
	}
	return snaps, analyzed, reused, nil
}
