// Command ga-provider-gitlab is the official GitLab Provider Adapter. It
// receives the original gh arguments, working directory, environment, and
// standard streams from ga and reproduces the pinned gh Compatibility Contract
// by driving the native glab CLI (ADR-0005/0014).
package main

import (
	"os"

	"github.com/alexandre/githubadapter/internal/adapter/gitlab"
)

func main() {
	os.Exit(gitlab.Run(os.Args[1:], gitlab.IO{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Stdin:  os.Stdin,
	}))
}
