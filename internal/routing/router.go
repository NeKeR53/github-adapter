// Package routing executes a gh-compatible invocation against the Active
// Provider, either by transparent pass-through to the native gh (ADR-0001) or
// by launching a Provider Adapter executable (ADR-0003).
package routing

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/alexandre/githubadapter/internal/config"
	"github.com/alexandre/githubadapter/internal/provider"
	"github.com/alexandre/githubadapter/internal/shim"
)

// Invocation describes one gh-compatible call to route.
type Invocation struct {
	// Args are the gh arguments (excluding argv[0]).
	Args []string
	// Dir is the working directory used for provider resolution and the child
	// process. Empty means the current directory.
	Dir    string
	Stdin  *os.File
	Stdout *os.File
	Stderr *os.File
	// Env is the environment passed to the child. Nil inherits os.Environ.
	Env []string
}

// UnavailableProviderError reports that a configured provider's required
// executable cannot be resolved through PATH. Selecting it fails explicitly and
// never falls back to another provider (see Unavailable Provider in CONTEXT.md).
type UnavailableProviderError struct {
	Provider   string
	Executable string
}

func (e *UnavailableProviderError) Error() string {
	return fmt.Sprintf("provider %q is unavailable: executable %q not found on PATH",
		e.Provider, e.Executable)
}

// Route resolves the Active Provider for inv.Dir and executes the invocation,
// returning the child's exit code. It preserves standard streams, environment,
// and exit status without transforming results (ADR-0001/0003).
func Route(inv Invocation) (int, error) {
	cfg, err := config.Load()
	if err != nil {
		return 1, err
	}
	active, err := provider.Resolve(inv.Dir, cfg)
	if err != nil {
		return 1, err
	}
	return routeTo(active, inv)
}

func routeTo(active *provider.Active, inv Invocation) (int, error) {
	switch active.Kind {
	case provider.KindGitHubPassthrough:
		return execGitHub(inv)
	case provider.KindAdapter:
		return execAdapter(active, inv)
	default:
		return 1, fmt.Errorf("unhandled provider kind for %q", active.Name)
	}
}

// execGitHub delegates transparently to the next real gh outside the shim
// directory (ADR-0001/0010).
func execGitHub(inv Invocation) (int, error) {
	shimDir, err := shim.Dir()
	if err != nil {
		return 1, err
	}
	ghPath, err := lookPathExcluding("gh", []string{shimDir})
	if err != nil {
		return 1, fmt.Errorf("native gh not found: install the GitHub CLI: %w", err)
	}
	return run(ghPath, inv)
}

// execAdapter launches the Provider Adapter with the original arguments,
// working directory, environment, and standard streams (ADR-0003). A missing
// adapter executable is an Unavailable Provider failure.
func execAdapter(active *provider.Active, inv Invocation) (int, error) {
	adapterPath, err := lookPath(active.Executable)
	if err != nil {
		return 1, &UnavailableProviderError{Provider: active.Name, Executable: active.Executable}
	}
	return run(adapterPath, inv)
}

func run(path string, inv Invocation) (int, error) {
	cmd := exec.Command(path, inv.Args...)
	cmd.Dir = inv.Dir
	cmd.Stdin = orStd(inv.Stdin, os.Stdin)
	cmd.Stdout = orStd(inv.Stdout, os.Stdout)
	cmd.Stderr = orStd(inv.Stderr, os.Stderr)
	if inv.Env != nil {
		cmd.Env = inv.Env
	}
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), nil
	}
	return 1, fmt.Errorf("run %s: %w", path, err)
}

func orStd(f *os.File, def *os.File) *os.File {
	if f != nil {
		return f
	}
	return def
}
