package tooling

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Descriptor struct {
	SchemaVersion  int      `yaml:"schemaVersion" json:"schemaVersion"`
	ID             string   `yaml:"id" json:"id"`
	Capability     string   `yaml:"capability" json:"capability"`
	Mode           string   `yaml:"mode" json:"mode"`
	Trust          string   `yaml:"trust" json:"trust"`
	InputSchema    string   `yaml:"inputSchema" json:"inputSchema"`
	OutputSchema   string   `yaml:"outputSchema" json:"outputSchema"`
	Prerequisites  []string `yaml:"prerequisites" json:"prerequisites"`
	TimeoutMs      int      `yaml:"timeoutMs" json:"timeoutMs"`
	MaxOutputBytes int      `yaml:"maxOutputBytes" json:"maxOutputBytes"`
}

type Registry struct {
	SchemaVersion int          `yaml:"schemaVersion" json:"schemaVersion"`
	Tools         []Descriptor `yaml:"tools" json:"tools"`
}

type Availability struct {
	Descriptor           Descriptor `json:"descriptor"`
	Available            bool       `json:"available"`
	MissingPrerequisites []string   `json:"missingPrerequisites"`
	InvocationMode       string     `json:"invocationMode"`
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)

func LoadRegistry(root string, extensions []string) (Registry, error) {
	registry := Registry{SchemaVersion: 1, Tools: []Descriptor{}}
	seen := map[string]bool{}
	for _, rel := range extensions {
		if filepath.Base(rel) != "tools.yaml" {
			continue
		}
		path := filepath.Join(root, rel)
		body, err := os.ReadFile(path)
		if err != nil {
			return Registry{}, err
		}
		if len(body) > 1<<20 {
			return Registry{}, errors.New("tool registry exceeds 1 MiB")
		}
		var node yaml.Node
		if err := yaml.Unmarshal(body, &node); err != nil {
			return Registry{}, err
		}
		if err := checkYAML(&node); err != nil {
			return Registry{}, err
		}
		dec := yaml.NewDecoder(bytes.NewReader(body))
		dec.KnownFields(true)
		var one Registry
		if err := dec.Decode(&one); err != nil {
			return Registry{}, err
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return Registry{}, errors.New("multiple tool registry documents are not allowed")
		}
		if one.SchemaVersion != 1 {
			return Registry{}, errors.New("tool registry schemaVersion must be 1")
		}
		for _, tool := range one.Tools {
			if err := Validate(tool); err != nil {
				return Registry{}, err
			}
			for _, schema := range []string{tool.InputSchema, tool.OutputSchema} {
				clean := filepath.Clean(schema)
				if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
					return Registry{}, fmt.Errorf("tool %s schema path escapes project", tool.ID)
				}
				full, err := filepath.EvalSymlinks(filepath.Join(root, clean))
				if err != nil || !strings.HasPrefix(full, root+string(filepath.Separator)) {
					return Registry{}, fmt.Errorf("tool %s schema path unavailable", tool.ID)
				}
			}
			if seen[tool.ID] {
				return Registry{}, fmt.Errorf("duplicate tool ID %s", tool.ID)
			}
			seen[tool.ID] = true
			registry.Tools = append(registry.Tools, tool)
		}
	}
	return registry, nil
}

func checkYAML(node *yaml.Node) error {
	if node.Kind == yaml.AliasNode {
		return errors.New("YAML aliases are not allowed")
	}
	if node.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i].Value
			if seen[key] {
				return fmt.Errorf("duplicate YAML key %s", key)
			}
			seen[key] = true
		}
	}
	for _, child := range node.Content {
		if err := checkYAML(child); err != nil {
			return err
		}
	}
	return nil
}

