// Package shim manages the dedicated shim directory that intercepts `gh`
// invocations by sitting ahead of the native GitHub CLI on PATH (ADR-0010).
package shim

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/alexandre/githubadapter/internal/config"
)

// ghName returns the shim executable name for the current platform (ADR-0008).
func ghName() string {
	if runtime.GOOS == "windows" {
		return "gh.exe"
	}
	return "gh"
}

// Dir returns the dedicated per-user shim directory. It honors GA_CONFIG_DIR so
// installation stays isolated in tests.
func Dir() (string, error) {
	base, err := config.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "shim"), nil
}

// GhPath returns the absolute path of the installed gh shim.
func GhPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ghName()), nil
}

// Installed reports whether the gh shim exists on disk.
func Installed() (bool, error) {
	p, err := GhPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// Install writes the gh shim into the shim directory. On POSIX it symlinks (or
// copies) the current ga binary under the name `gh`; on Windows it writes a
// `gh.exe` copy. The native GitHub CLI is never overwritten (ADR-0010).
func Install(gaBinary string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create shim dir: %w", err)
	}
	target, err := GhPath()
	if err != nil {
		return "", err
	}
	_ = os.Remove(target)
	if runtime.GOOS == "windows" {
		if err := copyFile(gaBinary, target); err != nil {
			return "", err
		}
		return target, nil
	}
	if err := os.Symlink(gaBinary, target); err != nil {
		// Fall back to a copy when symlinks are unavailable.
		if err := copyFile(gaBinary, target); err != nil {
			return "", err
		}
	}
	return target, nil
}

// Uninstall removes the gh shim, leaving the native GitHub CLI untouched.
func Uninstall() error {
	p, err := GhPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove shim: %w", err)
	}
	return nil
}

// OnPath reports whether the shim directory currently sits on PATH.
func OnPath() (bool, error) {
	dir, err := Dir()
	if err != nil {
		return false, err
	}
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if pathEqual(entry, dir) {
			return true, nil
		}
	}
	return false, nil
}

// PrecedesNativeGh reports whether the shim directory appears on PATH before any
// directory containing a native gh (i.e. the shim wins resolution order).
func PrecedesNativeGh() (bool, error) {
	dir, err := Dir()
	if err != nil {
		return false, err
	}
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if pathEqual(entry, dir) {
			return true, nil
		}
		if _, err := os.Stat(filepath.Join(entry, ghName())); err == nil {
			return false, nil
		}
	}
	return false, nil
}

func pathEqual(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	if err := os.WriteFile(dst, data, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	return nil
}
