// Package ghcontract defines the normative machine-readable model of the pinned
// GitHub CLI command surface: commands, subcommands, aliases, flags, arguments,
// exit codes, and environment. A Provider Adapter targets this manifest to
// reproduce gh behavior (ADR-0003/0006), and it is derived from the real gh
// binary rather than hand-written (ADR-0017).
package ghcontract

// Flag describes a single command-line flag.
type Flag struct {
	// Long is the flag's long name without the leading dashes (e.g. "assignee").
	Long string `json:"long"`
	// Short is the single-character alias without the dash, if any.
	Short string `json:"short,omitempty"`
	// Arg is the value placeholder shown in help (e.g. "login", "string"). Empty
	// means the flag is boolean.
	Arg string `json:"arg,omitempty"`
	// TakesValue reports whether the flag consumes a value.
	TakesValue bool `json:"takesValue"`
	// Description is the help text for the flag.
	Description string `json:"description,omitempty"`
}

// Command is one node of the gh command tree, flattened by its full path.
type Command struct {
	// Path is the full command path without the gh prefix (e.g. "pr create").
	Path string `json:"path"`
	// Name is the final path segment (e.g. "create"); empty for the root.
	Name string `json:"name"`
	// Summary is the one-line description from the parent listing.
	Summary string `json:"summary,omitempty"`
	// Description is the long help preamble shown above USAGE.
	Description string `json:"description,omitempty"`
	// Usage is the USAGE line (e.g. "gh pr create [flags]").
	Usage string `json:"usage,omitempty"`
	// Aliases are alternate invocations for this command (from ALIASES).
	Aliases []string `json:"aliases,omitempty"`
	// Flags are the command-specific flags.
	Flags []Flag `json:"flags,omitempty"`
	// InheritedFlags are flags inherited from ancestor commands.
	InheritedFlags []Flag `json:"inheritedFlags,omitempty"`
	// Arguments is the raw ARGUMENTS help block, when present.
	Arguments string `json:"arguments,omitempty"`
	// Subcommands are the immediate child command names.
	Subcommands []string `json:"subcommands,omitempty"`
	// IsGroup reports whether this command only groups subcommands (no leaf
	// behavior of its own).
	IsGroup bool `json:"isGroup"`
	// Output describes the observable output contract for this command (ADR-0006).
	Output *Output `json:"output,omitempty"`

	// summaries maps a child name to its one-line summary, captured while
	// parsing this command's subcommand listing.
	summaries map[string]string `json:"-"`
}

// Output captures the observable output contract of a leaf command so an
// adapter can reproduce it exactly (ADR-0006). Scenario-dependent values (ids,
// titles, dates, urls) are not fixed here; instead the JSON schema enumerates
// the exact set of fields gh can emit, and formatting support flags record how
// clients may reshape it.
type Output struct {
	// DefaultFormat is the default rendering, "text" for line-based output.
	DefaultFormat string `json:"defaultFormat"`
	// SupportsJSON reports whether the command accepts `--json fields`.
	SupportsJSON bool `json:"supportsJSON"`
	// JSONFields is the exact, sorted set of field names gh exposes through
	// `--json` for this command (probed from the pinned binary).
	JSONFields []string `json:"jsonFields,omitempty"`
	// SupportsJQ reports whether `--jq` post-filtering is available.
	SupportsJQ bool `json:"supportsJQ"`
	// SupportsTemplate reports whether `--template` formatting is available.
	SupportsTemplate bool `json:"supportsTemplate"`
}

// ExitCode documents one process exit status in the contract.
type ExitCode struct {
	Code    int    `json:"code"`
	Meaning string `json:"meaning"`
}

// EnvVar documents one environment variable recognized by gh.
type EnvVar struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// ProcessBehavior captures the observable process contract every adapter must
// preserve (ADR-0001/0003).
type ProcessBehavior struct {
	PreservesArgs       bool `json:"preservesArgs"`
	PreservesEnv        bool `json:"preservesEnv"`
	PreservesStdStreams bool `json:"preservesStdStreams"`
	PreservesSignals    bool `json:"preservesSignals"`
	PreservesExitStatus bool `json:"preservesExitStatus"`
}

// Contract is the complete machine-readable Compatibility Contract for one
// pinned gh version (ADR-0004/0006).
type Contract struct {
	// ContractVersion is the ga contract version.
	ContractVersion string `json:"contractVersion"`
	// GhVersion is the pinned gh version this contract reproduces.
	GhVersion string `json:"ghVersion"`
	// GhReleased is the pinned gh release date, when known.
	GhReleased string `json:"ghReleased,omitempty"`
	// Source explains how the contract was produced.
	Source string `json:"source"`

	ProcessBehavior ProcessBehavior `json:"processBehavior"`
	ExitCodes       []ExitCode      `json:"exitCodes"`
	GlobalFlags     []Flag          `json:"globalFlags,omitempty"`
	Environment     []EnvVar        `json:"environment,omitempty"`

	// Commands is the flattened command tree in stable (sorted) path order.
	Commands []Command `json:"commands"`
}
