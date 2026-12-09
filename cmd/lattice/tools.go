package main

import (
	"lattice/internal/project"
	"lattice/internal/tooling"
	"os"
	"path/filepath"
)

func toolCommand(op string, rest []string, explicit string, c project.LocalConfig) response {
	m, f := selectProject(c, explicit, op)
	if f != nil {
		return *f
	}
	id := ptr(m.ProjectID)
	registry, err := tooling.LoadRegistry(filepath.Dir(m.Path), m.Extensions)
	if err != nil {
		return failure(op, "INVALID_TOOL_REGISTRY", err.Error(), id)
	}
	if op == "tool.list" {
		if len(rest) != 2 {
			return failure(op, "INVALID_ARGUMENT", "tool list takes no arguments", id)
		}
		items := []tooling.Availability{}
		for _, descriptor := range registry.Tools {
			items = append(items, tooling.Inspect(descriptor))
		}
		return success(op, id, map[string]any{"tools": items}, "partial", nil, nil)
	}
	if len(rest) < 3 {
		return failure(op, "INVALID_ARGUMENT", "tool ID required", id)
	}
	var descriptor *tooling.Descriptor
	for i := range registry.Tools {
		if registry.Tools[i].ID == rest[2] {
			descriptor = &registry.Tools[i]
			break
		}
	}
	if descriptor == nil {
		return failure(op, "TOOL_NOT_FOUND", "tool is not declared by this project", id)
	}
	if op == "tool.inspect" {
		if len(rest) != 3 {
			return failure(op, "INVALID_ARGUMENT", "tool inspect requires one ID", id)
		}
		return success(op, id, tooling.Inspect(*descriptor), "partial", nil, nil)
	}
	if op != "tool.invoke" || len(rest) != 4 {
		return failure(op, "INVALID_ARGUMENT", "tool invoke requires ID and JSON input file", id)
	}
	info, err := os.Stat(rest[3])
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return failure(op, "INVALID_TOOL_INPUT", "input file unavailable, not regular, or exceeds 1 MiB", id)
	}
	input, err := os.ReadFile(rest[3])
	if err != nil {
		return failure(op, "INVALID_TOOL_INPUT", err.Error(), id)
	}
	output, err := tooling.Invoke(*descriptor, input)
	if err != nil {
		return failure(op, err.Error(), "tool invocation did not return a trusted result", id)
	}
	return success(op, id, map[string]any{"toolId": descriptor.ID, "output": output}, "partial", []string{"adapter output is a bounded provider observation, not an extracted source fact"}, nil)
}
