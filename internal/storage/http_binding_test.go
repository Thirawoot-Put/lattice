package storage

import (
	"lattice/internal/knowledge"
	"testing"
)

func httpOutbound(id, revision, method, path, selector string) knowledge.Observation {
	return knowledge.Observation{ID: id, ProjectID: "demo", RepositoryID: "caller", SourceRevision: revision, EntityType: "http-outbound", Attributes: map[string]any{"sourceServiceId": "caller", "baseURLSelector": selector, "method": method, "path": path}}
}
func httpRoute(id, method, path string) knowledge.Observation {
	return knowledge.Observation{ID: id, ProjectID: "demo", RepositoryID: "target", EntityType: "http-route", Attributes: map[string]any{"serviceId": "target", "method": method, "path": path}, Quality: "known"}
}
func httpBinding(id, target, env string) knowledge.Mapping {
	return knowledge.Mapping{SchemaVersion: 3, ID: id, ProjectID: "demo", Environment: env, SourceRepositoryID: "caller", SourceServiceID: "caller", ConfigReference: "cfg.API.BaseURL", TargetID: target, Status: "accepted", Evidence: []string{"review:source"}}
}
func TestConfigurationBindingReuseAndEndpointStages(t *testing.T) {
	obs := []knowledge.Observation{
		httpOutbound("obs-one", "rev-a", "POST", "/one", "cfg.API.BaseURL"),
		httpOutbound("obs-two", "rev-a", "POST", "/missing", "cfg.API.BaseURL"),
		httpOutbound("obs-other", "rev-a", "POST", "/one", "cfg.Other.BaseURL"),
		httpRoute("route-one", "POST", "/one"),
	}
	bound := httpBinding("bind-one", "target", "sit2")
	got := Resolve("demo", "view-one", obs, []knowledge.Mapping{bound}, "sit2")
	by := map[string]Resolution{}
	for _, r := range got {
		by[r.ObservationIDs[0]] = r
	}
	if r := by["obs-one"]; r.Status != "resolved" || r.ServiceStatus != "resolved" || r.TargetID != "route-one" {
		t.Fatalf("resolved %#v", r)
	}
	if r := by["obs-two"]; r.Status != "unresolved" || r.ServiceStatus != "resolved" || r.ServiceTargetID != "target" || r.Reason != "no matching endpoint in mapped service" {
		t.Fatalf("service-only %#v", r)
	}
	if r := by["obs-other"]; r.ServiceStatus != "unresolved" {
		t.Fatalf("other config bound %#v", r)
	}
	changed := append([]knowledge.Observation(nil), obs...)
	changed[0] = httpOutbound("obs-new-revision", "rev-b", "PUT", "/one", "cfg.API.BaseURL")
	next := Resolve("demo", "view-two", changed, []knowledge.Mapping{bound}, "sit2")
	if next[0].ServiceStatus != "resolved" || next[0].Status != "unresolved" {
		t.Fatalf("revision/method change %#v", next[0])
	}
	isolated := Resolve("demo", "view-three", obs, []knowledge.Mapping{bound}, "uat")
	if isolated[0].ServiceStatus != "unresolved" {
		t.Fatalf("cross environment %#v", isolated[0])
	}
	otherProject := bound
	otherProject.ProjectID = "other-project"
	otherProject.TargetID = "other-target"
	separate := Resolve("demo", "view-project", obs, []knowledge.Mapping{bound, otherProject}, "sit2")
	if separate[0].ServiceStatus != "resolved" || separate[0].ServiceTargetID != "target" {
		t.Fatalf("cross-project mapping interfered: %#v", separate[0])
	}
	conflict := Resolve("demo", "view-four", obs, []knowledge.Mapping{bound, httpBinding("bind-other", "other-target", "sit2")}, "sit2")
	if conflict[0].ServiceStatus != "conflict" || conflict[0].Status != "conflict" {
		t.Fatalf("conflict %#v", conflict[0])
	}
	keyed := bound
	keyed.EnvironmentKey = "EXPECTED_URL"
	if mismatch := Resolve("demo", "view-key", obs, []knowledge.Mapping{keyed}, "sit2"); mismatch[0].ServiceStatus != "unresolved" {
		t.Fatalf("changed config key applied %#v", mismatch[0])
	}
	obs[0].Attributes["baseURLEnvironmentKey"] = "EXPECTED_URL"
	if matching := Resolve("demo", "view-key-match", obs, []knowledge.Mapping{keyed}, "sit2"); matching[0].ServiceStatus != "resolved" {
		t.Fatalf("matching config key not applied %#v", matching[0])
	}
	bound.Status = "proposed"
	proposed := Resolve("demo", "view-five", obs, []knowledge.Mapping{bound}, "sit2")
	if proposed[0].ServiceStatus != "unresolved" {
		t.Fatalf("proposed applied %#v", proposed[0])
	}
}
