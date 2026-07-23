package ghcontract

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

// Extract crawls the pinned gh binary's help surface and builds the contract
// (ADR-0017). ghPath is the gh executable; version/released pin the contract
// (ADR-0004).
func Extract(ghPath, contractVersion, ghVersion, ghReleased string) (*Contract, error) {
	c := &Contract{
		ContractVersion: contractVersion,
		GhVersion:       ghVersion,
		GhReleased:      ghReleased,
		Source:          fmt.Sprintf("derived from the real gh %s --help surface (ADR-0017)", ghVersion),
		ProcessBehavior: ProcessBehavior{true, true, true, true, true},
		ExitCodes: []ExitCode{
			{0, "command completed successfully"},
			{1, "command failed for any reason"},
			{2, "command was cancelled"},
			{4, "command requires authentication"},
		},
		Environment: extractEnv(ghPath),
	}

	byPath := map[string]*Command{}
	if err := crawl(ghPath, "", byPath); err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(byPath))
	for p := range byPath {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		cmd := byPath[p]
		if p == "" {
			c.GlobalFlags = cmd.Flags
			continue
		}
		c.Commands = append(c.Commands, *cmd)
	}
	return c, nil
}

// runHelp invokes `gh <path> --help` and returns its combined output.
func runHelp(ghPath, path string) (string, error) {
	args := append(splitPath(path), "--help")
	cmd := exec.Command(ghPath, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	// gh --help exits 0; ignore benign non-zero from help topics.
	_ = cmd.Run()
	return out.String(), nil
}

func splitPath(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Fields(path)
}

// crawl recursively parses a command and its subcommands.
func crawl(ghPath, path string, out map[string]*Command) error {
	if _, seen := out[path]; seen {
		return nil
	}
	help, err := runHelp(ghPath, path)
	if err != nil {
		return err
	}
	cmd := parseHelp(path, help)
	out[path] = cmd
	// Leaf commands may expose a JSON output contract; capture it exactly
	// (ADR-0006).
	if !cmd.IsGroup {
		cmd.Output = extractOutput(ghPath, path, cmd)
	}
	for _, sub := range cmd.Subcommands {
		childPath := strings.TrimSpace(path + " " + sub)
		if err := crawl(ghPath, childPath, out); err != nil {
			return err
		}
		child := out[childPath]
		if child != nil {
			child.Summary = cmd.summaryFor(sub)
		}
	}
	return nil
}

var (
	sectionRe  = regexp.MustCompile(`^[A-Z][A-Z0-9 ]+$`)
	subEntryRe = regexp.MustCompile(`^\s{2}([a-z][a-z0-9-]*):\s+(.*)$`)
	usageRe    = regexp.MustCompile(`^\s{2}(gh .*)$`)
)

// parseHelp turns a single `gh <path> --help` output into a Command.
func parseHelp(path, help string) *Command {
	cmd := &Command{Path: path}
	if path != "" {
		f := strings.Fields(path)
		cmd.Name = f[len(f)-1]
	}
	summaries := map[string]string{}

	sc := bufio.NewScanner(strings.NewReader(help))
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}

	section := "PREAMBLE"
	var descLines []string
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if isSectionHeader(line) {
			section = trimmed
			continue
		}
		switch {
		case section == "PREAMBLE":
			if trimmed != "" {
				descLines = append(descLines, trimmed)
			}
		case section == "USAGE":
			if m := usageRe.FindStringSubmatch(line); m != nil && cmd.Usage == "" {
				cmd.Usage = m[1]
			}
		case section == "ALIASES":
			if trimmed != "" {
				cmd.Aliases = append(cmd.Aliases, parseAliases(trimmed)...)
			}
		case strings.HasSuffix(section, "COMMANDS"):
			if m := subEntryRe.FindStringSubmatch(line); m != nil {
				cmd.Subcommands = append(cmd.Subcommands, m[1])
				summaries[m[1]] = strings.TrimSpace(m[2])
			}
		case section == "FLAGS":
			if f, ok := parseFlagLine(line); ok {
				cmd.Flags = append(cmd.Flags, f)
			}
		case section == "INHERITED FLAGS":
			if f, ok := parseFlagLine(line); ok {
				cmd.InheritedFlags = append(cmd.InheritedFlags, f)
			}
		case section == "ARGUMENTS":
			if trimmed != "" {
				if cmd.Arguments != "" {
					cmd.Arguments += " "
				}
				cmd.Arguments += trimmed
			}
		}
	}
	cmd.Description = strings.Join(descLines, " ")
	cmd.summaries = summaries
	cmd.IsGroup = len(cmd.Subcommands) > 0 && len(cmd.Flags) == 0
	dedupeSubs(cmd)
	return cmd
}

