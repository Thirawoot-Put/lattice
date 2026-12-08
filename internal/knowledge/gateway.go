package knowledge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type gatewayDoc struct {
	SchemaVersion int `yaml:"schemaVersion"`
	Routes        []struct {
		Method          string `yaml:"method"`
		PublicPath      string `yaml:"publicPath"`
		UpstreamService string `yaml:"upstreamService"`
		UpstreamPath    string `yaml:"upstreamPath"`
		Environment     string `yaml:"environment"`
	} `yaml:"routes"`
}

func yamlKeys(n *yaml.Node) error {
	if n.Kind == yaml.AliasNode {
		return errors.New("gateway YAML aliases are not allowed")
	}
	if n.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if seen[k] {
				return fmt.Errorf("duplicate gateway YAML key %q", k)
			}
			seen[k] = true
		}
	}
	for _, c := range n.Content {
		if err := yamlKeys(c); err != nil {
			return err
		}
	}
	return nil
}
func analyzeGateway(projectID string, s Source) ([]Observation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := git(ctx, s.Checkout, "ls-tree", "-r", "--name-only", "-z", s.Revision)
	if err != nil {
		return nil, err
	}
	out := []Observation{}
	for _, part := range bytes.Split(raw, []byte{0}) {
		path := string(part)
		base := filepath.Base(path)
		if base != "gateway.routes.yaml" && base != "gateway.routes.yml" {
			continue
		}
		body, err := git(ctx, s.Checkout, "show", s.Revision+":"+path)
		if err != nil {
			return nil, err
		}
		if len(body) > 1<<20 {
			return nil, errors.New("gateway route file exceeds 1 MiB")
		}
		var node yaml.Node
		if err := yaml.Unmarshal(body, &node); err != nil {
			return nil, err
		}
		if err := yamlKeys(&node); err != nil {
			return nil, err
		}
		dec := yaml.NewDecoder(bytes.NewReader(body))
		dec.KnownFields(true)
		var doc gatewayDoc
		if err := dec.Decode(&doc); err != nil {
			return nil, err
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return nil, errors.New("multiple gateway YAML documents are not allowed")
		}
		if doc.SchemaVersion != 1 {
			return nil, errors.New("gateway route schemaVersion must be 1")
		}
		lines := []int{}
		if len(node.Content) > 0 {
			top := node.Content[0]
			for i := 0; i+1 < len(top.Content); i += 2 {
				if top.Content[i].Value == "routes" {
					for _, r := range top.Content[i+1].Content {
						lines = append(lines, r.Line)
					}
				}
			}
		}
		for i, r := range doc.Routes {
			if strings.TrimSpace(r.Method) == "" || r.PublicPath == "" || r.UpstreamService == "" || r.UpstreamPath == "" {
				return nil, fmt.Errorf("gateway route %d missing required fields", i)
			}
			line := 1
			if i < len(lines) {
				line = lines[i]
			}
			method := strings.ToUpper(r.Method)
			if !methodAllowed(method) {
				return nil, fmt.Errorf("gateway route %d has invalid HTTP method", i)
			}
			attrs := map[string]any{"method": method, "publicPath": r.PublicPath, "upstreamService": r.UpstreamService, "upstreamPath": r.UpstreamPath}
			if r.Environment != "" {
				attrs["environment"] = r.Environment
			}
			id := stable("obs-", projectID, s.RepositoryID, s.Revision, s.Profile, path, strconv.Itoa(line), "gateway-route")
			lid := stable("ent-", projectID, s.RepositoryID, path, method, r.PublicPath)
			out = append(out, Observation{1, id, projectID, s.RepositoryID, s.Revision, AnalyzerVersion, "gateway-route", lid, attrs, []Provenance{{"source", s.RepositoryID + "@" + s.Revision + ":" + path, line}}, "known"})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func methodAllowed(s string) bool {
	switch s {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	}
	return false
}
