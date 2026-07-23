package provider

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/alexandre/githubadapter/internal/config"
)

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

func TestResolveDefaultsToGitHub(t *testing.T) {
	t.Setenv("GA_CONFIG_DIR", t.TempDir())
	dir := initRepo(t)
	cfg := config.Default()
	active, err := Resolve(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if active.Name != config.BuiltinGitHub || active.Kind != KindGitHubPassthrough {
		t.Fatalf("got %+v", active)
	}
	if active.Source != SourceGlobalDefault {
		t.Fatalf("source = %v", active.Source)
	}
}

func TestRepositorySelectionWins(t *testing.T) {
	t.Setenv("GA_CONFIG_DIR", t.TempDir())
	dir := initRepo(t)
	cfg := config.Default()
	cfg.DefaultProvider = config.BuiltinGitHub
	if err := config.WriteSelection(dir, config.BuiltinGitLab); err != nil {
		t.Fatal(err)
	}
	active, err := Resolve(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if active.Name != config.BuiltinGitLab || active.Kind != KindAdapter {
		t.Fatalf("got %+v", active)
	}
	if active.Executable != config.GitLabAdapterExecutable {
		t.Fatalf("executable = %q", active.Executable)
	}
	if active.Source != SourceRepository {
		t.Fatalf("source = %v", active.Source)
	}
}

func TestGlobalDefaultCustomProvider(t *testing.T) {
	t.Setenv("GA_CONFIG_DIR", t.TempDir())
	dir := initRepo(t)
	cfg := config.Default()
	cfg.DefaultProvider = "acme"
	cfg.Providers["acme"] = config.ProviderDef{Executable: "ga-provider-acme"}
	active, err := Resolve(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if active.Executable != "ga-provider-acme" {
		t.Fatalf("executable = %q", active.Executable)
	}
}

func TestUnknownProviderError(t *testing.T) {
	t.Setenv("GA_CONFIG_DIR", t.TempDir())
	dir := initRepo(t)
	if err := config.WriteSelection(dir, "ghost"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	_, err := Resolve(dir, cfg)
	if _, ok := err.(*ErrUnknownProvider); !ok {
		t.Fatalf("expected ErrUnknownProvider, got %v", err)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("GA_CONFIG_DIR", tmp)
	cfg := config.Default()
	cfg.DefaultProvider = config.BuiltinGitLab
	cfg.Providers["acme"] = config.ProviderDef{Executable: "ga-provider-acme"}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "config.json")); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.EffectiveDefault() != config.BuiltinGitLab {
		t.Fatalf("default = %q", loaded.EffectiveDefault())
	}
	if loaded.Providers["acme"].Executable != "ga-provider-acme" {
		t.Fatalf("custom provider lost: %+v", loaded.Providers)
	}
}
