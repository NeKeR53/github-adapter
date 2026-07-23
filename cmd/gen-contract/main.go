// Command gen-contract derives the normative machine-readable Compatibility
// Contract from the pinned, installed gh binary and writes it to
// contract/gh-contract.json (ADR-0006/0017). A Provider Adapter targets this
// manifest to reproduce the full gh command surface (ADR-0003).
//
// Usage:
//
//	go run ./cmd/gen-contract              # uses gh on PATH
//	GH_BIN=/path/to/gh go run ./cmd/gen-contract
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/alexandre/githubadapter/internal/contract"
	"github.com/alexandre/githubadapter/internal/ghcontract"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen-contract:", err)
		os.Exit(1)
	}
}

func run() error {
	ghPath := os.Getenv("GH_BIN")
	if ghPath == "" {
		p, err := exec.LookPath("gh")
		if err != nil {
			return fmt.Errorf("gh not found on PATH; set GH_BIN to the pinned gh %s binary", contract.PinnedGhVersion)
		}
		ghPath = p
	}

	installed, err := ghVersion(ghPath)
	if err != nil {
		return err
	}
	if installed != contract.PinnedGhVersion {
		return fmt.Errorf("gh version %s does not match pinned contract version %s (ADR-0004); point GH_BIN at gh %s",
			installed, contract.PinnedGhVersion, contract.PinnedGhVersion)
	}

	c, err := ghcontract.Extract(ghPath, contract.GAVersion, contract.PinnedGhVersion, "2026-04-28")
	if err != nil {
		return err
	}

	out := filepath.Join("contract", "gh-contract.json")
	if err := ghcontract.WriteFile(c, out); err != nil {
		return err
	}
	// Keep the adapter's embedded copy in sync to avoid drift (see the GitLab
	// adapter embed test).
	embedded := filepath.Join("internal", "adapter", "gitlab", "contract", "gh-contract.json")
	if err := ghcontract.WriteFile(c, embedded); err != nil {
		return err
	}
	fmt.Printf("wrote %s: %d commands, %d global flags, %d env vars (gh %s)\n",
		out, len(c.Commands), len(c.GlobalFlags), len(c.Environment), c.GhVersion)
	return nil
}

func ghVersion(ghPath string) (string, error) {
	out, err := exec.Command(ghPath, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("run gh --version: %w", err)
	}
	// First line looks like: "gh version 2.92.0 (2026-04-28)".
	fields := strings.Fields(strings.SplitN(string(out), "\n", 2)[0])
	for i, f := range fields {
		if f == "version" && i+1 < len(fields) {
			return fields[i+1], nil
		}
	}
	return "", fmt.Errorf("could not parse gh version from %q", string(out))
}
