package knowledge

import (
	"bytes"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"lattice/internal/project"
	"os"
	"path/filepath"
	"strings"
)

type Mapping struct {
	SchemaVersion      int      `yaml:"schemaVersion" json:"schemaVersion"`
	ID                 string   `yaml:"id" json:"id"`
	ProjectID          string   `yaml:"projectId" json:"projectId"`
	Environment        string   `yaml:"environment" json:"environment"`
	ObservationID      string   `yaml:"observationId,omitempty" json:"observationId,omitempty"`
	LogicalID          string   `yaml:"logicalId,omitempty" json:"logicalId,omitempty"`
	SubjectMethod      string   `yaml:"subjectMethod,omitempty" json:"subjectMethod,omitempty"`
	SubjectPath        string   `yaml:"subjectPath,omitempty" json:"subjectPath,omitempty"`
	SourceRepositoryID string   `yaml:"sourceRepositoryId,omitempty" json:"sourceRepositoryId,omitempty"`
	SourceServiceID    string   `yaml:"sourceServiceId,omitempty" json:"sourceServiceId,omitempty"`
	ConfigReference    string   `yaml:"configReference,omitempty" json:"configReference,omitempty"`
	EnvironmentKey     string   `yaml:"environmentKey,omitempty" json:"environmentKey,omitempty"`
	TargetID           string   `yaml:"targetId" json:"targetId"`
	Status             string   `yaml:"status" json:"status"`
	Evidence           []string `yaml:"evidence" json:"evidence"`
	Path               string   `yaml:"-" json:"-"`
}

