package gitlab

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alexandre/githubadapter/internal/ghcontract"
)

// TestMatrixCommandsExistInContract enforces that every classified command in
// the GitLab compatibility matrix names a real gh command from the
// machine-readable contract. This keeps the matrix honest against the pinned gh
// surface (ADR-0002/0006).
func TestMatrixCommandsExistInContract(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..")
	c, err := ghcontract.Load(filepath.Join(root, "contract", "gh-contract.json"))
	if err != nil {
		t.Skipf("contract manifest unavailable (run gen-contract): %v", err)
	}
	valid := map[string]bool{}
	for _, cmd := range c.Commands {
		valid[cmd.Path] = true
	}
	for _, e := range Matrix() {
		if !valid[e.Command] {
			t.Errorf("matrix command %q is not in the gh %s contract", e.Command, c.GhVersion)
		}
	}
}

// TestAdvertisedCommandsHaveTranslation prevents the compatibility matrix from
// promising a command family that mapCommand cannot produce. API is excluded
// because its translation necessarily requires a concrete allowlisted endpoint.
func TestAdvertisedCommandsHaveTranslation(t *testing.T) {
	for _, entry := range Matrix() {
		if entry.Support == Unsupported || entry.Command == "api" {
			continue
		}
		if _, err := Translate(strings.Fields(entry.Command)); err != nil {
			t.Errorf("matrix advertises %q as %s, but translation fails: %v", entry.Command, entry.Support, err)
		}
	}
}

// TestMatrixIsExhaustive enforces ADR-0002: every leaf command in the pinned gh
// contract must be classified in the matrix (supported, partial, or
// unsupported). No command-surface entry may be left unclassified.
func TestMatrixIsExhaustive(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..")
	c, err := ghcontract.Load(filepath.Join(root, "contract", "gh-contract.json"))
	if err != nil {
		t.Skipf("contract manifest unavailable (run gen-contract): %v", err)
	}
	classified := map[string]bool{}
	for _, e := range Matrix() {
		classified[e.Command] = true
	}
	var missing []string
	for _, cmd := range c.Commands {
		if cmd.IsGroup {
			continue
		}
		if !classified[cmd.Path] {
			missing = append(missing, cmd.Path)
		}
		// Every leaf must also resolve through Classify with a known family.
		if _, ok := Classify(cmd.Path); !ok {
			t.Errorf("leaf command %q has no classification (unknown family)", cmd.Path)
		}
	}
	if len(missing) > 0 {
		t.Errorf("matrix is not exhaustive; %d unclassified commands, e.g. %v",
			len(missing), first(missing, 10))
	}
}

func first(s []string, n int) []string {
	if len(s) < n {
		return s
	}
	return s[:n]
}
