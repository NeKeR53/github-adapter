package routing

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrExecutableNotFound indicates a required executable could not be resolved
// through PATH.
var ErrExecutableNotFound = errors.New("executable not found on PATH")

// lookPathExcluding resolves name through PATH while skipping any directory in
// excludeDirs. This lets GitHub pass-through find the *next* real gh outside the
// shim directory (ADR-0010) instead of recursively invoking the shim.
func lookPathExcluding(name string, excludeDirs []string) (string, error) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			dir = "."
		}
		if isExcluded(dir, excludeDirs) {
			continue
		}
		for _, target := range executableNames(name) {
			candidate := filepath.Join(dir, target)
			if isExecutable(candidate) {
				return candidate, nil
			}
		}
	}
	return "", ErrExecutableNotFound
}

// executableNames mirrors Windows PATH resolution by honoring PATHEXT. On
// POSIX, executable names are used exactly as provided.
func executableNames(name string) []string {
	if runtime.GOOS != "windows" || filepath.Ext(name) != "" {
		return []string{name}
	}
	exts := filepath.SplitList(os.Getenv("PATHEXT"))
	if len(exts) == 0 {
		exts = []string{".COM", ".EXE", ".BAT", ".CMD"}
	}
	names := make([]string, 0, len(exts))
	for _, ext := range exts {
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		names = append(names, name+ext)
	}
	return names
}

// lookPath resolves name through PATH with no exclusions.
func lookPath(name string) (string, error) {
	return lookPathExcluding(name, nil)
}

func isExcluded(dir string, excludeDirs []string) bool {
	dir = filepath.Clean(dir)
	for _, ex := range excludeDirs {
		if pathEqual(dir, filepath.Clean(ex)) {
			return true
		}
	}
	return false
}

func pathEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0o111 != 0
}
