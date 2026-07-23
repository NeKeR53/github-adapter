package gitlab

import (
	"strings"
)

// apiEndpoint declares one gh REST endpoint the adapter is allowed to translate
// to a GitLab API path (ADR-0012). Only endpoints listed here are translated;
// anything else returns Unsupported Capability rather than being forwarded as a
// native GitLab call, which could execute the wrong operation.
type apiEndpoint struct {
	// Method is the HTTP method (empty matches any, gh defaults to GET).
	Method string
	// GHPath is the gh REST path pattern, e.g. "repos/{owner}/{repo}".
	GHPath string
	// GLPath is the corresponding GitLab REST path passed to `glab api`.
	GLPath string
}

// apiAllowlist is the documented set of gh REST endpoints translated to GitLab
// (ADR-0012). It is intentionally small and explicit; expanding it is a
// deliberate contract change.
var apiAllowlist = []apiEndpoint{
	{"GET", "user", "user"},
	{"GET", "repos/{owner}/{repo}", "projects/{owner}%2F{repo}"},
	{"GET", "repos/{owner}/{repo}/pulls", "projects/{owner}%2F{repo}/merge_requests"},
	{"GET", "repos/{owner}/{repo}/issues", "projects/{owner}%2F{repo}/issues"},
}

// mapAPI translates a `gh api` invocation. It resolves the endpoint (the first
// non-flag positional) against the allowlist. Unknown REST endpoints and any
// GraphQL operation return Unsupported Capability (ADR-0012).
func mapAPI(rest []string) ([]string, error) {
	method, endpoint, passthrough := parseAPIArgs(rest)
	if endpoint == "" {
		return nil, &UnsupportedError{Command: "api", Reason: "missing endpoint"}
	}
	if endpoint == "graphql" || strings.HasPrefix(endpoint, "graphql") {
		return nil, &UnsupportedError{
			Command: "api " + endpoint,
			Reason:  "GitHub GraphQL operations are not mapped for GitLab (ADR-0012)",
		}
	}
	glPath, ok := resolveEndpoint(method, endpoint)
	if !ok {
		return nil, &UnsupportedError{
			Command: "api " + endpoint,
			Reason:  "endpoint is not in the GitLab api allowlist (ADR-0012)",
		}
	}
	out := []string{"api", glPath}
	out = append(out, passthrough...)
	return out, nil
}

// parseAPIArgs extracts the HTTP method (from -X/--method, default GET), the
// endpoint positional, and the remaining flags to forward unchanged.
func parseAPIArgs(args []string) (method, endpoint string, passthrough []string) {
	method = "GET"
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-X" || a == "--method":
			if i+1 < len(args) {
				method = strings.ToUpper(args[i+1])
				i++
			}
		case strings.HasPrefix(a, "--method="):
			method = strings.ToUpper(strings.TrimPrefix(a, "--method="))
		case strings.HasPrefix(a, "-"):
			passthrough = append(passthrough, a)
		case endpoint == "":
			endpoint = a
		default:
			passthrough = append(passthrough, a)
		}
	}
	return method, endpoint, passthrough
}

// resolveEndpoint matches a gh REST endpoint against the allowlist by comparing
// path shape (segment count and literal segments), returning the GitLab path
// with the same placeholder substitutions.
func resolveEndpoint(method, endpoint string) (string, bool) {
	endpoint = strings.TrimPrefix(endpoint, "/")
	reqSegs := strings.Split(endpoint, "/")
	for _, e := range apiAllowlist {
		if e.Method != "" && e.Method != method {
			continue
		}
		patSegs := strings.Split(e.GHPath, "/")
		if len(patSegs) != len(reqSegs) {
			continue
		}
		vars := map[string]string{}
		matched := true
		for i, ps := range patSegs {
			if strings.HasPrefix(ps, "{") && strings.HasSuffix(ps, "}") {
				vars[ps] = reqSegs[i]
				continue
			}
			if ps != reqSegs[i] {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}
		return substitute(e.GLPath, vars), true
	}
	return "", false
}

// substitute replaces {placeholder} tokens in a GitLab path template.
func substitute(tmpl string, vars map[string]string) string {
	out := tmpl
	for k, v := range vars {
		out = strings.ReplaceAll(out, k, v)
	}
	return out
}
