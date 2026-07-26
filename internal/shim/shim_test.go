package shim

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledShimSurvivesSourceBinaryRemoval(t *testing.T) {
	t.Setenv("GA_CONFIG_DIR", t.TempDir())
	source := filepath.Join(t.TempDir(), "ga")
	if err := os.WriteFile(source, []byte("ga executable"), 0o755); err != nil {
		t.Fatal(err)
	}

	target, err := Install(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("installed shim depends on removed source binary: %v", err)
	}
	if string(got) != "ga executable" {
		t.Fatalf("installed shim content = %q", got)
	}
}
