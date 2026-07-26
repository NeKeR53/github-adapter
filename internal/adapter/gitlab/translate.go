package gitlab

import (
	"fmt"
	"strings"
)

// ExitUnsupported is the stable exit status for an Unsupported Capability
// (ADR-0002). It is distinct from generic runtime failures so clients can
// detect the condition reliably.
const ExitUnsupported = 3

// Plan is the result of translating a gh invocation for GitLab.
type Plan struct {
	// GlabArgs are the arguments to pass to the native glab executable.
	GlabArgs []string
	// Entry is the matched compatibility-matrix entry.
	Entry Entry
}

// UnsupportedError is returned for a valid gh request whose capability does not
// exist on GitLab. It carries a stable message and exit status.
type UnsupportedError struct {
	Command string
	Reason  string
}

func (e *UnsupportedError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("unsupported capability for GitLab: %q (%s)", e.Command, e.Reason)
	}
	return fmt.Sprintf("unsupported capability for GitLab: %q", e.Command)
}

// commandPath extracts the leading subcommand words (before the first flag or
// positional value) from gh arguments, e.g. ["pr","create","--title","x"] ->
// "pr create".
func commandPath(args []string) (string, []string) {
	var words []string
	i := 0
	for ; i < len(args) && len(words) < 2; i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			break
		}
		words = append(words, a)
	}
	return strings.Join(words, " "), args[i:]
}

// Translate maps a gh invocation to a glab invocation using the compatibility
// matrix. Supported and Partial commands produce a Plan; Unsupported commands
// and unclassified commands return an UnsupportedError (ADR-0002).
func Translate(args []string) (*Plan, error) {
	if len(args) == 0 {
		return nil, &UnsupportedError{Command: "", Reason: "no command given"}
	}
	// `gh api <endpoint>` takes the endpoint as a positional; classify on the
	// "api" family and let mapAPI enforce the endpoint allowlist (ADR-0012).
	if args[0] == "api" {
		entry, _ := lookup("api")
		glabArgs, err := mapAPI(args[1:])
		if err != nil {
			return nil, err
		}
		return &Plan{GlabArgs: glabArgs, Entry: entry}, nil
	}
	// co is a one-word leaf alias for pr checkout; the following argument is a
	// target, not another command word.
	if args[0] == "co" {
		entry, _ := lookup("co")
		glabArgs, err := mapCommand("co", args[1:])
		if err != nil {
			return nil, err
		}
		return &Plan{GlabArgs: glabArgs, Entry: entry}, nil
	}
	path, rest := commandPath(args)
	entry, ok := lookup(path)
	if !ok {
		return nil, &UnsupportedError{Command: path, Reason: "not in the GitLab compatibility matrix"}
	}
	if entry.Support == Unsupported {
		return nil, &UnsupportedError{Command: entry.Command, Reason: entry.Note}
	}
	glabArgs, err := mapCommand(entry.Command, rest)
	if err != nil {
		return nil, err
	}
	return &Plan{GlabArgs: glabArgs, Entry: entry}, nil
}

// mapCommand converts a matched gh command and its remaining args into glab
// arguments. gh nouns map to glab equivalents (pr -> mr, run -> ci) with flag
// translation applied per command family.
func mapCommand(command string, rest []string) ([]string, error) {
	switch {
	case command == "pr":
		return append([]string{"mr"}, translateFlags(rest, prFlags)...), nil
	case command == "issue" || command == "label" || command == "release" || command == "variable":
		return append([]string{command}, rest...), nil
	case command == "run":
		return append([]string{"ci"}, rest...), nil
	case strings.HasPrefix(command, "pr "):
		return mapPR(strings.TrimPrefix(command, "pr "), rest)
	case command == "co":
		// gh alias for "pr checkout" -> glab mr checkout.
		return append([]string{"mr", "checkout"}, translateFlags(rest, prFlags)...), nil
	case command == "issue comment":
		return append([]string{"issue", "note"}, translateFlags(rest, noteFlags)...), nil
	case strings.HasPrefix(command, "issue "):
		return append([]string{"issue", verb(command, "issue ")}, translateFlags(rest, issueFlags)...), nil
	case strings.HasPrefix(command, "repo "):
		return append([]string{"repo", verb(command, "repo ")}, translateFlags(rest, repoFlags)...), nil
	case strings.HasPrefix(command, "release "):
		return append([]string{"release", verb(command, "release ")}, translateFlags(rest, nil)...), nil
	case strings.HasPrefix(command, "label "):
		return append([]string{"label", verb(command, "label ")}, translateFlags(rest, nil)...), nil
	case strings.HasPrefix(command, "variable "):
		return append([]string{"variable", verb(command, "variable ")}, translateFlags(rest, nil)...), nil
	case strings.HasPrefix(command, "run "):
		return append([]string{"ci", verb(command, "run ")}, translateFlags(rest, nil)...), nil
	case strings.HasPrefix(command, "auth "):
		return append([]string{"auth", verb(command, "auth ")}, rest...), nil
	case strings.HasPrefix(command, "config "):
		return append([]string{"config", verb(command, "config ")}, rest...), nil
	default:
		return nil, &UnsupportedError{Command: command, Reason: "no glab mapping"}
	}
}

// mapPR translates gh pr subcommands to glab mr, including verb remaps
// (checkout -> checkout, ready -> update --ready).
func mapPR(sub string, rest []string) ([]string, error) {
	switch sub {
	case "ready":
		return append([]string{"mr", "update", "--ready"}, translateFlags(rest, prFlags)...), nil
	case "review":
		for i, arg := range rest {
			switch arg {
			case "--request-changes":
				return nil, &UnsupportedError{Command: "pr review", Reason: "GitLab has no request-changes review state"}
			case "--approve":
				remaining := append([]string{}, rest[:i]...)
				remaining = append(remaining, rest[i+1:]...)
				return append([]string{"mr", "approve"}, translateFlags(remaining, prFlags)...), nil
			}
		}
		return append([]string{"mr", "note"}, translateFlags(rest, noteFlags)...), nil
	default:
		return append([]string{"mr", sub}, translateFlags(rest, prFlags)...), nil
	}
}

func verb(command, prefix string) string {
	return strings.TrimPrefix(command, prefix)
}

// flagMap renames gh flags to their glab equivalents. A mapping to "" drops the
// flag; absence keeps it unchanged.
type flagMap map[string]string

var prFlags = flagMap{
	"--base": "--target-branch",
	"--head": "--source-branch",
	"--body": "--description",
	"-B":     "--target-branch",
	"-H":     "--source-branch",
	"-b":     "--description",
}

var issueFlags = flagMap{
	"--body": "--description",
	"-b":     "--description",
}

var noteFlags = flagMap{
	"--body":    "--message",
	"-b":        "--message",
	"--comment": "",
}

var repoFlags = flagMap{}

// translateFlags applies a flagMap to args, supporting both "--flag value" and
// "--flag=value" forms while leaving positionals untouched.
func translateFlags(args []string, m flagMap) []string {
	if m == nil {
		return args
	}
	out := make([]string, 0, len(args))
	for _, a := range args {
		if repl, ok := m[a]; ok {
			if repl != "" {
				out = append(out, repl)
			}
			continue
		}
		if !strings.HasPrefix(a, "--") {
			out = append(out, a)
			continue
		}
		name, value, hasValue := strings.Cut(a, "=")
		repl, ok := m[name]
		if !ok {
			out = append(out, a)
			continue
		}
		if repl == "" {
			continue
		}
		if hasValue {
			out = append(out, repl+"="+value)
		} else {
			out = append(out, repl)
		}
	}
	return out
}
