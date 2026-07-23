// Package gitlab implements the official GitLab Provider Adapter. It reproduces
// the pinned gh Compatibility Contract for GitLab by translating supported
// operations through the native glab CLI (ADR-0014) and returning an explicit
// Unsupported Capability failure for everything else (ADR-0002).
package gitlab

// Support classifies a command in the compatibility matrix (ADR-0002).
type Support int

const (
	// Supported means the command is translated to glab.
	Supported Support = iota
	// Partial means translated with explicit boundaries.
	Partial
	// Unsupported means the collaboration feature does not exist on GitLab and
	// the command returns a stable Unsupported Capability failure.
	Unsupported
)

func (s Support) String() string {
	switch s {
	case Supported:
		return "supported"
	case Partial:
		return "partial"
	default:
		return "unsupported"
	}
}

// Entry is one row of the exhaustive compatibility matrix. Command is the gh
// command path (e.g. "pr create"); Support is its classification; Note records
// the boundary for Partial or the reason for Unsupported.
type Entry struct {
	Command string
	Support Support
	Note    string
}

// Matrix is the exhaustive gh command-surface classification for the GitLab
// adapter. CI rejects unclassified command-surface changes (ADR-0002).
var Matrix = []Entry{
	// Repository lifecycle.
	{"repo view", Supported, ""},
	{"repo clone", Supported, ""},
	{"repo create", Supported, ""},
	{"repo list", Supported, ""},
	{"repo fork", Supported, ""},
	{"repo delete", Supported, ""},
	{"repo archive", Supported, ""},

	// Pull requests map to GitLab merge requests.
	{"pr create", Supported, ""},
	{"pr view", Supported, ""},
	{"pr list", Supported, ""},
	{"pr checkout", Supported, ""},
	{"pr merge", Supported, ""},
	{"pr close", Supported, ""},
	{"pr reopen", Supported, ""},
	{"pr diff", Supported, ""},
	{"pr ready", Partial, "maps to marking the merge request ready; draft toggling only"},
	{"pr review", Partial, "approve/comment map to glab mr approve/note; request-changes is unsupported"},
	{"pr checks", Supported, ""},
	{"pr status", Partial, "current-branch and authored MRs only"},

	// Issues.
	{"issue create", Supported, ""},
	{"issue view", Supported, ""},
	{"issue list", Supported, ""},
	{"issue close", Supported, ""},
	{"issue reopen", Supported, ""},
	{"issue comment", Supported, ""},
	{"issue status", Partial, "current-user assigned/authored issues only"},

	// Releases and CI.
	{"release create", Supported, ""},
	{"release list", Supported, ""},
	{"release view", Supported, ""},
	{"run list", Partial, "maps to GitLab CI pipelines via glab ci list"},
	{"run view", Partial, "maps to glab ci view"},

	// Auth and config are provider-owned.
	{"auth status", Supported, ""},
	{"auth login", Partial, "delegated to glab auth login; GitHub-specific flags rejected"},
	{"auth token", Supported, ""},
	{"config get", Supported, ""},
	{"config set", Supported, ""},
	{"api", Partial, "only endpoints listed in the matrix are translated (ADR-0012)"},

	// Features with no GitLab equivalent: explicit Unsupported Capability.
	{"gist create", Unsupported, "GitLab snippets differ structurally from gists"},
	{"gist list", Unsupported, "GitLab snippets differ structurally from gists"},
	{"codespace", Unsupported, "no GitLab equivalent"},
	{"extension", Unsupported, "gh extensions are GitHub-specific"},
}

// lookup returns the best-matching matrix entry for a gh command path, matching
// the longest classified prefix (so "pr create --draft" resolves to "pr create").
func lookup(commandPath string) (Entry, bool) {
	var best Entry
	found := false
	for _, e := range Matrix {
		if e.Command == commandPath {
			return e, true
		}
		if hasPrefixWords(commandPath, e.Command) && len(e.Command) > len(best.Command) {
			best = e
			found = true
		}
	}
	return best, found
}

// hasPrefixWords reports whether prefix matches full leading words of s.
func hasPrefixWords(s, prefix string) bool {
	if len(prefix) > len(s) {
		return false
	}
	if s[:len(prefix)] != prefix {
		return false
	}
	return len(s) == len(prefix) || s[len(prefix)] == ' '
}
