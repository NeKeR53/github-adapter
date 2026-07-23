// Command ga is the control command that configures which Git Provider serves a
// repository and manages the gh shim (see CONTEXT.md and the ADRs in docs/adr).
package main

import (
	"os"

	"github.com/alexandre/githubadapter/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Streams{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}))
}
