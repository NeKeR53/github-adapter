package gitlab

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/alexandre/githubadapter/internal/ghcontract"
)

// TestMatrixCommandsExistInContract enforces that every classified command in
// the GitLab compatibility matrix names a real gh command (or command group)
// from the machine-readable contract. This keeps the matrix honest against the
// pinned gh surface (ADR-0002/0006).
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
	for _, e := range Matrix {
		if !valid[e.Command] {
			t.Errorf("matrix command %q is not in the gh %s contract", e.Command, c.GhVersion)
		}
	}
}
