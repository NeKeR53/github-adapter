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
