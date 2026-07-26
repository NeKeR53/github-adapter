package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestInstalledShimRoutesGhInvocation exercises the public executable seam:
// the ga binary is installed under the name gh and must route gh arguments.
func TestInstalledShimRoutesGhInvocation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell-based executable fixture is POSIX-only")
	}

	tmp := t.TempDir()
	gaPath := filepath.Join(tmp, "ga")
	build := exec.Command("go", "build", "-o", gaPath, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ga: %v\n%s", err, out)
	}

	nativeDir := filepath.Join(tmp, "native")
	if err := os.Mkdir(nativeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	nativeGh := filepath.Join(nativeDir, "gh")
	if err := os.WriteFile(nativeGh, []byte("#!/bin/sh\nprintf 'native-gh:%s\\n' \"$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	configDir := filepath.Join(tmp, "config")
	shimDir := filepath.Join(configDir, "shim")
	path := strings.Join([]string{shimDir, nativeDir, os.Getenv("PATH")}, string(os.PathListSeparator))
	env := append(os.Environ(), "GA_CONFIG_DIR="+configDir, "PATH="+path)
	setup := exec.Command(gaPath, "setup")
	setup.Env = env
	if out, err := setup.CombinedOutput(); err != nil {
		t.Fatalf("ga setup failed: %v\n%s", err, out)
	}

	cmd := exec.Command(filepath.Join(shimDir, "gh"), "pr", "list")
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("shim invocation failed: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "native-gh:pr list" {
		t.Fatalf("shim output = %q, want %q", got, "native-gh:pr list")
	}
}