func (c *Command) summaryFor(sub string) string {
	if c.summaries == nil {
		return ""
	}
	return c.summaries[sub]
}

func dedupeSubs(cmd *Command) {
	seen := map[string]bool{}
	var out []string
	for _, s := range cmd.Subcommands {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	cmd.Subcommands = out
}

func isSectionHeader(line string) bool {
	if line == "" || line[0] == ' ' {
		return false
	}
	return sectionRe.MatchString(line)
}

// parseAliases parses an ALIASES block line like "gh pr new" into ["new"].
func parseAliases(line string) []string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}
	// Keep the final segment as the alias name; ignore the "gh ..." prefix.
	return []string{fields[len(fields)-1]}
}

// flagLineRe matches a gh flag help line, capturing optional short flag, long
// flag, optional value placeholder, and description.
var flagLineRe = regexp.MustCompile(`^\s+(?:-([a-zA-Z]),\s+)?--([a-zA-Z0-9-]+)(?:\s+([^\s].*?))?\s{2,}(.*)$`)

// flagNoDescRe matches a flag line without a description column.
var flagNoDescRe = regexp.MustCompile(`^\s+(?:-([a-zA-Z]),\s+)?--([a-zA-Z0-9-]+)(?:\s+([^\s].*?))?\s*$`)

func parseFlagLine(line string) (Flag, bool) {
	if m := flagLineRe.FindStringSubmatch(line); m != nil {
		return buildFlag(m[1], m[2], m[3], m[4]), true
	}
	if m := flagNoDescRe.FindStringSubmatch(line); m != nil && strings.Contains(line, "--") {
		return buildFlag(m[1], m[2], m[3], ""), true
	}
	return Flag{}, false
}

func buildFlag(short, long, arg, desc string) Flag {
	arg = strings.TrimSpace(arg)
	return Flag{
		Long:        long,
		Short:       short,
		Arg:         arg,
		TakesValue:  arg != "",
		Description: strings.TrimSpace(desc),
	}
}

// envVarRe matches leading `NAME` backtick-quoted env var declarations.
var envVarRe = regexp.MustCompile("^`([A-Z][A-Z0-9_]+)`")

func extractEnv(ghPath string) []EnvVar {
	// The environment help topic is printed by `gh environment` directly; adding
	// --help would show generic help instead.
	out, _ := exec.Command(ghPath, "environment").CombinedOutput()
	help := string(out)
	var vars []EnvVar
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(help))
	for sc.Scan() {
		line := sc.Text()
		if m := envVarRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			name := m[1]
			if seen[name] {
				continue
			}
			seen[name] = true
			desc := strings.TrimSpace(line)
			vars = append(vars, EnvVar{Name: name, Description: collapseSpace(desc)})
		}
	}
	return vars
}

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// hasFlag reports whether the command (own or inherited) declares a flag.
func hasFlag(cmd *Command, long string) bool {
	for _, f := range cmd.Flags {
		if f.Long == long {
			return true
		}
	}
	for _, f := range cmd.InheritedFlags {
		if f.Long == long {
			return true
		}
	}
	return false
}

// jsonFieldRe matches an indented field name line from the `--json` probe.
var jsonFieldRe = regexp.MustCompile(`^\s{2,}([a-zA-Z][a-zA-Z0-9_]*)\s*$`)

// extractOutput records the observable output contract for a leaf command. When
// the command supports `--json`, it probes the pinned binary for the exact
// field set gh emits (ADR-0006).
func extractOutput(ghPath, path string, cmd *Command) *Output {
	supportsJSON := hasFlag(cmd, "json")
	out := &Output{
		DefaultFormat:    "text",
		SupportsJSON:     supportsJSON,
		SupportsJQ:       hasFlag(cmd, "jq"),
		SupportsTemplate: hasFlag(cmd, "template"),
	}
	if !supportsJSON {
		return out
	}
	out.JSONFields = probeJSONFields(ghPath, path)
	return out
}

// probeJSONFields runs `gh <path> --json` with no field argument, which makes
// gh print the exact set of available JSON fields to stderr and exit non-zero.
func probeJSONFields(ghPath, path string) []string {
	args := append(splitPath(path), "--json")
	c := exec.Command(ghPath, args...)
	var buf bytes.Buffer
	c.Stdout = &buf
	c.Stderr = &buf
	_ = c.Run()
	out := buf.String()
	if !strings.Contains(out, "Specify one or more comma-separated fields") {
		return nil
	}
	var fields []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		if m := jsonFieldRe.FindStringSubmatch(sc.Text()); m != nil {
			name := m[1]
			if !seen[name] {
				seen[name] = true
				fields = append(fields, name)
			}
		}
	}
	sort.Strings(fields)
	return fields
}
