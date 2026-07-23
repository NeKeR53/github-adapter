package gitlab

import (
	"fmt"
	"os/exec"
)

// doctor reports the adapter's dependency health: glab presence and whether it
// meets the required minimum version (ADR-0014). It returns 0 when healthy.
func doctor(io IO) int {
	fmt.Fprintf(io.Stdout, "ga-provider-gitlab (gh contract %s, requires glab >= %s)\n",
		ContractGhVersion(), MinGlabVersion)
	glabPath, err := exec.LookPath(GlabExecutable)
	if err != nil {
		fmt.Fprintf(io.Stdout, "  [!!] glab not found on PATH\n")
		return 1
	}
	fmt.Fprintf(io.Stdout, "  [ok] glab found at %s\n", glabPath)
	version, err := GlabVersion(glabPath)
	if err != nil {
		fmt.Fprintf(io.Stdout, "  [!!] %v\n", err)
		return 1
	}
	if err := CheckGlabVersion(glabPath); err != nil {
		fmt.Fprintf(io.Stdout, "  [!!] glab %s: %v\n", version, err)
		return 1
	}
	fmt.Fprintf(io.Stdout, "  [ok] glab %s meets minimum %s\n", version, MinGlabVersion)
	return 0
}