func checkYAML(n *yaml.Node) error {
	if n.Kind == yaml.AliasNode {
		return errors.New("YAML aliases are not allowed")
	}
	if n.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if seen[k] {
				return fmt.Errorf("duplicate YAML key %q", k)
			}
			seen[k] = true
		}
	}
	for _, c := range n.Content {
		if err := checkYAML(c); err != nil {
			return err
		}
	}
	return nil
}
func LoadMapping(path, projectID string) (Mapping, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Mapping{}, err
	}
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return Mapping{}, err
	}
	if err := checkYAML(&node); err != nil {
		return Mapping{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var m Mapping
	if err := dec.Decode(&m); err != nil {
		return m, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return m, errors.New("multiple YAML documents are not allowed")
	}
	m.Path = path
	if (m.SchemaVersion != 1 && m.SchemaVersion != 2 && m.SchemaVersion != 3) || m.ProjectID != projectID || !project.ValidID(m.ID) || !project.ValidID(m.TargetID) || strings.TrimSpace(m.Environment) == "" || len(m.Evidence) == 0 {
		return m, errors.New("mapping missing required fields or wrong project")
	}
	if m.SchemaVersion == 1 && (!project.ValidID(m.ObservationID) || m.LogicalID != "" || m.SubjectMethod != "" || m.SubjectPath != "" || m.SourceRepositoryID != "" || m.SourceServiceID != "" || m.ConfigReference != "" || m.EnvironmentKey != "") {
		return m, errors.New("v1 mapping requires observationId and no v2 applicability fields")
	}
	if m.SchemaVersion == 2 && (!project.ValidID(m.LogicalID) || strings.TrimSpace(m.SubjectMethod) == "" || strings.TrimSpace(m.SubjectPath) == "" || (m.ObservationID != "" && !project.ValidID(m.ObservationID)) || m.SourceRepositoryID != "" || m.SourceServiceID != "" || m.ConfigReference != "" || m.EnvironmentKey != "") {
		return m, errors.New("v2 mapping requires logicalId, subjectMethod and subjectPath")
	}
	if m.SchemaVersion == 3 && (!project.ValidID(m.SourceRepositoryID) || !project.ValidID(m.SourceServiceID) || strings.TrimSpace(m.ConfigReference) == "" || m.ObservationID != "" || m.LogicalID != "" || m.SubjectMethod != "" || m.SubjectPath != "") {
		return m, errors.New("v3 HTTP service binding requires sourceRepositoryId, sourceServiceId and configReference, without operation fields")
	}
	if m.Status != "proposed" && m.Status != "accepted" && m.Status != "rejected" && m.Status != "stale" {
		return m, errors.New("invalid mapping status")
	}
	return m, nil
}

// BindingIdentityKey describes the logical scope of a v3 HTTP service binding.
// Target, status, evidence, observation and source revision are deliberately
// absent: changing any of those does not create a second binding.
func (m Mapping) BindingIdentityKey() string {
	if m.SchemaVersion != 3 {
		return ""
	}
	return strings.Join([]string{"http-service", m.Environment, m.SourceRepositoryID, m.SourceServiceID, m.ConfigReference}, "\x00")
}

// SuggestedBindingID uses the same stable hashing utility as source identities.
// Existing mapping IDs remain valid; this is a naming aid, not a migration.
func (m Mapping) SuggestedBindingID() string {
	if m.SchemaVersion != 3 {
		return ""
	}
	return stable("bind-", strings.Split(m.BindingIdentityKey(), "\x00")...)
}

// ValidateMappingSet enforces ID uniqueness within each project and prevents
// separate v3 files from asserting the same logical binding under other IDs.
func ValidateMappingSet(maps []Mapping) error {
	byID := map[string]Mapping{}
	byBinding := map[string]Mapping{}
	for _, m := range maps {
		idKey := m.ProjectID + "\x00" + m.ID
		if old, ok := byID[idKey]; ok {
			if m.SchemaVersion == 3 && old.SchemaVersion == 3 && m.BindingIdentityKey() == old.BindingIdentityKey() && m.TargetID != old.TargetID {
				return fmt.Errorf("conflicting targets for HTTP binding %q in project %q with duplicate mapping ID %q: %s targets %q; %s targets %q", m.BindingIdentityKey(), m.ProjectID, m.ID, old.Path, old.TargetID, m.Path, m.TargetID)
			}
			return fmt.Errorf("duplicate mapping ID %q in project %q: %s and %s", m.ID, m.ProjectID, old.Path, m.Path)
		}
		byID[idKey] = m
		if m.SchemaVersion != 3 {
			continue
		}
		key := m.ProjectID + "\x00" + m.BindingIdentityKey()
		if old, ok := byBinding[key]; ok {
			if old.TargetID != m.TargetID {
				return fmt.Errorf("conflicting targets for HTTP binding %q in project %q: %s targets %q; %s targets %q", m.BindingIdentityKey(), m.ProjectID, old.Path, old.TargetID, m.Path, m.TargetID)
			}
			return fmt.Errorf("duplicate HTTP binding identity in project %q: mappings %q and %q (%s and %s)", m.ProjectID, old.ID, m.ID, old.Path, m.Path)
		}
		byBinding[key] = m
	}
	return nil
}

// AppliesTo keeps a reviewed logical binding independent of observation revisions
// while requiring the same operation method and path.
func (m Mapping) AppliesTo(o Observation) bool {
	if o.EntityType != "http-outbound" {
		return false
	}
	if m.SchemaVersion == 1 {
		return m.ObservationID == o.ID
	}
	if m.SchemaVersion == 3 {
		return m.SourceRepositoryID == o.RepositoryID && m.SourceServiceID == o.Attributes["sourceServiceId"] && (m.ConfigReference == o.Attributes["baseURLReference"] || m.ConfigReference == o.Attributes["baseURLSelector"] || m.ConfigReference == o.Attributes["baseURLConfig"]) && (m.EnvironmentKey == "" || m.EnvironmentKey == o.Attributes["baseURLEnvironmentKey"] || m.EnvironmentKey == o.Attributes["baseURLConfig"])
	}
	return m.LogicalID == o.LogicalID && m.SubjectMethod == o.Attributes["method"] && m.SubjectPath == o.Attributes["path"]
}
func ListedMapping(root string, listed []string, path string) (string, error) {
	abs, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	for _, rel := range listed {
		p, err := filepath.EvalSymlinks(filepath.Join(root, rel))
		if err == nil && p == abs {
			return abs, nil
		}
	}
	return "", errors.New("mapping must be listed by the project manifest")
}
