package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"lattice/internal/knowledge"
	"lattice/internal/project"
	"lattice/internal/storage"
)

type fault struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (f fault) Error() string { return f.Message }

type response struct {
	SchemaVersion   int      `json:"schemaVersion"`
	Operation       string   `json:"operation"`
	OK              bool     `json:"ok"`
	ProjectID       *string  `json:"projectId,omitempty"`
	KnowledgeViewID *string  `json:"knowledgeViewId,omitempty"`
	Coverage        string   `json:"coverage"`
	Unknowns        []string `json:"unknowns"`
	Truncated       bool     `json:"truncated"`
	Data            any      `json:"data,omitempty"`
	Error           *fault   `json:"error,omitempty"`
}
type repoStatus struct {
	RepositoryID    string  `json:"repositoryId"`
	DesiredRef      string  `json:"desiredRef"`
	DesiredRevision *string `json:"desiredRevision,omitempty"`
	ActiveRevision  *string `json:"activeRevision"`
	Freshness       string  `json:"freshness"`
}
type projectStatus struct {
	ProjectID       string       `json:"projectId"`
	ManifestPath    string       `json:"manifestPath"`
	KnowledgeViewID *string      `json:"knowledgeViewId"`
	Repositories    []repoStatus `json:"repositories"`
	Coverage        string       `json:"coverage"`
}
type doctorCheck struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
type doctorData struct {
	ProjectID *string       `json:"projectId"`
	Checks    []doctorCheck `json:"checks"`
	Overall   string        `json:"overall"`
}

var engineVersion = "dev"

func versionData() map[string]any {
	revision := "unknown"
	modified := false
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				revision = setting.Value
			case "vcs.modified":
				modified = setting.Value == "true"
			}
		}
	}
	return map[string]any{"engineVersion": engineVersion, "vcsRevision": revision, "vcsModified": modified, "goVersion": runtime.Version(), "analyzerVersion": knowledge.AnalyzerVersion, "manifestSchemaVersion": project.SchemaVersion, "storageSchemaVersion": storage.SchemaVersion, "mappingSchemaVersions": []int{1, 2, 3}, "responseSchemaVersion": 1}
}

