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

// familyDefault is the baseline classification for every command in a gh
// top-level family, applied when no more specific override matches. This keeps
// the classification exhaustive: any command in a known family is classified
// even if it is not individually listed (ADR-0002).
type familyDefault struct {
	Support Support
	Note    string
}

// familyDefaults classify each gh top-level command family for GitLab. Families
// with a native glab equivalent default to Supported; GitHub-specific families
// default to Unsupported with the reason recorded (ADR-0002).
var familyDefaults = map[string]familyDefault{
	// Collaboration primitives with glab equivalents.
	"pr":       {Supported, "maps to GitLab merge requests via glab mr"},
	"issue":    {Supported, "maps to glab issue"},
	"repo":     {Supported, "maps to glab repo"},
	"release":  {Supported, "maps to glab release"},
	"label":    {Supported, "maps to glab label"},
	"variable": {Supported, "maps to glab variable"},
	"config":   {Supported, "gh-compatible config stored by the adapter (ADR-0016)"},
	"co":       {Supported, "alias for pr checkout -> glab mr checkout"},

	// CI/CD families map to GitLab pipelines with boundaries.
	"run": {Partial, "maps to GitLab CI pipelines via glab ci"},

	// Provider-owned families.
	"auth": {Partial, "delegated to glab auth; GitHub-specific flags rejected (ADR-0013)"},
	"api":  {Partial, "only endpoints in the matrix are translated (ADR-0012)"},

	// GitHub-specific families with no GitLab equivalent.
	"gist":        {Unsupported, "GitLab snippets differ structurally from gists"},
	"codespace":   {Unsupported, "no GitLab equivalent"},
	"extension":   {Unsupported, "gh extensions are GitHub-specific"},
	"copilot":     {Unsupported, "GitHub Copilot CLI is GitHub-specific"},
	"agent-task":  {Unsupported, "GitHub agent tasks are GitHub-specific"},
	"attestation": {Unsupported, "GitHub artifact attestations are GitHub-specific"},
	"cache":       {Unsupported, "GitHub Actions caches are GitHub-specific"},
	"gpg-key":     {Unsupported, "account GPG key management is not exposed by glab"},
	"ssh-key":     {Unsupported, "account SSH key management is not exposed by glab"},
	"org":         {Unsupported, "GitHub organizations differ from GitLab groups"},
	"project":     {Unsupported, "GitHub Projects differ structurally from GitLab"},
	"ruleset":     {Unsupported, "GitHub rulesets are GitHub-specific"},
	"secret":      {Unsupported, "GitHub secrets differ from GitLab CI variables"},
	"skill":       {Unsupported, "gh agent skills are GitHub-specific"},
	"status":      {Unsupported, "cross-repo GitHub status has no GitLab equivalent"},
	"search":      {Unsupported, "gh unified search has no glab equivalent"},
	"browse":      {Unsupported, "gh browse targets github.com URLs"},
	"alias":       {Unsupported, "gh aliases are stored in GitHub CLI config"},
	"completion":  {Unsupported, "shell completion is generated for gh, not glab"},
	"licenses":    {Unsupported, "gh license templates are GitHub-specific"},
	"preview":     {Unsupported, "gh preview features are GitHub-specific"},
	"workflow":    {Unsupported, "GitHub Actions workflow definitions have no equivalent glab command"},
}

