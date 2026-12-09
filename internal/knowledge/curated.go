package knowledge

import (
	"bytes"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"lattice/internal/project"
	"os"
	"regexp"
	"strings"
)

type CuratedSource struct {
	RepositoryID   string `yaml:"repositoryId" json:"repositoryId"`
	SourceRevision string `yaml:"sourceRevision" json:"sourceRevision"`
	LogicalID      string `yaml:"logicalId" json:"logicalId"`
}

type CuratedClaim struct {
	SchemaVersion int             `yaml:"schemaVersion" json:"schemaVersion"`
	ID            string          `yaml:"id" json:"id"`
	ProjectID     string          `yaml:"projectId" json:"projectId"`
	Owner         string          `yaml:"owner" json:"owner"`
	Statement     string          `yaml:"statement" json:"statement"`
	SourceRefs    []CuratedSource `yaml:"sourceRefs" json:"sourceRefs"`
	MappingIDs    []string        `yaml:"mappingIds,omitempty" json:"mappingIds,omitempty"`
}

var revisionPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func LoadCurated(path, projectID string) (CuratedClaim, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return CuratedClaim{}, err
	}
	if len(data) > 1<<20 {
		return CuratedClaim{}, errors.New("curated claim exceeds 1 MiB")
	}
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return CuratedClaim{}, err
	}
	if err := checkYAML(&node); err != nil {
		return CuratedClaim{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var claim CuratedClaim
	if err := dec.Decode(&claim); err != nil {
		return CuratedClaim{}, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return CuratedClaim{}, errors.New("multiple YAML documents are not allowed")
	}
	if claim.SchemaVersion != 1 || claim.ProjectID != projectID || !project.ValidID(claim.ID) || strings.TrimSpace(claim.Owner) == "" || strings.TrimSpace(claim.Statement) == "" || len(claim.SourceRefs) == 0 {
		return CuratedClaim{}, errors.New("curated claim missing required fields or wrong project")
	}
	for _, ref := range claim.SourceRefs {
		if !project.ValidID(ref.RepositoryID) || !project.ValidID(ref.LogicalID) || !revisionPattern.MatchString(ref.SourceRevision) {
			return CuratedClaim{}, fmt.Errorf("invalid source reference in claim %s", claim.ID)
		}
	}
	for _, id := range claim.MappingIDs {
		if !project.ValidID(id) {
			return CuratedClaim{}, fmt.Errorf("invalid mapping ID in claim %s", claim.ID)
		}
	}
	return claim, nil
}
