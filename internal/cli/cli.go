// Package cli implements the `ga` control command surface.
package cli

import (
	"fmt"
	"io"
)

// Streams collects the output writers used by ga so commands stay testable.
type Streams struct {
	Stdout io.Writer
	Stderr io.Writer
}

// command is one ga subcommand.
type command struct {
	name    string
	summary string
	run     func(args []string, s Streams) int
}

func commands() []command {
	return []command{
		{"use", "Set the provider for this repository (Repository Selection)", cmdUse},
		{"default", "Show or set the Global Default provider", cmdDefault},
		{"provider", "Show the Active Provider for this repository", cmdProvider},
		{"providers", "List built-in and Custom Providers", cmdProviders},
		{"custom", "Declare or remove a Custom Provider", cmdCustom},
		{"setup", "Install the gh shim and prepend it to PATH", cmdSetup},
		{"uninstall", "Remove the gh shim and revert the PATH entry", cmdUninstall},
		{"doctor", "Diagnose shim, PATH order, and provider availability", cmdDoctor},
		{"version", "Print ga and pinned gh contract versions", cmdVersion},
	}
}

// Run dispatches a ga invocation and returns its exit code.
func Run(args []string, s Streams) int {
	if len(args) == 0 {
		usage(s.Stdout)
		return 0
	}
	switch args[0] {
	case "-h", "--help", "help":
		usage(s.Stdout)
		return 0
	case "-v", "--version":
		return cmdVersion(nil, s)
	}
	for _, c := range commands() {
		if c.name == args[0] {
			return c.run(args[1:], s)
		}
	}
	fmt.Fprintf(s.Stderr, "ga: unknown command %q\nRun 'ga help' for usage.\n", args[0])
	return 2
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "ga configures which Git Provider serves a repository through the gh compatibility shim.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage: ga <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, c := range commands() {
		fmt.Fprintf(w, "  %-11s %s\n", c.name, c.summary)
	}
}
