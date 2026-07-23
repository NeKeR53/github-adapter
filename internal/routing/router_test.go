package routing

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/alexandre/githubadapter/internal/config"
)

// writeFakeExe writes a fake executable that echoes a marker plus its args, used
// to keep CI deterministic without network access (ADR-0015).
func writeFakeExe(t *testing.T, dir, name, marker string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake shell exe not supported on windows in this test")
	}
	p := filepath.Join(dir, name)
	script := "#!/bin/sh\necho \"" + marker + " $@\"\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}
	return dir
}

func TestRouteGitHubPassthrough(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("GA_CONFIG_DIR", cfgDir)
	binDir := t.TempDir()
	writeFakeExe(t, binDir, "gh", "FAKE_GH")
	t.Setenv("PATH", binDir)

	repo := initRepo(t)
	code, err := Route(Invocation{
		Args: []string{"pr", "list"},
		Dir:  repo,
	})
	if err != nil {
		t.Fatalf("route error: %v", err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
}

func TestRouteGitLabAdapter(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("GA_CONFIG_DIR", cfgDir)
	binDir := t.TempDir()
	writeFakeExe(t, binDir, config.GitLabAdapterExecutable, "FAKE_ADAPTER")
	t.Setenv("PATH", binDir)

	repo := initRepo(t)
	if err := config.WriteSelection(repo, config.BuiltinGitLab); err != nil {
		t.Fatal(err)
	}
	code, err := Route(Invocation{Args: []string{"pr", "list"}, Dir: repo})
	if err != nil {
		t.Fatalf("route error: %v", err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
}

func TestRouteUnavailableProvider(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("GA_CONFIG_DIR", cfgDir)
	binDir := t.TempDir() // no adapter present
	t.Setenv("PATH", binDir)

	repo := initRepo(t)
	if err := config.WriteSelection(repo, config.BuiltinGitLab); err != nil {
		t.Fatal(err)
	}
	_, err := Route(Invocation{Args: []string{"pr", "list"}, Dir: repo})
	if _, ok := err.(*UnavailableProviderError); !ok {
		t.Fatalf("expected UnavailableProviderError, got %v", err)
	}
}
