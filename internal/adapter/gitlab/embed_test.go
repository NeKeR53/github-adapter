package gitlab

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestEmbeddedContractMatchesCanonical guards against drift between the
// canonical contract manifest and the copy embedded in this adapter. Run
// `make contract` to regenerate both.
func TestEmbeddedContractMatchesCanonical(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..")
	canonical, err := os.ReadFile(filepath.Join(root, "contract", "gh-contract.json"))
	if err != nil {
		t.Skipf("canonical contract unavailable: %v", err)
	}
	if string(canonical) != string(embeddedContract) {
		t.Error("embedded contract differs from contract/gh-contract.json; run 'make contract'")
	}
}
