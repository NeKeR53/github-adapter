package gitlab

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// glabVersionRe extracts a semantic version from `glab --version` output such as
// "glab 1.42.0 (2025-01-01)".
var glabVersionRe = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

// semver is a parsed major.minor.patch triple for comparison.
type semver struct{ major, minor, patch int }

func parseSemver(s string) (semver, bool) {
	m := glabVersionRe.FindStringSubmatch(s)
	if m == nil {
		return semver{}, false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	return semver{major, minor, patch}, true
}

// atLeast reports whether v >= min.
func (v semver) atLeast(min semver) bool {
	if v.major != min.major {
		return v.major > min.major
	}
	if v.minor != min.minor {
		return v.minor > min.minor
	}
	return v.patch >= min.patch
}

func (v semver) String() string {
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
}

// GlabVersion runs `glab --version` and returns the parsed version string.
func GlabVersion(glabPath string) (string, error) {
	out, err := exec.Command(glabPath, "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("run glab --version: %w", err)
	}
	v, ok := parseSemver(string(out))
	if !ok {
		return "", fmt.Errorf("could not parse glab version from %q", strings.TrimSpace(string(out)))
	}
	return v.String(), nil
}

// CheckGlabVersion verifies the installed glab meets MinGlabVersion (ADR-0014).
// A version older than the minimum fails explicitly rather than attempting the
// command with an unsupported CLI.
func CheckGlabVersion(glabPath string) error {
	out, err := exec.Command(glabPath, "--version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("run glab --version: %w", err)
	}
	got, ok := parseSemver(string(out))
	if !ok {
		return fmt.Errorf("could not parse glab version from %q", strings.TrimSpace(string(out)))
	}
	min, _ := parseSemver(MinGlabVersion)
	if !got.atLeast(min) {
		return fmt.Errorf("glab %s is older than the required minimum %s (ADR-0014); upgrade glab",
			got, MinGlabVersion)
	}
	return nil
}
