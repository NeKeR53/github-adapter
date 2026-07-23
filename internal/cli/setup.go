package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/alexandre/githubadapter/internal/config"
	"github.com/alexandre/githubadapter/internal/provider"
	"github.com/alexandre/githubadapter/internal/shim"
)

// lookExec resolves an executable on PATH; a thin wrapper so tests can stub it.
var lookExec = func(name string) (string, error) {
	return exec.LookPath(name)
}

// gaBinaryPath returns the path of the currently running ga executable, used as
// the shim target.
func gaBinaryPath() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate ga executable: %w", err)
	}
	return p, nil
}

// cmdSetup installs the gh shim and reports how to prepend it to PATH
// (ADR-0010). The shim intercepts gh calls without overwriting the native CLI.
func cmdSetup(args []string, s Streams) int {
	ga, err := gaBinaryPath()
	if err != nil {
		return fail(s, err)
	}
	target, err := shim.Install(ga)
	if err != nil {
		return fail(s, err)
	}
	dir, _ := shim.Dir()
	fmt.Fprintf(s.Stdout, "Installed gh shim at %s\n", target)

	onPath, _ := shim.OnPath()
	if onPath {
		fmt.Fprintln(s.Stdout, "Shim directory is already on PATH.")
	} else {
		fmt.Fprintln(s.Stdout, "Add the shim directory to the front of your PATH:")
		fmt.Fprintf(s.Stdout, "  export PATH=\"%s:$PATH\"   # macOS/Linux shells\n", dir)
		fmt.Fprintf(s.Stdout, "  setx PATH \"%s;%%PATH%%\"     # Windows\n", dir)
	}
	fmt.Fprintln(s.Stdout, "Run 'ga doctor' to verify resolution order.")
	return 0
}

// cmdUninstall removes the gh shim; the PATH entry is reverted by the user.
func cmdUninstall(args []string, s Streams) int {
	if err := shim.Uninstall(); err != nil {
		return fail(s, err)
	}
	dir, _ := shim.Dir()
	fmt.Fprintln(s.Stdout, "Removed gh shim.")
	fmt.Fprintf(s.Stdout, "Remove the shim directory from PATH if you added it: %s\n", dir)
	return 0
}

// cmdDoctor verifies shim installation, PATH resolution order, and provider
// availability (ADR-0010).
func cmdDoctor(args []string, s Streams) int {
	ok := true
	dir, _ := shim.Dir()
	fmt.Fprintf(s.Stdout, "Shim directory: %s\n", dir)

	installed, err := shim.Installed()
	if err != nil {
		return fail(s, err)
	}
	if installed {
		fmt.Fprintln(s.Stdout, "  [ok] gh shim installed")
	} else {
		fmt.Fprintln(s.Stdout, "  [!!] gh shim not installed; run 'ga setup'")
		ok = false
	}

	onPath, _ := shim.OnPath()
	if onPath {
		fmt.Fprintln(s.Stdout, "  [ok] shim directory is on PATH")
	} else {
		fmt.Fprintln(s.Stdout, "  [!!] shim directory is not on PATH")
		ok = false
	}

	precedes, _ := shim.PrecedesNativeGh()
	if precedes {
		fmt.Fprintln(s.Stdout, "  [ok] shim resolves before native gh")
	} else if installed && onPath {
		fmt.Fprintln(s.Stdout, "  [!!] a native gh resolves before the shim; move the shim earlier on PATH")
		ok = false
	}

	if p, err := lookExec("gh"); err == nil {
		fmt.Fprintf(s.Stdout, "  gh resolves to: %s\n", p)
	} else {
		fmt.Fprintln(s.Stdout, "  [!!] no gh found on PATH (install the GitHub CLI for GitHub mode)")
	}

	cfg, err := config.Load()
	if err != nil {
		return fail(s, err)
	}
	fmt.Fprintf(s.Stdout, "Global default provider: %s\n", cfg.EffectiveDefault())
	if active, err := provider.Resolve(cwd(), cfg); err == nil {
		fmt.Fprintf(s.Stdout, "Active provider here: %s (%s)\n", active.Name, active.Source)
		if active.Executable != "" {
			if _, err := lookExec(active.Executable); err != nil {
				fmt.Fprintf(s.Stdout, "  [!!] adapter %q is unavailable on PATH\n", active.Executable)
				ok = false
			} else {
				fmt.Fprintf(s.Stdout, "  [ok] adapter %q available\n", active.Executable)
			}
		}
	} else {
		var unknown *provider.ErrUnknownProvider
		if errors.As(err, &unknown) {
			fmt.Fprintf(s.Stdout, "  [!!] %v\n", err)
			ok = false
		}
	}

	if !ok {
		return 1
	}
	fmt.Fprintln(s.Stdout, "All checks passed.")
	return 0
}
