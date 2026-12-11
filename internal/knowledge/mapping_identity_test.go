package knowledge

import (
	"strings"
	"testing"
)

func identityFixture() Mapping {
	return Mapping{SchemaVersion: 3, ID: "binding-one", ProjectID: "loan-pilot", Environment: "sit2", SourceRepositoryID: "orch", SourceServiceID: "orch", ConfigReference: "Account.BaseURL", EnvironmentKey: "ACCOUNT_BASE_URL", TargetID: "account", Status: "proposed", Evidence: []string{"source:a"}, Path: "one.yaml"}
}

func TestBindingIdentityStableAcrossLifecycle(t *testing.T) {
	base := identityFixture()
	key, suggested := base.BindingIdentityKey(), base.SuggestedBindingID()
	if key == "" || !strings.HasPrefix(suggested, "bind-") {
		t.Fatalf("missing v3 identity: %q %q", key, suggested)
	}
	updated := base
	updated.Status = "accepted"
	updated.TargetID = "account-new"
	updated.Evidence = []string{"source:new-revision", "human:review"}
	updated.EnvironmentKey = "ACCOUNT_URL_V2"
	if updated.BindingIdentityKey() != key || updated.SuggestedBindingID() != suggested {
		t.Fatal("mutable assertion, evidence, or environment key changed logical binding identity")
	}
	updated.Environment = "uat"
	if updated.BindingIdentityKey() == key || updated.SuggestedBindingID() == suggested {
		t.Fatal("environment scope did not change logical identity")
	}
}

func TestMappingSetDuplicateIDAndConflict(t *testing.T) {
	base := identityFixture()
	dup := base
	dup.Path = "two.yaml"
	if err := ValidateMappingSet([]Mapping{base, dup}); err == nil || !strings.Contains(err.Error(), "duplicate mapping ID") {
		t.Fatalf("duplicate ID: %v", err)
	}
	dup.TargetID = "other-account"
	if err := ValidateMappingSet([]Mapping{base, dup}); err == nil || !strings.Contains(err.Error(), "conflicting targets") {
		t.Fatalf("same ID conflicting target: %v", err)
	}
	dup.ID = "binding-two"
	if err := ValidateMappingSet([]Mapping{base, dup}); err == nil || !strings.Contains(err.Error(), "conflicting targets") {
		t.Fatalf("conflicting target: %v", err)
	}
	dup.TargetID = base.TargetID
	if err := ValidateMappingSet([]Mapping{base, dup}); err == nil || !strings.Contains(err.Error(), "duplicate HTTP binding identity") {
		t.Fatalf("duplicate logical binding: %v", err)
	}
	dup.ConfigReference = "Other.BaseURL"
	if err := ValidateMappingSet([]Mapping{base, dup}); err != nil {
		t.Fatalf("distinct config bindings: %v", err)
	}
}

func TestMappingIDsIsolatedByProject(t *testing.T) {
	base := identityFixture()
	other := base
	other.ProjectID = "dlp"
	other.Path = "dlp.yaml"
	other.TargetID = "another-account"
	if err := ValidateMappingSet([]Mapping{base, other}); err != nil {
		t.Fatalf("projects interfered: %v", err)
	}
	if other.SuggestedBindingID() != base.SuggestedBindingID() {
		t.Fatal("same logical scope in independent projects should have same suggested ID")
	}
}
