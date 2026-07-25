package gitlab

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

// GlabExecutable is the native GitLab CLI the adapter drives (ADR-0014).
const GlabExecutable = "glab"

// MinGlabVersion is the minimum glab version required by the commands this
// adapter uses (ADR-0014). Older versions fail explicitly.
const MinGlabVersion = "1.40.0"

// IO collects the adapter's standard streams.
type IO struct {
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
}

// scrubGitHubTokens removes GitHub credentials from the environment so they are
// never reinterpreted as GitLab credentials (ADR-0013). glab owns GitLab auth
// via GITLAB_TOKEN/GLAB_TOKEN.
func scrubGitHubTokens(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if hasKey(kv, "GH_TOKEN") || hasKey(kv, "GITHUB_TOKEN") ||
			hasKey(kv, "GH_ENTERPRISE_TOKEN") || hasKey(kv, "GITHUB_ENTERPRISE_TOKEN") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func hasKey(kv, key string) bool {
	return len(kv) > len(key) && kv[:len(key)] == key && kv[len(key)] == '='
}

// Run translates gh args and executes the corresponding glab command,
// preserving glab's streams and exit status. Unsupported Capability requests
// return ExitUnsupported without invoking glab (ADR-0002).
func Run(args []string, io IO) int {
	// The adapter exposes its own compatibility matrix so tooling and authors
	// can inspect the contract (ADR-0006).
	if len(args) > 0 && args[0] == "--ga-matrix" {
		printMatrix(io.Stdout)
		return 0
	}
	// The adapter self-reports its dependency health (ADR-0014), used by
	// `ga doctor` and adapter authors.
	if len(args) > 0 && args[0] == "--ga-doctor" {
		return doctor(io)
	}
	plan, err := Translate(args)
	if err != nil {
		var unsup *UnsupportedError
		if asUnsupported(err, &unsup) {
			fmt.Fprintf(io.Stderr, "ga-provider-gitlab: %v\n", unsup)
			return ExitUnsupported
		}
		fmt.Fprintf(io.Stderr, "ga-provider-gitlab: %v\n", err)
		return 1
	}
	glabPath, err := exec.LookPath(GlabExecutable)
	if err != nil {
		fmt.Fprintf(io.Stderr, "ga-provider-gitlab: required executable %q not found on PATH\n", GlabExecutable)
		return 1
	}
	// Enforce the minimum glab version the mapped commands require (ADR-0014).
	if err := CheckGlabVersion(glabPath); err != nil {
		fmt.Fprintf(io.Stderr, "ga-provider-gitlab: %v\n", err)
		return 1
	}
	cmd := exec.Command(glabPath, plan.GlabArgs...)
	cmd.Env = scrubGitHubTokens(os.Environ())
	cmd.Stdout = io.Stdout
	cmd.Stderr = io.Stderr
	cmd.Stdin = io.Stdin
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(io.Stderr, "ga-provider-gitlab: run glab: %v\n", err)
		return 1
	}
	return 0
}

func asUnsupported(err error, target **UnsupportedError) bool {
	u, ok := err.(*UnsupportedError)
	if ok {
		*target = u
	}
	return ok
}
