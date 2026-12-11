package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const SchemaVersion = 1

var ErrProjectNotSelected = errors.New("project not selected")
var ErrProjectNotFound = errors.New("project not registered")
var ErrInvalidManifest = errors.New("registered manifest invalid")
var ErrProjectConflict = errors.New("registered project ID mismatch")

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)
var shaPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Manifest is the human-authored, shareable project entry point.
type Manifest struct {
	SchemaVersion    int          `yaml:"schemaVersion" json:"schemaVersion"`
	ProjectID        string       `yaml:"projectId" json:"projectId"`
	Name             string       `yaml:"name" json:"name"`
	Environment      string       `yaml:"environment,omitempty" json:"environment,omitempty"`
	Repositories     []Repository `yaml:"repositories" json:"repositories"`
	Mappings         []string     `yaml:"mappings,omitempty" json:"mappings,omitempty"`
	CuratedKnowledge []string     `yaml:"curatedKnowledge,omitempty" json:"curatedKnowledge,omitempty"`
	Extensions       []string     `yaml:"extensions,omitempty" json:"extensions,omitempty"`
	Path             string       `yaml:"-" json:"-"`
}
type Repository struct {
	ID         string   `yaml:"id" json:"id"`
	Source     string   `yaml:"source" json:"source"`
	DesiredRef string   `yaml:"desiredRef" json:"desiredRef"`
	Language   string   `yaml:"language,omitempty" json:"language,omitempty"`
	Services   []string `yaml:"services,omitempty" json:"services,omitempty"`
}

type LocalConfig struct {
	SchemaVersion    int               `yaml:"schemaVersion" json:"schemaVersion"`
	ActiveProject    string            `yaml:"activeProject,omitempty" json:"activeProject,omitempty"`
	ProjectManifests map[string]string `yaml:"projectManifests" json:"projectManifests"`
	RepositoryPaths  map[string]string `yaml:"repositoryPaths" json:"repositoryPaths"`
}

func NewConfig() LocalConfig {
	return LocalConfig{SchemaVersion: SchemaVersion, ProjectManifests: map[string]string{}, RepositoryPaths: map[string]string{}}
}
func ValidID(id string) bool { return idPattern.MatchString(id) }

