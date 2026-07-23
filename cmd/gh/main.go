// Command gh is the Compatibility CLI shim installed ahead of the native
// GitHub CLI on PATH (ADR-0010). It routes every gh invocation to the Active
// Provider: transparent pass-through for GitHub, or a Provider Adapter for
// other providers.
package main

import (
	"fmt"
	"os"

	"github.com/alexandre/githubadapter/internal/routing"
)

func main() {
	os.Exit(realMain())
}

func realMain() int {
	wd, _ := os.Getwd()
	code, err := routing.Route(routing.Invocation{
		Args:   os.Args[1:],
		Dir:    wd,
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "gh: %v\n", err)
		return code
	}
	return code
}
