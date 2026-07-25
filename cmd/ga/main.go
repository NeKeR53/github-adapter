// Command ga is the control command that configures which Git Provider serves a
// repository and manages the gh shim (see CONTEXT.md and the ADRs in docs/adr).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexandre/githubadapter/internal/cli"
	"github.com/alexandre/githubadapter/internal/routing"
)

func main() {
	os.Exit(realMain(os.Args[0], os.Args[1:]))
}

// realMain lets the same executable serve both public entry points. ga setup
// installs this binary under the name gh, so dispatching on argv[0] is what
// turns that installed shim into the Compatibility CLI (ADR-0010).
func realMain(argv0 string, args []string) int {
	name := strings.ToLower(filepath.Base(argv0))
	if name == "gh" || name == "gh.exe" {
		wd, _ := os.Getwd()
		code, err := routing.Route(routing.Invocation{
			Args:   args,
			Dir:    wd,
			Stdin:  os.Stdin,
			Stdout: os.Stdout,
			Stderr: os.Stderr,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "gh: %v\n", err)
		}
		return code
	}

	return cli.Run(args, cli.Streams{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
}
