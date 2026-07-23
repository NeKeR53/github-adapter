package ghcontract

import (
	"path/filepath"
	"runtime"
	"testing"
)

// manifestPath resolves contract/gh-contract.json relative to the repo root.
func manifestPath(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	return filepath.Join(root, "contract", "gh-contract.json")
}

func loadManifest(t *testing.T) *Contract {
	t.Helper()
	c, err := Load(manifestPath(t))
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	return c
}

func TestManifestPinnedVersion(t *testing.T) {
	c := loadManifest(t)
	if c.GhVersion != "2.92.0" {
		t.Fatalf("gh version = %q, want 2.92.0 (ADR-0004)", c.GhVersion)
	}
	if len(c.Commands) < 100 {
		t.Fatalf("expected the full command surface, got %d commands", len(c.Commands))
	}
}

func TestManifestKeyCommandsPresent(t *testing.T) {
	c := loadManifest(t)
	for _, path := range []string{"pr create", "issue list", "repo clone", "api", "auth status"} {
		if _, ok := c.Find(path); !ok {
			t.Errorf("contract missing command %q", path)
		}
	}
}

func TestManifestFlagsCaptured(t *testing.T) {
	c := loadManifest(t)
	prCreate, ok := c.Find("pr create")
	if !ok {
		t.Fatal("pr create missing")
	}
	want := map[string]bool{"title": false, "body": false, "base": false, "head": false, "draft": false}
	for _, f := range prCreate.Flags {
		if _, ok := want[f.Long]; ok {
			want[f.Long] = true
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("pr create contract missing flag --%s", name)
		}
	}
}

func TestManifestExitAndEnv(t *testing.T) {
	c := loadManifest(t)
	codes := map[int]bool{}
	for _, e := range c.ExitCodes {
		codes[e.Code] = true
	}
	for _, want := range []int{0, 1, 2, 4} {
		if !codes[want] {
			t.Errorf("contract missing exit code %d", want)
		}
	}
	hasToken := false
	for _, e := range c.Environment {
		if e.Name == "GH_TOKEN" {
			hasToken = true
		}
	}
	if !hasToken {
		t.Error("contract missing GH_TOKEN environment variable")
	}
}

func TestManifestJSONOutputSchema(t *testing.T) {
	c := loadManifest(t)
	prList, ok := c.Find("pr list")
	if !ok {
		t.Fatal("pr list missing")
	}
	if prList.Output == nil {
		t.Fatal("pr list has no output contract")
	}
	o := prList.Output
	if !o.SupportsJSON || !o.SupportsJQ || !o.SupportsTemplate {
		t.Fatalf("pr list output flags = %+v", o)
	}
	want := map[string]bool{"number": false, "title": false, "state": false, "url": false, "author": false}
	for _, f := range o.JSONFields {
		if _, ok := want[f]; ok {
			want[f] = true
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("pr list JSON schema missing field %q", name)
		}
	}
	// The field list must be sorted and unique for stable conformance.
	for i := 1; i < len(o.JSONFields); i++ {
		if o.JSONFields[i-1] >= o.JSONFields[i] {
			t.Fatalf("JSON fields not strictly sorted at %d: %q,%q",
				i, o.JSONFields[i-1], o.JSONFields[i])
		}
	}
}

func TestManifestTextOnlyCommandHasNoJSONFields(t *testing.T) {
	c := loadManifest(t)
	// pr create returns a URL as text and does not support --json.
	prCreate, ok := c.Find("pr create")
	if !ok {
		t.Fatal("pr create missing")
	}
	if prCreate.Output == nil {
		t.Fatal("pr create has no output contract")
	}
	if prCreate.Output.SupportsJSON {
		t.Errorf("pr create should not support --json")
	}
	if len(prCreate.Output.JSONFields) != 0 {
		t.Errorf("pr create should have no JSON fields, got %v", prCreate.Output.JSONFields)
	}
}
