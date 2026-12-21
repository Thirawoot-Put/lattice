package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"lattice/internal/knowledge"
	"sort"
	"strings"
	"time"
)

type Snapshot struct {
	ID             string                  `json:"snapshotId"`
	RepositoryID   string                  `json:"repositoryId"`
	SourceRevision string                  `json:"sourceRevision"`
	Observations   []knowledge.Observation `json:"-"`
	Profile        string                  `json:"-"`
}
type Resolution struct {
	SchemaVersion   int      `json:"schemaVersion"`
	ID              string   `json:"id"`
	ProjectID       string   `json:"projectId"`
	KnowledgeViewID string   `json:"knowledgeViewId"`
	ObservationIDs  []string `json:"observationIds"`
	Status          string   `json:"status"`
	CandidateIDs    []string `json:"candidateIds"`
	TargetID        string   `json:"targetId,omitempty"`
	Environment     string   `json:"environment,omitempty"`
	EvidenceRefs    []string `json:"evidenceRefs"`
	Reason          string   `json:"reason,omitempty"`
	ServiceStatus   string   `json:"serviceStatus,omitempty"`
	ServiceTargetID string   `json:"serviceTargetId,omitempty"`
	EndpointStatus  string   `json:"endpointStatus,omitempty"`
}
type Metadata struct {
	ManifestFingerprint string                   `json:"manifestFingerprint"`
	MappingFingerprint  string                   `json:"mappingFingerprint"`
	CuratedFingerprint  string                   `json:"curatedFingerprint"`
	AnalyzerVersion     string                   `json:"analyzerVersion"`
	CuratedClaims       []knowledge.CuratedClaim `json:"-"`
	Environment         string                   `json:"-"`
}
type View struct {
	SchemaVersion       int                      `json:"schemaVersion"`
	ProjectID           string                   `json:"projectId"`
	KnowledgeViewID     string                   `json:"knowledgeViewId"`
	RepositorySnapshots []Snapshot               `json:"repositorySnapshots"`
	ActivatedAt         string                   `json:"activatedAt"`
	Coverage            string                   `json:"coverage"`
	Metadata            Metadata                 `json:"-"`
	Observations        []knowledge.Observation  `json:"observations"`
	Resolutions         []Resolution             `json:"resolutions"`
	CuratedClaims       []knowledge.CuratedClaim `json:"curatedClaims,omitempty"`
}
type BuildResult struct {
	KnowledgeViewID      string     `json:"knowledgeViewId"`
	RepositorySnapshots  []Snapshot `json:"repositorySnapshots"`
	ObservationCount     int        `json:"observationCount"`
	ResolutionCount      int        `json:"resolutionCount"`
	ReusedRepositories   []string   `json:"reusedRepositories"`
	AnalyzedRepositories []string   `json:"analyzedRepositories"`
	StaleMappings        []string   `json:"staleMappings"`
	Coverage             string     `json:"coverage"`
}

var ErrFTSUnavailable = errors.New("FTS5 index unavailable; build with -tags sqlite_fts5 and ingest")