func ptr(s string) *string { return &s }
func success(op string, id *string, data any, coverage string, unknowns []string, view *string) response {
	if unknowns == nil {
		unknowns = []string{}
	}
	return response{SchemaVersion: 1, Operation: op, OK: true, ProjectID: id, KnowledgeViewID: view, Coverage: coverage, Unknowns: unknowns, Data: data}
}
func failure(op, code, msg string, id *string) response {
	return response{SchemaVersion: 1, Operation: op, Coverage: "unknown", Unknowns: []string{}, ProjectID: id, Error: &fault{Code: code, Message: msg}}
}
func classify(err error, defaultCode string) string {
	if errors.Is(err, storage.ErrNotInitialized) {
		return "STORAGE_NOT_INITIALIZED"
	}
	if errors.Is(err, storage.ErrUnsupportedSchema) {
		return "STORAGE_SCHEMA_UNSUPPORTED"
	}
	return defaultCode
}
func parse(args []string) (rest []string, explicit string, jsonMode bool, err error) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonMode = true
		case "--project":
			if i+1 >= len(args) {
				return nil, "", jsonMode, errors.New("--project requires a manifest path")
			}
			i++
			explicit = args[i]
		default:
			rest = append(rest, args[i])
		}
	}
	return
}
func usage() string {
	return `lattice [--json] [--project manifest.yaml] <command>
  version                      identify binary and contract compatibility
  project add <manifest.yaml>   register a project
  project use <project-id>      select a registered project
  project status                inspect project and source pins
  project inspect               show effective config and authority paths
  repository set-path <id> <absolute-git-root>
  storage init                  initialize the project SQLite store
  storage info                  inspect SQLite schema and active view
  storage recover               remove inactive staging views
  knowledge status              inspect separate freshness dimensions
  semantic list                 inspect curated claims and staleness
  tool list|inspect <id>        discover project tool availability
  tool invoke <id> <json-file>  run permitted local read-only tool
  workflow context <kind> <id>  collect bounded agent context
  workflow review <id> <file>  validate debugging evidence references
  doctor                        inspect prerequisites
  ingest run                    analyze pinned Git revisions and activate view
  evidence list                 list unresolved HTTP bindings
  evidence preview              preview all manifest mappings and conflicts
  evidence submit-batch         activate all accepted manifest mappings
  mapping validate <file>       validate a listed mapping
  mapping preview <file>        inspect projected binding without activation
  evidence submit <file>        activate an accepted human mapping
  query get <id>                inspect one active observation
  query forward|reverse <id>    inspect bounded dependencies
  query impact <id>             inspect structural reverse reachability
  query search <text>           search current observations
  report list|trace <id>        inspect static report lineage
  report impact <table>         inspect candidate report impact
  source show <observation-id>  inspect pinned source evidence
`
}
func execute(args []string) response {
	rest, explicit, _, err := parse(args)
	if err != nil {
		return failure("cli", "INVALID_ARGUMENT", err.Error(), nil)
	}
	if len(rest) == 0 || rest[0] == "help" || rest[0] == "--help" {
		return success("help", nil, map[string]string{"usage": usage()}, "unknown", nil, nil)
	}
	if rest[0] == "version" {
		if len(rest) != 1 {
			return failure("version", "INVALID_ARGUMENT", "version takes no arguments", nil)
		}
		return success("version", nil, versionData(), "complete", nil, nil)
	}
	op := strings.Join(rest[:min(2, len(rest))], ".")
	if len(rest) == 1 {
		op = rest[0]
	}
	if len(rest) >= 2 {
		switch rest[0] {
		case "project", "repository", "storage", "knowledge", "ingest", "evidence", "mapping", "query", "report", "source":
			op = rest[0] + "." + rest[1]
		}
	}
	path, err := project.ConfigPath()
	if err != nil {
		return failure(op, "CONFIG_ERROR", err.Error(), nil)
	}
	config, err := project.LoadConfig(path)
	if err != nil {
		return failure(op, "CONFIG_ERROR", err.Error(), nil)
	}
	switch op {
	case "project.add":
		if len(rest) != 3 {
			return failure(op, "INVALID_ARGUMENT", "project add requires one manifest path", nil)
		}
		m, err := project.LoadManifest(rest[2])
		if err != nil {
			return failure(op, "INVALID_MANIFEST", err.Error(), nil)
		}
		if err := project.Add(&config, m); err != nil {
			return failure(op, "PROJECT_CONFLICT", err.Error(), ptr(m.ProjectID))
		}
		if err := project.SaveConfig(path, config); err != nil {
			return failure(op, "CONFIG_ERROR", err.Error(), ptr(m.ProjectID))
		}
		return success(op, ptr(m.ProjectID), map[string]string{"projectId": m.ProjectID, "manifestPath": m.Path}, "unknown", nil, nil)
	case "project.use":
		if len(rest) != 3 {
			return failure(op, "INVALID_ARGUMENT", "project use requires one project ID", nil)
		}
		id := rest[2]
		manifest, ok := config.ProjectManifests[id]
		if !ok {
			return failure(op, "PROJECT_NOT_FOUND", "project is not registered", nil)
		}
		m, err := project.LoadManifest(manifest)
		if err != nil {
			return failure(op, "INVALID_MANIFEST", err.Error(), nil)
		}
		if m.ProjectID != id {
			return failure(op, "PROJECT_CONFLICT", "registered project ID does not match manifest", nil)
		}
		config.ActiveProject = id
		if err := project.SaveConfig(path, config); err != nil {
			return failure(op, "CONFIG_ERROR", err.Error(), nil)
		}
		return success(op, ptr(id), map[string]string{"projectId": id, "manifestPath": m.Path}, "unknown", nil, nil)
	case "project.status":
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "project status takes no arguments", nil)
		}
		m, f := selectProject(config, explicit, op)
		if f != nil {
			return *f
		}
		statuses := make([]repoStatus, 0, len(m.Repositories))
		unknowns := []string{}
		for _, r := range m.Repositories {
			s := repoStatus{RepositoryID: r.ID, DesiredRef: r.DesiredRef, Freshness: "missing"}
			checkout := config.RepositoryPaths[project.RepositoryKey(m.ProjectID, r.ID)]
			if checkout == "" {
				unknowns = append(unknowns, r.ID+": local checkout not registered")
			} else if sha, err := project.ResolveRevision(checkout, r.DesiredRef); err != nil {
				unknowns = append(unknowns, r.ID+": "+err.Error())
			} else {
				s.DesiredRevision = ptr(sha)
			}
			statuses = append(statuses, s)
		}
		var view *string
		if active, err := storage.Active(m.ProjectID, filepath.Dir(m.Path)); err == nil {
			for i := range statuses {
				for _, snapshot := range active.RepositorySnapshots {
					if snapshot.RepositoryID == statuses[i].RepositoryID {
						statuses[i].ActiveRevision = ptr(snapshot.SourceRevision)
						if statuses[i].DesiredRevision != nil && *statuses[i].DesiredRevision == snapshot.SourceRevision {
							statuses[i].Freshness = "current"
						} else {
							statuses[i].Freshness = "stale"
						}
					}
				}
			}
		}
		if info, err := storage.ReadInfo(m.ProjectID, filepath.Dir(m.Path)); err == nil {
			view = info.KnowledgeViewID
		} else if !errors.Is(err, storage.ErrNotInitialized) {
			unknowns = append(unknowns, "storage: "+err.Error())
		}
		return success(op, ptr(m.ProjectID), projectStatus{ProjectID: m.ProjectID, ManifestPath: m.Path, KnowledgeViewID: view, Repositories: statuses, Coverage: "unknown"}, "unknown", unknowns, view)
	case "project.inspect":
		return projectInspect(rest, explicit, path, config)
	case "repository.set-path":
		if len(rest) != 4 {
			return failure(op, "INVALID_ARGUMENT", "repository set-path requires repository ID and absolute Git root", nil)
		}
		m, f := selectProject(config, explicit, op)
		if f != nil {
			return *f
		}
		if _, ok := project.Repo(m, rest[2]); !ok {
			return failure(op, "REPOSITORY_NOT_FOUND", "repository is not registered in manifest", ptr(m.ProjectID))
		}
		root, err := project.CanonicalCheckout(rest[3])
		if err != nil {
			return failure(op, "INVALID_CHECKOUT", err.Error(), ptr(m.ProjectID))
		}
		config.RepositoryPaths[project.RepositoryKey(m.ProjectID, rest[2])] = root
		if err := project.SaveConfig(path, config); err != nil {
			return failure(op, "CONFIG_ERROR", err.Error(), ptr(m.ProjectID))
		}
		return success(op, ptr(m.ProjectID), map[string]string{"repositoryId": rest[2], "path": root}, "unknown", nil, nil)
	case "storage.init":
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "storage init takes no arguments", nil)
		}
		m, f := selectProject(config, explicit, op)
		if f != nil {
			return *f
		}
		info, err := storage.Init(m.ProjectID, filepath.Dir(m.Path))
		if err != nil {
			return failure(op, classify(err, "STORAGE_ERROR"), err.Error(), ptr(m.ProjectID))
		}
		return success(op, ptr(m.ProjectID), info, "unknown", nil, info.KnowledgeViewID)
	case "storage.info":
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "storage info takes no arguments", nil)
		}
		m, f := selectProject(config, explicit, op)
		if f != nil {
			return *f
		}
		info, err := storage.ReadInfo(m.ProjectID, filepath.Dir(m.Path))
		if err != nil {
			return failure(op, classify(err, "STORAGE_ERROR"), err.Error(), ptr(m.ProjectID))
		}
		return success(op, ptr(m.ProjectID), info, "unknown", nil, info.KnowledgeViewID)
	case "knowledge.status", "storage.recover":
		return lifecycle(op, rest, explicit, config)
	case "semantic.list":
		return semanticList(rest, explicit, config)
	case "tool.list", "tool.inspect", "tool.invoke":
		return toolCommand(op, rest, explicit, config)
	case "workflow.context":
		return workflow(op, rest, explicit, config)
	case "workflow.review":
		return workflowReview(rest, explicit, config)
	case "report.list", "report.trace", "report.impact":
		return reportCommand(op, rest, explicit, config)
	case "ingest.run", "evidence.list", "evidence.preview", "evidence.submit", "evidence.submit-batch", "mapping.validate", "mapping.preview", "query.get", "query.forward", "query.reverse", "query.search", "query.impact", "source.show":
		return phase02(op, rest, explicit, config)
	case "doctor":
		if len(rest) != 1 {
			return failure(op, "INVALID_ARGUMENT", "doctor takes no arguments", nil)
		}
		m, err := project.Select(config, explicit)
		if err != nil {
			return success(op, nil, doctorData{ProjectID: nil, Overall: "blocked", Checks: []doctorCheck{{ID: "project-selection", Status: "fail", Message: err.Error()}}}, "unknown", []string{err.Error()}, nil)
		}
		checks := []doctorCheck{{ID: "manifest", Status: "pass", Message: "manifest and shared paths are valid"}}
		overall := "ready"
		var view *string
		for _, r := range m.Repositories {
			checkout := config.RepositoryPaths[project.RepositoryKey(m.ProjectID, r.ID)]
			if checkout == "" {
				checks = append(checks, doctorCheck{ID: "checkout-" + r.ID, Status: "warn", Message: "local checkout not registered"})
				overall = "partial"
				continue
			}
			if _, err := project.ResolveRevision(checkout, r.DesiredRef); err != nil {
				checks = append(checks, doctorCheck{ID: "source-" + r.ID, Status: "warn", Message: err.Error()})
				overall = "partial"
			} else {
				checks = append(checks, doctorCheck{ID: "source-" + r.ID, Status: "pass", Message: "desired revision is available locally"})
			}
		}
		info, err := storage.ReadInfo(m.ProjectID, filepath.Dir(m.Path))
		if err != nil {
			status := "warn"
			if errors.Is(err, storage.ErrUnsupportedSchema) {
				status = "fail"
				overall = "blocked"
			} else if overall == "ready" {
				overall = "partial"
			}
			checks = append(checks, doctorCheck{ID: "storage", Status: status, Message: err.Error()})
		} else {
			view = info.KnowledgeViewID
			checks = append(checks, doctorCheck{ID: "storage", Status: "pass", Message: fmt.Sprintf("schema v%d, WAL=%t", info.SchemaVersion, info.WALMode)})
			if view == nil {
				checks = append(checks, doctorCheck{ID: "knowledge-view", Status: "warn", Message: "no active knowledge view; run ingest run"})
				if overall == "ready" {
					overall = "partial"
				}
			}
		}
		checks = append(checks, doctorCheck{ID: "analyzer-go", Status: "pass", Message: "Go HTTP route, Resty-shaped call and config-reference extraction available"})
		checks = append(checks, doctorCheck{ID: "runtime-adapters", Status: "unknown", Message: "runtime adapters are planned for later phases"})
		if overall == "ready" {
			overall = "partial"
		}
		return success(op, ptr(m.ProjectID), doctorData{ProjectID: ptr(m.ProjectID), Overall: overall, Checks: checks}, "unknown", nil, view)
	default:
		return failure(op, "INVALID_ARGUMENT", "unknown command; run lattice help", nil)
	}
}
func selectProject(c project.LocalConfig, explicit, op string) (project.Manifest, *response) {
	m, err := project.Select(c, explicit)
	if err == nil {
		return m, nil
	}
	code := "PROJECT_NOT_FOUND"
	switch {
	case explicit != "", errors.Is(err, project.ErrInvalidManifest):
		code = "INVALID_MANIFEST"
	case errors.Is(err, project.ErrProjectNotSelected):
		code = "PROJECT_NOT_SELECTED"
	case errors.Is(err, project.ErrProjectConflict):
		code = "PROJECT_CONFLICT"
	}
	f := failure(op, code, err.Error(), nil)
	return project.Manifest{}, &f
}
func main() {
	_, _, jsonMode, _ := parse(os.Args[1:])
	r := execute(os.Args[1:])
	if jsonMode {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(r); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else if r.OK {
		if r.Operation == "help" {
			fmt.Print(usage())
		} else {
			fmt.Printf("%s: ok\n", r.Operation)
		}
	} else {
		fmt.Fprintln(os.Stderr, r.Error.Message)
	}
	if !r.OK {
		os.Exit(1)
	}
}
