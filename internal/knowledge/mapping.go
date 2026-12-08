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
	SchemaVersion int      `yaml:"schemaVersion" json:"schemaVersion"`
	ID            string   `yaml:"id" json:"id"`
	ProjectID     string   `yaml:"projectId" json:"projectId"`
	Environment   string   `yaml:"environment" json:"environment"`
	ObservationID string   `yaml:"observationId" json:"observationId"`
	TargetID      string   `yaml:"targetId" json:"targetId"`
	Status        string   `yaml:"status" json:"status"`
	Evidence      []string `yaml:"evidence" json:"evidence"`
	Path          string   `yaml:"-" json:"-"`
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
	if m.SchemaVersion != 1 || m.ProjectID != projectID || !project.ValidID(m.ID) || !project.ValidID(m.ObservationID) || !project.ValidID(m.TargetID) || strings.TrimSpace(m.Environment) == "" || len(m.Evidence) == 0 {
		return m, errors.New("mapping missing required v1 fields or wrong project")
	}
	if m.Status != "proposed" && m.Status != "accepted" && m.Status != "rejected" && m.Status != "stale" {
		return m, errors.New("invalid mapping status")
	}
	return m, nil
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