func decode(data []byte, out any) error {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return err
	}
	if err := checkKeys(&node); err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("multiple YAML documents are not allowed")
	}
	return nil
}
func checkKeys(n *yaml.Node) error {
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
		if err := checkKeys(c); err != nil {
			return err
		}
	}
	return nil
}
func LoadManifest(path string) (Manifest, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return Manifest{}, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return Manifest{}, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := decode(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("manifest YAML: %w", err)
	}
	m.Path = abs
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}
func (m Manifest) Validate() error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("manifest schemaVersion must be %d", SchemaVersion)
	}
	if !ValidID(m.ProjectID) {
		return errors.New("invalid projectId")
	}
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("name is required")
	}
	if len(m.Repositories) == 0 {
		return errors.New("at least one repository is required")
	}
	ids := map[string]bool{}
	for _, r := range m.Repositories {
		if !ValidID(r.ID) {
			return fmt.Errorf("invalid repository ID %q", r.ID)
		}
		if ids[r.ID] {
			return fmt.Errorf("duplicate repository ID %q", r.ID)
		}
		ids[r.ID] = true
		if strings.TrimSpace(r.Source) == "" {
			return fmt.Errorf("repository %s source is required", r.ID)
		}
		if !validRef(r.DesiredRef) {
			return fmt.Errorf("repository %s desiredRef is invalid", r.ID)
		}
		for _, s := range r.Services {
			if !ValidID(s) {
				return fmt.Errorf("repository %s has invalid service ID %q", r.ID, s)
			}
		}
	}
	root := filepath.Dir(m.Path)
	for _, entry := range append(append(append([]string{}, m.Mappings...), m.CuratedKnowledge...), m.Extensions...) {
		if err := checkSharedPath(root, entry); err != nil {
			return err
		}
	}
	return nil
}
func validRef(ref string) bool {
	return ref != "" && !strings.HasPrefix(ref, "-") && !strings.HasPrefix(ref, "/") && !strings.Contains(ref, "..") && !strings.ContainsAny(ref, " \t\n\\~^:?*[")
}
func checkSharedPath(root, path string) error {
	if path == "" || filepath.IsAbs(path) {
		return fmt.Errorf("shared path must be relative: %q", path)
	}
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if part == ".." {
			return fmt.Errorf("shared path escapes project: %q", path)
		}
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	realPath, err := filepath.EvalSymlinks(filepath.Join(root, path))
	if err != nil {
		return fmt.Errorf("shared path %q: %w", path, err)
	}
	rel, err := filepath.Rel(realRoot, realPath)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("shared path escapes project: %q", path)
	}
	info, err := os.Stat(realPath)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("shared path is a directory: %q", path)
	}
	return nil
}
func ConfigPath() (string, error) {
	if p := os.Getenv("LATTICE_CONFIG"); p != "" {
		return filepath.Abs(p)
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".config", "lattice", "config.yaml"), nil
}
func LoadConfig(path string) (LocalConfig, error) {
	c := NewConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := decode(data, &c); err != nil {
		return c, fmt.Errorf("local config YAML: %w", err)
	}
	if c.SchemaVersion != SchemaVersion {
		return c, fmt.Errorf("local config schemaVersion must be %d", SchemaVersion)
	}
	if c.ActiveProject != "" && !ValidID(c.ActiveProject) {
		return c, errors.New("invalid activeProject")
	}
	if c.ProjectManifests == nil {
		c.ProjectManifests = map[string]string{}
	}
	if c.RepositoryPaths == nil {
		c.RepositoryPaths = map[string]string{}
	}
	for id, path := range c.ProjectManifests {
		if !ValidID(id) || !filepath.IsAbs(path) {
			return c, fmt.Errorf("invalid project registration %q", id)
		}
	}
	for key, path := range c.RepositoryPaths {
		parts := strings.Split(key, "/")
		if len(parts) != 2 || !ValidID(parts[0]) || !ValidID(parts[1]) || !filepath.IsAbs(path) {
			return c, fmt.Errorf("invalid repository path registration %q", key)
		}
	}
	return c, nil
}
func SaveConfig(path string, c LocalConfig) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".config-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func Add(c *LocalConfig, m Manifest) error {
	if old, ok := c.ProjectManifests[m.ProjectID]; ok && old != m.Path {
		return fmt.Errorf("project ID %s is already registered at %s", m.ProjectID, old)
	}
	for id, path := range c.ProjectManifests {
		if id != m.ProjectID && path == m.Path {
			return fmt.Errorf("manifest is already registered as %s", id)
		}
	}
	c.ProjectManifests[m.ProjectID] = m.Path
	return nil
}
func Select(c LocalConfig, explicit string) (Manifest, error) {
	if explicit != "" {
		return LoadManifest(explicit)
	}
	if c.ActiveProject == "" {
		return Manifest{}, fmt.Errorf("%w: use --project or project use", ErrProjectNotSelected)
	}
	path, ok := c.ProjectManifests[c.ActiveProject]
	if !ok {
		return Manifest{}, fmt.Errorf("%w: active project %s", ErrProjectNotFound, c.ActiveProject)
	}
	m, err := LoadManifest(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("%w: %s: %v", ErrInvalidManifest, path, err)
	}
	if m.ProjectID != c.ActiveProject {
		return Manifest{}, fmt.Errorf("%w: registered %s, manifest %s", ErrProjectConflict, c.ActiveProject, m.ProjectID)
	}
	return m, nil
}
func RepositoryKey(projectID, repoID string) string { return projectID + "/" + repoID }
func Repo(m Manifest, id string) (Repository, bool) {
	for _, r := range m.Repositories {
		if r.ID == id {
			return r, true
		}
	}
	return Repository{}, false
}
func CanonicalCheckout(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("checkout path must be absolute")
	}
	abs, err := filepath.EvalSymlinks(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("checkout path is not a directory")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", abs, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("checkout is not a Git repository root: %w", err)
	}
	top, err := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	if err != nil {
		return "", err
	}
	if top != abs {
		return "", errors.New("checkout path must be the Git repository root")
	}
	return abs, nil
}
func ResolveRevision(checkout, ref string) (string, error) {
	if !validRef(ref) {
		return "", errors.New("invalid desiredRef")
	}
	root, err := CanonicalCheckout(checkout)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}").Output()
	if err != nil {
		return "", fmt.Errorf("source revision %q is unavailable locally: %w", ref, err)
	}
	sha := strings.TrimSpace(string(out))
	if !shaPattern.MatchString(sha) {
		return "", errors.New("Git returned an invalid SHA-1 revision")
	}
	return sha, nil
}