// overrides classify individual commands that diverge from their family default
// (e.g. gh pr lock has no glab equivalent even though pr is Supported).
var overrides = map[string]Entry{
	// Pull request boundaries.
	"pr ready":         {"pr ready", Partial, "maps to glab mr update --ready; draft toggling only"},
	"pr review":        {"pr review", Partial, "approve/comment map to glab mr approve/note; request-changes is unsupported"},
	"pr status":        {"pr status", Partial, "current-branch and authored MRs only"},
	"pr update-branch": {"pr update-branch", Partial, "maps to glab mr rebase"},
	"pr lock":          {"pr lock", Unsupported, "glab has no merge request conversation lock"},
	"pr unlock":        {"pr unlock", Unsupported, "glab has no merge request conversation lock"},
	"pr revert":        {"pr revert", Unsupported, "glab has no merge request revert command"},

	// Issue boundaries.
	"issue status":   {"issue status", Partial, "current-user assigned/authored issues only"},
	"issue comment":  {"issue comment", Supported, "maps to glab issue note"},
	"issue develop":  {"issue develop", Unsupported, "gh issue develop branches are GitHub-specific"},
	"issue lock":     {"issue lock", Unsupported, "glab has no issue conversation lock"},
	"issue unlock":   {"issue unlock", Unsupported, "glab has no issue conversation lock"},
	"issue pin":      {"issue pin", Unsupported, "glab does not expose issue pinning"},
	"issue unpin":    {"issue unpin", Unsupported, "glab does not expose issue pinning"},
	"issue transfer": {"issue transfer", Unsupported, "glab does not expose issue transfer"},

	// Repo boundaries.
	"repo edit":        {"repo edit", Partial, "only fields exposed by glab repo edit"},
	"repo set-default": {"repo set-default", Partial, "sets the default glab remote"},
	"repo sync":        {"repo sync", Supported, ""},
	"repo rename":      {"repo rename", Unsupported, "glab repo has no rename command"},
	"repo unarchive":   {"repo unarchive", Unsupported, "glab repo has no unarchive command"},
	"repo autolink":    {"repo autolink", Unsupported, "GitHub autolinks are GitHub-specific"},
	"repo deploy-key":  {"repo deploy-key", Unsupported, "glab does not manage deploy keys"},
	"repo gitignore":   {"repo gitignore", Unsupported, "gh gitignore templates are GitHub-specific"},
	"repo license":     {"repo license", Unsupported, "gh license templates are GitHub-specific"},

	// Release boundaries.
	"release delete-asset": {"release delete-asset", Unsupported, "glab release has no delete-asset command"},
	"release edit":         {"release edit", Unsupported, "glab release has no edit command"},
	"release verify":       {"release verify", Unsupported, "GitHub attestation verification is GitHub-specific"},
	"release verify-asset": {"release verify-asset", Unsupported, "GitHub attestation verification is GitHub-specific"},

	// Auth commands that fully map.
	"auth status": {"auth status", Supported, "maps to glab auth status"},
	"auth token":  {"auth token", Supported, "maps to glab auth token"},

	// Label boundaries.
	"label clone": {"label clone", Unsupported, "glab label has no clone command"},
	"label edit":  {"label edit", Unsupported, "glab label has no edit command"},
}

// Classify returns the classification for a full gh command path, applying the
// longest matching override and otherwise the command family default. The
// second return is false only when the family itself is unknown, which a
// conformance test forbids for any command in the pinned contract (ADR-0002).
func Classify(commandPath string) (Entry, bool) {
	// Longest-prefix override wins (e.g. "repo deploy-key add" -> "repo deploy-key").
	var best Entry
	bestLen := -1
	for key, e := range overrides {
		if key == commandPath {
			return e, true
		}
		if hasPrefixWords(commandPath, key) && len(key) > bestLen {
			best = e
			bestLen = len(key)
		}
	}
	if bestLen >= 0 {
		return Entry{Command: commandPath, Support: best.Support, Note: best.Note}, true
	}
	family := commandPath
	if i := indexByte(commandPath, ' '); i >= 0 {
		family = commandPath[:i]
	}
	if fd, ok := familyDefaults[family]; ok {
		return Entry{Command: commandPath, Support: fd.Support, Note: fd.Note}, true
	}
	return Entry{}, false
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// lookup resolves the classification for a gh command path used during
// translation. It delegates to Classify.
func lookup(commandPath string) (Entry, bool) {
	return Classify(commandPath)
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