func hash(prefix string, parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return prefix + hex.EncodeToString(h[:8])
}
func SnapshotID(project, repo, rev, profile string) string {
	return hash("snap-", project, repo, rev, profile, knowledge.AnalyzerVersion)
}
func ensureKnowledge(ctx context.Context, tx *sql.Tx) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS observations (id TEXT PRIMARY KEY, snapshot_id TEXT NOT NULL REFERENCES repository_snapshots(id), data TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS observations_snapshot ON observations(snapshot_id)`,
		`CREATE TABLE IF NOT EXISTS resolutions (view_id TEXT NOT NULL REFERENCES knowledge_views(id), observation_id TEXT NOT NULL REFERENCES observations(id), data TEXT NOT NULL, PRIMARY KEY(view_id,observation_id))`,
		`CREATE TABLE IF NOT EXISTS view_metadata (view_id TEXT PRIMARY KEY REFERENCES knowledge_views(id), manifest_fingerprint TEXT NOT NULL, mapping_fingerprint TEXT NOT NULL, curated_fingerprint TEXT NOT NULL, analyzer_version TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS curated_claims (view_id TEXT NOT NULL REFERENCES knowledge_views(id), id TEXT NOT NULL, data TEXT NOT NULL, PRIMARY KEY(view_id,id))`,
	}
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func ensureFTS(ctx context.Context, tx *sql.Tx) (bool, error) {
	var present int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name='observation_fts'").Scan(&present); err != nil {
		return false, err
	}
	_, err := tx.ExecContext(ctx, "CREATE VIRTUAL TABLE IF NOT EXISTS observation_fts USING fts5(id UNINDEXED, content)")
	if err != nil && strings.Contains(err.Error(), "no such module: fts5") {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if present == 0 {
		if _, err := tx.ExecContext(ctx, "INSERT INTO observation_fts(id,content) SELECT id,data FROM observations"); err != nil {
			return false, err
		}
	}
	return true, nil
}

// SearchFTS searches only observations belonging to the specified knowledge view.
func SearchFTS(root, viewID, phrase string, limit, timeoutMs int) ([]knowledge.Observation, bool, error) {
	path, err := Path(root)
	if err != nil {
		return nil, false, err
	}
	db, err := open(path, "ro")
	if err != nil {
		return nil, false, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()
	var present int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name='observation_fts'").Scan(&present); err != nil {
		return nil, false, err
	}
	if present == 0 {
		return nil, false, ErrFTSUnavailable
	}
	match := `"` + strings.ReplaceAll(phrase, `"`, `""`) + `"`
	rows, err := db.QueryContext(ctx, `SELECT o.data FROM observation_fts JOIN observations o ON o.id=observation_fts.id JOIN knowledge_view_repositories vr ON vr.snapshot_id=o.snapshot_id WHERE vr.view_id=? AND observation_fts MATCH ? ORDER BY o.id LIMIT ?`, viewID, match, limit+1)
	if err != nil {
		if strings.Contains(err.Error(), "no such module: fts5") {
			return nil, false, ErrFTSUnavailable
		}
		return nil, false, err
	}
	defer rows.Close()
	items := []knowledge.Observation{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, false, err
		}
		var o knowledge.Observation
		if err := json.Unmarshal([]byte(raw), &o); err != nil {
			return nil, false, err
		}
		items = append(items, o)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	truncated := len(items) > limit
	if truncated {
		items = items[:limit]
	}
	return items, truncated, nil
}
func ExistingSnapshot(projectID, root, repo, rev, profile string) (Snapshot, bool, error) {
	path, err := Path(root)
	if err != nil {
		return Snapshot{}, false, err
	}
	db, err := open(path, "ro")
	if err != nil {
		if strings.Contains(err.Error(), "unable to open database file") {
			return Snapshot{}, false, nil
		}
		return Snapshot{}, false, err
	}
	defer db.Close()
	id := SnapshotID(projectID, repo, rev, profile)
	var count int
	err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='observations'").Scan(&count)
	if err != nil {
		return Snapshot{}, false, err
	}
	if count == 0 {
		return Snapshot{}, false, nil
	}
	rows, err := db.Query("SELECT data FROM observations WHERE snapshot_id=? ORDER BY id", id)
	if err != nil {
		return Snapshot{}, false, err
	}
	defer rows.Close()
	obs := []knowledge.Observation{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return Snapshot{}, false, err
		}
		var o knowledge.Observation
		if err := json.Unmarshal([]byte(raw), &o); err != nil {
			return Snapshot{}, false, err
		}
		obs = append(obs, o)
	}
	if err := rows.Err(); err != nil {
		return Snapshot{}, false, err
	}
	var found int
	if err := db.QueryRow("SELECT count(*) FROM repository_snapshots WHERE id=? AND repository_id=? AND source_revision=?", id, repo, rev).Scan(&found); err != nil {
		return Snapshot{}, false, err
	}
	if found == 0 {
		return Snapshot{}, false, nil
	}
	return Snapshot{id, repo, rev, obs, profile}, true, nil
}
func Resolve(projectID, viewID string, obs []knowledge.Observation, maps []knowledge.Mapping, environments ...string) []Resolution {
	activeEnvironment := ""
	if len(environments) > 0 {
		activeEnvironment = environments[0]
	}
	routes := []knowledge.Observation{}
	for _, o := range obs {
		if o.EntityType == "http-route" {
			routes = append(routes, o)
		}
	}
	byObs := map[string][]knowledge.Mapping{}
	for _, m := range maps {
		if m.ProjectID != projectID || m.Status != "accepted" || (m.SchemaVersion == 3 && (activeEnvironment == "" || m.Environment != activeEnvironment)) {
			continue
		}
		for _, o := range obs {
			if m.AppliesTo(o) {
				byObs[o.ID] = append(byObs[o.ID], m)
			}
		}
	}
	out := []Resolution{}
	for _, o := range obs {
		if o.EntityType != "http-outbound" {
			continue
		}
		candidates := []string{}
		status := "unresolved"
		reason := "missing accepted service binding"
		target := ""
		env := ""
		ev := []string{}
		serviceStatus := "unresolved"
		serviceTarget := ""
		ms := byObs[o.ID]
		if len(ms) > 1 {
			status = "conflict"
			serviceStatus = "conflict"
			reason = "multiple accepted mappings"
		} else if len(ms) == 1 {
			m := ms[0]
			serviceStatus = "resolved"
			serviceTarget = m.TargetID
			env = m.Environment
			ev = append(ev, m.Evidence...)
			for _, r := range routes {
				if r.Attributes["serviceId"] == m.TargetID && r.Attributes["method"] == o.Attributes["method"] && r.Attributes["path"] == o.Attributes["path"] {
					candidates = append(candidates, r.ID)
				}
			}
			sort.Strings(candidates)
			switch len(candidates) {
			case 0:
				reason = "no matching endpoint in mapped service"
			case 1:
				status = "resolved"
				target = candidates[0]
				reason = "accepted mapping and exact method/path match"
			default:
				status = "ambiguous"
				reason = "multiple matching endpoints"
			}
		}
		out = append(out, Resolution{SchemaVersion: 1, ID: hash("res-", viewID, o.ID), ProjectID: projectID, KnowledgeViewID: viewID, ObservationIDs: []string{o.ID}, Status: status, CandidateIDs: candidates, TargetID: target, Environment: env, EvidenceRefs: ev, Reason: reason, ServiceStatus: serviceStatus, ServiceTargetID: serviceTarget, EndpointStatus: status})
	}
	// A direct handler with one source-backed outbound provides a structural
	// continuation for bounded HTTP traversal. Dynamic handlers and fan-out
	// remain explicit unknowns rather than invented single edges.
	for _, route := range routes {
		handler, ok := route.Attributes["handler"].(string)
		if !ok || handler == "" || strings.Contains(handler, ".") || route.Quality != "known" {
			continue
		}
		candidates := []string{}
		for _, outbound := range obs {
			if outbound.EntityType == "http-outbound" && outbound.RepositoryID == route.RepositoryID && outbound.Attributes["packagePath"] == route.Attributes["packagePath"] && outbound.Attributes["containingFunction"] == handler {
				candidates = append(candidates, outbound.ID)
			}
		}
		if len(candidates) == 0 {
			continue
		}
		sort.Strings(candidates)
		status := "unresolved"
		target := ""
		reason := "handler has multiple outbound operations; fan-out is not modeled"
		if len(candidates) == 1 {
			status = "resolved"
			target = candidates[0]
			reason = "direct handler contains one source-backed outbound"
		}
		out = append(out, Resolution{SchemaVersion: 1, ID: hash("res-", viewID, route.ID), ProjectID: projectID, KnowledgeViewID: viewID, ObservationIDs: []string{route.ID}, Status: status, CandidateIDs: candidates, TargetID: target, EvidenceRefs: []string{route.Provenance[0].Reference}, Reason: reason})
	}
	for _, o := range obs {
		if o.EntityType != "go-call" {
			continue
		}
		candidates := []string{}
		status := "unresolved"
		reason := "call receiver or target is not statically known"
		target := ""
		if o.Quality == "known" {
			for _, f := range obs {
				if f.EntityType == "go-function" && f.RepositoryID == o.RepositoryID && f.Attributes["packagePath"] == o.Attributes["packagePath"] && f.Attributes["name"] == o.Attributes["callee"] && f.Attributes["receiver"] == nil {
					candidates = append(candidates, f.ID)
				}
			}
			sort.Strings(candidates)
			switch len(candidates) {
			case 0:
				reason = "callee not found in analyzed package"
			case 1:
				status = "resolved"
				target = candidates[0]
				reason = "direct package function call"
			default:
				status = "ambiguous"
				reason = "multiple matching declarations"
			}
		}
		out = append(out, Resolution{1, hash("res-", viewID, o.ID), projectID, viewID, []string{o.ID}, status, candidates, target, "", []string{o.Provenance[0].Reference}, reason, "", "", ""})
	}
	for _, o := range obs {
		switch o.EntityType {
		case "gateway-route", "kafka-operation", "sql-operation", "redis-operation":
		default:
			continue
		}
		candidates := []string{}
		status := "unresolved"
		reason := "physical environment binding not supplied"
		target := ""
		environment := ""
		if value, ok := o.Attributes["environment"].(string); ok {
			environment = value
		}
		if o.EntityType == "gateway-route" {
			reason = "no compatible upstream endpoint"
			for _, r := range routes {
				if r.Attributes["serviceId"] == o.Attributes["upstreamService"] && r.Attributes["method"] == o.Attributes["method"] && r.Attributes["path"] == o.Attributes["upstreamPath"] {
					candidates = append(candidates, r.ID)
				}
			}
		} else if o.EntityType == "kafka-operation" && o.Attributes["direction"] == "producer" {
			reason = "no consumer with the same literal topic"
			if topic, ok := o.Attributes["topic"].(string); ok {
				for _, r := range obs {
					if r.EntityType == "kafka-operation" && r.Attributes["direction"] == "consumer" && r.Attributes["topic"] == topic {
						candidates = append(candidates, r.ID)
					}
				}
			}
		} else if o.EntityType == "kafka-operation" {
			reason = "consumer topic has no source-side producer binding"
		}
		sort.Strings(candidates)
		if len(candidates) == 1 {
			if o.EntityType == "gateway-route" {
				status = "resolved"
				target = candidates[0]
				reason = "unique method/path match within configured upstream service"
			} else {
				reason = "literal topic candidate; physical binding not established"
			}
		} else if len(candidates) > 1 {
			status = "ambiguous"
			reason = "multiple compatible candidates"
		}
		out = append(out, Resolution{1, hash("res-", viewID, o.ID), projectID, viewID, []string{o.ID}, status, candidates, target, environment, []string{o.Provenance[0].Reference}, reason, "", "", ""})
	}
	byID := map[string]knowledge.Observation{}
	for _, o := range obs {
		byID[o.ID] = o
	}
	for _, o := range obs {
		if o.EntityType != "report-field" {
			continue
		}
		status, reason, target := "unresolved", "static source column or transformation not established", ""
		candidates := []string{}
		if ref, ok := o.Attributes["sourceObservationId"].(string); ok {
			if source, found := byID[ref]; found && source.EntityType == "datasource-column" && source.RepositoryID == o.RepositoryID && source.Attributes["table"] == o.Attributes["table"] && source.Attributes["column"] == o.Attributes["sourceColumn"] {
				status, reason, target = "resolved", "supported static SQL projection; physical datasource binding remains unknown", ref
				candidates = append(candidates, ref)
			}
		}
		out = append(out, Resolution{1, hash("res-", viewID, o.ID), projectID, viewID, []string{o.ID}, status, candidates, target, "", []string{o.Provenance[0].Reference}, reason, "", "", ""})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ObservationIDs[0] < out[j].ObservationIDs[0] })
	return out
}
func Activate(projectID, root string, snaps []Snapshot, maps []knowledge.Mapping, analyzed, reused []string, metadata ...Metadata) (BuildResult, error) {
	if err := knowledge.ValidateMappingSet(maps); err != nil {
		return BuildResult{}, err
	}
	for _, mapping := range maps {
		if mapping.ProjectID != projectID {
			return BuildResult{}, fmt.Errorf("mapping %s belongs to project %s, not %s", mapping.ID, mapping.ProjectID, projectID)
		}
	}
	if analyzed == nil {
		analyzed = []string{}
	}
	if reused == nil {
		reused = []string{}
	}
	if len(snaps) == 0 {
		return BuildResult{}, errors.New("no repository snapshots")
	}
	meta := Metadata{}
	if len(metadata) > 0 {
		meta = metadata[0]
	}
	lock, err := lockProject(root)
	if err != nil {
		return BuildResult{}, err
	}
	defer unlockProject(lock)
	info, err := initUnlocked(projectID, root)
	if err != nil {
		return BuildResult{}, err
	}
	db, err := open(info.Path, "rwc")
	if err != nil {
		return BuildResult{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return BuildResult{}, err
	}
	defer tx.Rollback()
	if err := ensureKnowledge(ctx, tx); err != nil {
		return BuildResult{}, err
	}
	fts, err := ensureFTS(ctx, tx)
	if err != nil {
		return BuildResult{}, err
	}
	ids := []string{}
	all := []knowledge.Observation{}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, s := range snaps {
		if s.Profile != "" && s.ID != SnapshotID(projectID, s.RepositoryID, s.SourceRevision, s.Profile) {
			return BuildResult{}, errors.New("snapshot ID mismatch")
		}
		ids = append(ids, s.ID)
		var existing int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM repository_snapshots WHERE id=?", s.ID).Scan(&existing); err != nil {
			return BuildResult{}, err
		}
		if existing != 0 {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM observations WHERE snapshot_id=?", s.ID).Scan(&count); err != nil {
				return BuildResult{}, err
			}
			if count != len(s.Observations) {
				return BuildResult{}, fmt.Errorf("snapshot %s has %d stored observations, expected %d", s.ID, count, len(s.Observations))
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO repository_snapshots(id,repository_id,source_revision,created_at) VALUES(?,?,?,?)", s.ID, s.RepositoryID, s.SourceRevision, now); err != nil {
			return BuildResult{}, err
		}
		for _, o := range s.Observations {
			if o.ProjectID != projectID || o.RepositoryID != s.RepositoryID || o.SourceRevision != s.SourceRevision {
				return BuildResult{}, errors.New("observation scope mismatch")
			}
			raw, err := json.Marshal(o)
			if err != nil {
				return BuildResult{}, err
			}
			if existing == 0 {
				inserted, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO observations(id,snapshot_id,data) VALUES(?,?,?)", o.ID, s.ID, string(raw))
				if err != nil {
					return BuildResult{}, err
				}
				rows, err := inserted.RowsAffected()
				if err != nil {
					return BuildResult{}, err
				}
				if rows == 0 {
					var priorSnapshot, priorJSON string
					if err := tx.QueryRowContext(ctx, "SELECT snapshot_id,data FROM observations WHERE id=?", o.ID).Scan(&priorSnapshot, &priorJSON); err != nil {
						return BuildResult{}, fmt.Errorf("observation ID %s collision (prior lookup: %w)", o.ID, err)
					}
					var prior knowledge.Observation
					if err := json.Unmarshal([]byte(priorJSON), &prior); err != nil {
						return BuildResult{}, fmt.Errorf("observation ID %s collision (prior decode: %w)", o.ID, err)
					}
					return BuildResult{}, fmt.Errorf("observation ID %s collides with another snapshot or observation: existing snapshot=%s repository=%s revision=%s type=%s logical=%s source=%v; incoming snapshot=%s repository=%s revision=%s type=%s logical=%s source=%v", o.ID, priorSnapshot, prior.RepositoryID, prior.SourceRevision, prior.EntityType, prior.LogicalID, prior.Provenance, s.ID, o.RepositoryID, o.SourceRevision, o.EntityType, o.LogicalID, o.Provenance)
				}
				if fts {
					if _, err := tx.ExecContext(ctx, "INSERT INTO observation_fts(id,content) VALUES(?,?)", o.ID, string(raw)); err != nil {
						return BuildResult{}, err
					}
				}
			}
			all = append(all, o)
		}
	}
	sort.Strings(ids)
	viewID := hash("view-", append([]string{projectID, now}, ids...)...)
	if _, err := tx.ExecContext(ctx, "INSERT INTO knowledge_views(id,created_at,state) VALUES(?,?,'staging')", viewID, now); err != nil {
		return BuildResult{}, err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, "INSERT INTO knowledge_view_repositories(view_id,snapshot_id) VALUES(?,?)", viewID, id); err != nil {
			return BuildResult{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO view_metadata(view_id,manifest_fingerprint,mapping_fingerprint,curated_fingerprint,analyzer_version) VALUES(?,?,?,?,?)", viewID, meta.ManifestFingerprint, meta.MappingFingerprint, meta.CuratedFingerprint, meta.AnalyzerVersion); err != nil {
		return BuildResult{}, err
	}
	for _, claim := range meta.CuratedClaims {
		if claim.ProjectID != projectID {
			return BuildResult{}, errors.New("curated claim project mismatch")
		}
		raw, err := json.Marshal(claim)
		if err != nil {
			return BuildResult{}, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO curated_claims(view_id,id,data) VALUES(?,?,?)", viewID, claim.ID, string(raw)); err != nil {
			return BuildResult{}, err
		}
	}
	resolutions := Resolve(projectID, viewID, all, maps, meta.Environment)
	for _, r := range resolutions {
		raw, err := json.Marshal(r)
		if err != nil {
			return BuildResult{}, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO resolutions(view_id,observation_id,data) VALUES(?,?,?)", viewID, r.ObservationIDs[0], string(raw)); err != nil {
			return BuildResult{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE knowledge_views SET state='retired' WHERE state='active'"); err != nil {
		return BuildResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE knowledge_views SET state='active' WHERE id=?", viewID); err != nil {
		return BuildResult{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO active_knowledge_view(singleton,view_id) VALUES(1,?) ON CONFLICT(singleton) DO UPDATE SET view_id=excluded.view_id", viewID); err != nil {
		return BuildResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return BuildResult{}, err
	}
	coverage := "partial"
	if len(resolutions) == 0 {
		coverage = "partial"
	}
	stale := []string{}
	for _, m := range maps {
		if m.Status != "accepted" {
			continue
		}
		applies := false
		for _, o := range all {
			if m.AppliesTo(o) {
				applies = true
				break
			}
		}
		if !applies {
			stale = append(stale, m.ID)
		}
	}
	sort.Strings(stale)
	return BuildResult{viewID, snaps, len(all), len(resolutions), reused, analyzed, stale, coverage}, nil
}
func Active(projectID, root string) (View, error) {
	path, err := Path(root)
	if err != nil {
		return View{}, err
	}
	db, err := open(path, "ro")
	if err != nil {
		return View{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return View{}, err
	}
	defer tx.Rollback()
	var id, at string
	err = tx.QueryRowContext(ctx, "SELECT v.id, v.created_at FROM active_knowledge_view a JOIN knowledge_views v ON v.id=a.view_id WHERE a.singleton=1").Scan(&id, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return View{}, errors.New("no active knowledge view")
	}
	if err != nil {
		return View{}, err
	}
	v := View{SchemaVersion: 1, ProjectID: projectID, KnowledgeViewID: id, RepositorySnapshots: []Snapshot{}, ActivatedAt: at, Coverage: "partial", Observations: []knowledge.Observation{}, Resolutions: []Resolution{}}
	var meta Metadata
	err = tx.QueryRowContext(ctx, "SELECT manifest_fingerprint,mapping_fingerprint,curated_fingerprint,analyzer_version FROM view_metadata WHERE view_id=?", id).Scan(&meta.ManifestFingerprint, &meta.MappingFingerprint, &meta.CuratedFingerprint, &meta.AnalyzerVersion)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		if !strings.Contains(err.Error(), "no such table") {
			return View{}, err
		}
	} else if err == nil {
		v.Metadata = meta
	}
	rows, err := tx.QueryContext(ctx, "SELECT s.id,s.repository_id,s.source_revision FROM repository_snapshots s JOIN knowledge_view_repositories vr ON vr.snapshot_id=s.id WHERE vr.view_id=? ORDER BY s.repository_id", id)
	if err != nil {
		return View{}, err
	}
	for rows.Next() {
		var s Snapshot
		if err := rows.Scan(&s.ID, &s.RepositoryID, &s.SourceRevision); err != nil {
			rows.Close()
			return View{}, err
		}
		v.RepositorySnapshots = append(v.RepositorySnapshots, s)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return View{}, err
	}
	rows.Close()
	rows, err = tx.QueryContext(ctx, "SELECT o.data FROM observations o JOIN knowledge_view_repositories vr ON vr.snapshot_id=o.snapshot_id WHERE vr.view_id=? ORDER BY o.id", id)
	if err != nil {
		return View{}, err
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return View{}, err
		}
		var o knowledge.Observation
		if err := json.Unmarshal([]byte(raw), &o); err != nil {
			rows.Close()
			return View{}, err
		}
		v.Observations = append(v.Observations, o)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return View{}, err
	}
	rows.Close()
	rows, err = tx.QueryContext(ctx, "SELECT data FROM resolutions WHERE view_id=? ORDER BY observation_id", id)
	if err != nil {
		return View{}, err
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return View{}, err
		}
		var r Resolution
		if err := json.Unmarshal([]byte(raw), &r); err != nil {
			rows.Close()
			return View{}, err
		}
		v.Resolutions = append(v.Resolutions, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return View{}, err
	}
	rows.Close()
	rows, err = tx.QueryContext(ctx, "SELECT data FROM curated_claims WHERE view_id=? ORDER BY id", id)
	if err != nil && !strings.Contains(err.Error(), "no such table") {
		return View{}, err
	}
	if err == nil {
		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				rows.Close()
				return View{}, err
			}
			var claim knowledge.CuratedClaim
			if err := json.Unmarshal([]byte(raw), &claim); err != nil {
				rows.Close()
				return View{}, err
			}
			v.CuratedClaims = append(v.CuratedClaims, claim)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return View{}, err
		}
		rows.Close()
	}
	if err := tx.Commit(); err != nil {
		return View{}, err
	}
	return v, nil
}
func SnapshotSet(v View) []Snapshot {
	out := make([]Snapshot, len(v.RepositorySnapshots))
	copy(out, v.RepositorySnapshots)
	for i := range out {
		for _, o := range v.Observations {
			if o.RepositoryID == out[i].RepositoryID && o.SourceRevision == out[i].SourceRevision {
				out[i].Observations = append(out[i].Observations, o)
			}
		}
	}
	return out
}
func Observation(v View, id string) (knowledge.Observation, bool) {
	for _, o := range v.Observations {
		if o.ID == id {
			return o, true
		}
	}
	return knowledge.Observation{}, false
}
func ResolutionFor(v View, id string) (Resolution, bool) {
	for _, r := range v.Resolutions {
		if r.ObservationIDs[0] == id {
			return r, true
		}
	}
	return Resolution{}, false
}
func ValidateMappings(v View, maps []knowledge.Mapping, allowStale ...bool) error {
	return ValidateMappingsInEnvironment(v, maps, "", allowStale...)
}
func ValidateMappingsInEnvironment(v View, maps []knowledge.Mapping, environment string, allowStale ...bool) error {
	if err := knowledge.ValidateMappingSet(maps); err != nil {
		return err
	}
	for _, m := range maps {
		if (v.ProjectID != "" && m.ProjectID != v.ProjectID) || m.Status != "accepted" || (m.SchemaVersion == 3 && environment != "" && m.Environment != environment) {
			continue
		}
		if m.SchemaVersion == 3 && environment == "" {
			return fmt.Errorf("mapping %s requires selected project environment", m.ID)
		}
		matched := 0
		for _, o := range v.Observations {
			if m.AppliesTo(o) {
				matched++
			}
		}
		if matched == 0 && len(allowStale) > 0 && allowStale[0] {
			continue
		}
		if matched == 0 || (m.SchemaVersion != 3 && matched != 1) {
			return fmt.Errorf("mapping %s refers to unavailable outbound observation", m.ID)
		}
		found := false
		for _, r := range v.Observations {
			if r.EntityType == "http-route" && r.Attributes["serviceId"] == m.TargetID {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("mapping %s target service unavailable", m.ID)
		}
	}
	return nil
}