func Validate(d Descriptor) error {
	if d.SchemaVersion != 2 || !idPattern.MatchString(d.ID) || d.Capability == "" || d.InputSchema == "" || d.OutputSchema == "" {
		return errors.New("invalid v2 tool descriptor")
	}
	if d.Mode != "engine-managed" && d.Mode != "agent-managed" {
		return errors.New("invalid tool invocation mode")
	}
	if d.Trust != "read-only" && d.Trust != "local-write" && d.Trust != "external-write" {
		return errors.New("invalid tool trust")
	}
	if d.TimeoutMs < 1 || d.TimeoutMs > 300000 || d.MaxOutputBytes < 1 || d.MaxOutputBytes > 4<<20 {
		return errors.New("tool timeout or output limit out of range")
	}
	for _, prerequisite := range d.Prerequisites {
		if !strings.HasPrefix(prerequisite, "env:") || !idPattern.MatchString(strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(prerequisite, "env:"), "_", "-"))) {
			return errors.New("unsupported tool prerequisite")
		}
	}
	return nil
}

func EnvKey(id, suffix string) string {
	return "LATTICE_TOOL_" + strings.ToUpper(strings.NewReplacer("-", "_", ".", "_").Replace(id)) + "_" + suffix
}

func Inspect(d Descriptor) Availability {
	missing := []string{}
	if d.Mode == "agent-managed" {
		missing = append(missing, "agent-managed availability is not attested by Engine")
	} else {
		binary := os.Getenv(EnvKey(d.ID, "BIN"))
		if binary == "" || !filepath.IsAbs(binary) {
			missing = append(missing, "local binary path")
		} else if info, err := os.Stat(binary); err != nil || info.IsDir() || info.Mode()&0111 == 0 {
			missing = append(missing, "executable unavailable")
		}
	}
	for _, prerequisite := range d.Prerequisites {
		key := strings.TrimPrefix(prerequisite, "env:")
		if os.Getenv(key) == "" {
			missing = append(missing, prerequisite)
		}
	}
	return Availability{d, len(missing) == 0, missing, d.Mode}
}

// Invoke runs a locally configured binary directly. Its output is bounded and never persisted.
func Invoke(d Descriptor, input []byte) (json.RawMessage, error) {
	if d.Mode != "engine-managed" {
		return nil, errors.New("AGENT_MANAGED_TOOL")
	}
	if d.Trust != "read-only" {
		return nil, errors.New("APPROVAL_REQUIRED")
	}
	if os.Getenv(EnvKey(d.ID, "ALLOW")) != "1" {
		return nil, errors.New("TOOL_PERMISSION_DENIED")
	}
	if !Inspect(d).Available {
		return nil, errors.New("TOOL_UNAVAILABLE")
	}
	if len(input) > 1<<20 || !json.Valid(input) {
		return nil, errors.New("INVALID_TOOL_INPUT")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(d.TimeoutMs)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Getenv(EnvKey(d.ID, "BIN")))
	cmd.Stdin = bytes.NewReader(input)
	var output bytes.Buffer
	bounded := &boundedWriter{output: &output, max: d.MaxOutputBytes}
	cmd.Stdout = bounded
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, errors.New("TOOL_TIMEOUT")
		}
		if bounded.exceeded {
			return nil, errors.New("TOOL_OUTPUT_LIMIT")
		}
		return nil, errors.New("TOOL_EXECUTION_FAILED")
	}
	if !json.Valid(output.Bytes()) {
		return nil, errors.New("INVALID_TOOL_OUTPUT")
	}
	var envelope struct {
		SchemaVersion int  `json:"schemaVersion"`
		Redacted      bool `json:"redacted"`
	}
	if err := json.Unmarshal(output.Bytes(), &envelope); err != nil || envelope.SchemaVersion != 1 || !envelope.Redacted {
		return nil, errors.New("INVALID_TOOL_OUTPUT")
	}
	return json.RawMessage(bytes.TrimSpace(output.Bytes())), nil
}

var errOutputLimit = errors.New("tool output limit exceeded")

type boundedWriter struct {
	output   *bytes.Buffer
	max      int
	exceeded bool
}

func (w *boundedWriter) Write(p []byte) (int, error) {
	if w.output.Len()+len(p) > w.max {
		w.exceeded = true
		return 0, errOutputLimit
	}
	return w.output.Write(p)
}
